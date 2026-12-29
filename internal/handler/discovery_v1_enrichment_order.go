package handler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/service"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
)

// EnrichmentOrderService orders enrichment families on a wallet scan (design §6.24).
// It is implemented by *service.EnrichmentOrderer.
type EnrichmentOrderService interface {
	Order(
		ctx context.Context,
		userID uuid.UUID,
		e *domain.ScanResultEntity,
		latest bool,
		families []enrichmentrequestv1.Family,
	) ([]domain.ScanEnrichment, error)
}

// EnrichmentOrderRequest is the body of POST /discovery/v1/wallets/scans/{scan_id}/enrichments.
type EnrichmentOrderRequest struct {
	Families []string `json:"families"`
}

// SetEnrichmentOrderer sets the service behind the order route; nil makes the route answer 503.
func (h *DiscoveryHandler) SetEnrichmentOrderer(o EnrichmentOrderService) {
	h.enrichmentOrderer = o
}

// PostDiscoveryV1WalletScanEnrichments handles POST /discovery/v1/wallets/scans/{scan_id}/enrichments
// (design §6.26). No response body carries the text of an error.
func (h *DiscoveryHandler) PostDiscoveryV1WalletScanEnrichments(c fiber.Ctx) error {
	userID, err := h.getAuthenticatedUserID(c)
	if err != nil {
		return err
	}
	if h.enrichmentOrderer == nil {
		return enrichmentOrderUnavailable(c, "enrichment order is temporarily unavailable")
	}
	scanID, err := uuid.Parse(strings.TrimSpace(c.Params("scan_id")))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(v1ErrorBody(fiber.Map{
			"error":   "invalid_request",
			"message": "scan_id must be a UUID",
		}))
	}
	families, ok := parseOrderFamilies(c)
	if !ok {
		return c.Status(fiber.StatusBadRequest).JSON(v1ErrorBody(fiber.Map{
			"error":   "invalid_request",
			"message": "families must list known enrichment families, each once",
		}))
	}

	if h.scanRead == nil {
		return enrichmentOrderUnavailable(c, "scan detail is temporarily unavailable")
	}
	ent, err := h.scanRead.GetWalletScan(c.RequestCtx(), userID, tenantIDFromDiscoveryV1Request(c), scanID)
	if err != nil {
		return respondScanReadError(c, err, "scan detail is temporarily unavailable")
	}
	// The order service does not check the caller; the route does.
	if ent == nil || ent.UserID != userID {
		return c.Status(fiber.StatusNotFound).JSON(v1ErrorBody(fiber.Map{
			"error":   "not_found",
			"message": "scan not found",
		}))
	}
	latest, err := h.isLatestWalletScan(userID, ent)
	if err != nil {
		slog.Error("latest wallet scan lookup failed", "scan_id", scanID, "error", err)
		return enrichmentOrderUnavailable(c, "enrichment order is temporarily unavailable")
	}

	out, err := h.enrichmentOrderer.Order(c.RequestCtx(), userID, ent, latest, families)
	if err != nil {
		return respondEnrichmentOrderError(c, scanID, families, err)
	}
	return c.JSON(fiber.Map{"enrichments": enrichmentsV1(out)})
}

// parseOrderFamilies reads the body: at least one family, each known, none repeated.
func parseOrderFamilies(c fiber.Ctx) ([]enrichmentrequestv1.Family, bool) {
	var req EnrichmentOrderRequest
	if err := c.Bind().Body(&req); err != nil || len(req.Families) == 0 {
		return nil, false
	}
	families := make([]enrichmentrequestv1.Family, 0, len(req.Families))
	for _, v := range req.Families {
		f := enrichmentrequestv1.Family(v)
		if !f.IsValid() || slices.Contains(families, f) {
			return nil, false
		}
		families = append(families, f)
	}
	return families, true
}

func enrichmentOrderUnavailable(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusServiceUnavailable).JSON(v1ErrorBody(fiber.Map{
		"error":   "service_unavailable",
		"message": message,
	}))
}

// respondEnrichmentOrderError maps an Order error to its answer (design §6.26 rule 4).
func respondEnrichmentOrderError(c fiber.Ctx, scanID uuid.UUID, requested []enrichmentrequestv1.Family, err error) error {
	var limit *service.EnrichmentLimitError
	switch {
	case errors.As(err, &limit):
		used, limitN := 0, 0
		if limit.Usage != nil {
			used, limitN = limit.Usage.WalletScansUsed, limit.Usage.WalletScanLimit
		}
		return c.Status(fiber.StatusForbidden).JSON(v1ErrorBody(fiber.Map{
			"error": "plan_limit_reached",
			"message": fmt.Sprintf("credit limit reached (%d used / %d). Ordering an enrichment family "+
				"costs one credit. Please upgrade your plan to continue", used, limitN),
		}))
	case errors.Is(err, service.ErrEnrichmentNotOrderable):
		return c.Status(fiber.StatusConflict).JSON(v1ErrorBody(fiber.Map{
			"error":   "ENRICHMENT_NOT_ORDERABLE",
			"message": "enrichment families can be ordered only on the latest completed scan of this address",
		}))
	case errors.Is(err, service.ErrFamilyNotOffered):
		return c.Status(fiber.StatusConflict).JSON(v1ErrorBody(fiber.Map{
			"error":   "FAMILY_NOT_OFFERED",
			"message": fmt.Sprintf("the %s family is not offered for this scan", wrappedFamily(err, service.ErrFamilyNotOffered, requested)),
		}))
	case errors.Is(err, service.ErrEnrichmentWorkerUnavailable):
		return enrichmentOrderUnavailable(c, fmt.Sprintf("the %s enrichment service is not available",
			wrappedFamily(err, service.ErrEnrichmentWorkerUnavailable, requested)))
	default:
		slog.Error("enrichment order failed", "scan_id", scanID, "error", err)
		return enrichmentOrderUnavailable(c, "failed to queue enrichment request")
	}
}

// wrappedFamily returns the family the service wrapped with sentinel, as long as the caller
// requested it; otherwise a neutral word, so that no other text reaches the response.
func wrappedFamily(err, sentinel error, requested []enrichmentrequestv1.Family) string {
	name := strings.TrimPrefix(err.Error(), sentinel.Error()+": ")
	if slices.Contains(requested, enrichmentrequestv1.Family(name)) {
		return name
	}
	return "requested"
}
