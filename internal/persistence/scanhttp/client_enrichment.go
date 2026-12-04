package scanhttp

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"cafe-discovery/internal/persistence/scanread"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	"github.com/google/uuid"
)

const (
	enrichmentStatusPending = "PENDING"
	enrichmentStatusRunning = "RUNNING"
)

type enrichmentTransitionResponse struct {
	Outcome string `json:"outcome"`
	Status  string `json:"status,omitempty"`
}

// ApplyEnrichmentTransition posts one enrichment command. One call is one
// physical request: doJSONOnce does not retry. status is empty when
// Persistence did not read the row.
func (c *Client) ApplyEnrichmentTransition(ctx context.Context, userID, scanID, enrichmentID uuid.UUID, body []byte) (outcome, status string, err error) {
	rel := strings.NewReplacer(
		"{scan_id}", scanID.String(),
		"{enrichment_id}", enrichmentID.String(),
	).Replace(WalletScanEnrichmentTransition)
	var out enrichmentTransitionResponse
	if err := c.doJSONOnce(ctx, http.MethodPost, c.baseURL+V1Base+rel, userID, "", body, &out); err != nil {
		return "", "", err
	}
	return out.Outcome, out.Status, nil
}

// OpenEnrichment is one PENDING or RUNNING enrichment. It carries no chains.
type OpenEnrichment struct {
	EnrichmentID uuid.UUID
	ScanID       uuid.UUID
	UserID       uuid.UUID
	Family       enrichmentrequestv1.Family
	Status       string
	CreatedAt    time.Time
}

type openEnrichmentWire struct {
	EnrichmentID string `json:"enrichment_id"`
	ScanID       string `json:"scan_id"`
	UserID       string `json:"user_id"`
	Family       string `json:"family"`
	Status       string `json:"status"`
	CreatedAt    string `json:"created_at"`
}

type openEnrichmentListWire struct {
	Items []openEnrichmentWire `json:"items"`
}

// ListOpenEnrichments lists the open enrichments created before createdBefore,
// oldest first. The route takes no user. The caller owns the limit bounds. An
// item that does not decode gives scanread.ErrUnavailable for the whole call.
func (c *Client) ListOpenEnrichments(ctx context.Context, createdBefore time.Time, limit int) ([]OpenEnrichment, error) {
	q := url.Values{}
	q.Set("created_before", createdBefore.UTC().Format(time.RFC3339Nano))
	q.Set("limit", strconv.Itoa(limit))
	u := c.baseURL + V1Base + Enrichments + "?" + q.Encode()
	var wire openEnrichmentListWire
	if err := c.doJSON(ctx, http.MethodGet, u, uuid.Nil, "", true, nil, &wire); err != nil {
		return nil, err
	}
	out := make([]OpenEnrichment, 0, len(wire.Items))
	for _, item := range wire.Items {
		oe, err := item.decode()
		if err != nil {
			return nil, fmt.Errorf("%w: open enrichment: %v", scanread.ErrUnavailable, err)
		}
		out = append(out, oe)
	}
	return out, nil
}

func (w openEnrichmentWire) decode() (OpenEnrichment, error) {
	var oe OpenEnrichment
	var err error
	if oe.EnrichmentID, err = uuid.Parse(w.EnrichmentID); err != nil {
		return OpenEnrichment{}, fmt.Errorf("enrichment_id: %w", err)
	}
	if oe.ScanID, err = uuid.Parse(w.ScanID); err != nil {
		return OpenEnrichment{}, fmt.Errorf("scan_id: %w", err)
	}
	if oe.UserID, err = uuid.Parse(w.UserID); err != nil {
		return OpenEnrichment{}, fmt.Errorf("user_id: %w", err)
	}
	oe.Family = enrichmentrequestv1.Family(w.Family)
	if !oe.Family.IsValid() {
		return OpenEnrichment{}, fmt.Errorf("family %q", w.Family)
	}
	if w.Status != enrichmentStatusPending && w.Status != enrichmentStatusRunning {
		return OpenEnrichment{}, fmt.Errorf("status %q", w.Status)
	}
	oe.Status = w.Status
	if oe.CreatedAt, err = time.Parse(time.RFC3339Nano, w.CreatedAt); err != nil {
		return OpenEnrichment{}, fmt.Errorf("created_at: %w", err)
	}
	return oe, nil
}
