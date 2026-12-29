package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/persistence/scanread"
	"cafe-discovery/internal/service"
	"cafe-discovery/pkg/scan"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type orderStub struct {
	calls    int
	latest   bool
	families []enrichmentrequestv1.Family
	out      []domain.ScanEnrichment
	err      error
}

func (s *orderStub) Order(_ context.Context, _ uuid.UUID, _ *domain.ScanResultEntity, latest bool, f []enrichmentrequestv1.Family) ([]domain.ScanEnrichment, error) {
	s.calls++
	s.latest, s.families = latest, f
	return s.out, s.err
}

// orderReadStub serves one scan row whatever the caller, to prove the route checks ownership itself.
type orderReadStub struct {
	scanread.Store
	ent *domain.ScanResultEntity
	err error
}

func (s orderReadStub) GetWalletScan(context.Context, uuid.UUID, string, uuid.UUID) (*domain.ScanResultEntity, error) {
	return s.ent, s.err
}

var orderScanID = uuid.MustParse("22222222-2222-2222-2222-222222222222")

func orderHandler(ent *domain.ScanResultEntity, o EnrichmentOrderService) *DiscoveryHandler {
	repo := &scanResultRepoStub{}
	if ent != nil {
		repo.byAddress = []*domain.ScanResultEntity{ent}
	}
	h := &DiscoveryHandler{scanRead: orderReadStub{ent: ent}, scanResultRepo: repo}
	h.SetEnrichmentOrderer(o)
	return h
}

func postOrder(t *testing.T, h *DiscoveryHandler, scanID, body string) (int, map[string]any, string) {
	t.Helper()
	app := fiber.New(fiber.Config{})
	app.Post("/wallets/scans/:scan_id/enrichments", func(c fiber.Ctx) error {
		c.Locals("user_id", offerUser)
		return h.PostDiscoveryV1WalletScanEnrichments(c)
	})
	req := httptest.NewRequest(http.MethodPost, "/wallets/scans/"+scanID+"/enrichments", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var doc map[string]any
	_ = json.Unmarshal(raw, &doc)
	return resp.StatusCode, doc, string(raw)
}

func TestPostWalletScanEnrichments_Answers(t *testing.T) {
	t.Parallel()
	enrID := uuid.MustParse("33333333-3333-3333-3333-333333333333")
	ordered := []domain.ScanEnrichment{{EnrichmentID: enrID, Family: "deployer", Status: "PENDING"}}
	const internal = "pq: connection refused db-host-7"
	cases := []struct {
		name    string
		out     []domain.ScanEnrichment
		err     error
		status  int
		code    string
		message string
	}{
		{"ordered or already ordered", ordered, nil, 200, "", ""}, // CA5.5
		{"not orderable", nil, fmt.Errorf("%w: "+internal, service.ErrEnrichmentNotOrderable), 409, "ENRICHMENT_NOT_ORDERABLE", // CA5.4
			"enrichment families can be ordered only on the latest completed scan of this address"},
		{"not offered", nil, fmt.Errorf("%w: deployer", service.ErrFamilyNotOffered), 409, "FAMILY_NOT_OFFERED", // CA3.7, CA5.9
			"the deployer family is not offered for this scan"},
		{"limit reached", nil, &service.EnrichmentLimitError{Usage: &service.PlanUsage{WalletScansUsed: 5, WalletScanLimit: 5}}, 403, "plan_limit_reached", // CA5.3
			"credit limit reached (5 used / 5). Ordering an enrichment family costs one credit. Please upgrade your plan to continue"},
		{"worker unavailable", nil, fmt.Errorf("%w: deployer", service.ErrEnrichmentWorkerUnavailable), 503, "service_unavailable", // CA5.3
			"the deployer enrichment service is not available"},
		{"unavailable", nil, fmt.Errorf("%w: "+internal, service.ErrEnrichmentUnavailable), 503, "service_unavailable", // CA5.3
			"failed to queue enrichment request"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ent := offerDetailEntity(orderScanID, offerUser, scan.StateSUCCESS)
			o := &orderStub{out: tc.out, err: tc.err}
			status, doc, raw := postOrder(t, orderHandler(ent, o), orderScanID.String(), `{"families":["deployer"],"extra":1}`)
			if status != tc.status || o.calls != 1 || !o.latest || !reflect.DeepEqual(o.families, []enrichmentrequestv1.Family{"deployer"}) {
				t.Fatalf("status = %d calls = %d latest = %v families = %v body = %s", status, o.calls, o.latest, o.families, raw)
			}
			if strings.Contains(raw, "db-host-7") || strings.Contains(raw, "connection refused") { // S6
				t.Fatalf("body leaks the internal error: %s", raw)
			}
			if tc.status == 200 {
				if want := enrichmentsV1(tc.out); len(jsonList(t, doc, "enrichments")) != len(want) || jsonList(t, doc, "enrichments")[0].(map[string]any)["enrichment_id"] != enrID.String() {
					t.Fatalf("enrichments = %s", raw)
				}
				return
			}
			if doc["error"] != tc.code || doc["message"] != tc.message {
				t.Fatalf("body = %s", raw)
			}
		})
	}
}

func TestPostWalletScanEnrichments_OlderScanIsNotLatest(t *testing.T) {
	t.Parallel()
	ent := offerDetailEntity(orderScanID, offerUser, scan.StateSUCCESS)
	h := orderHandler(ent, nil)
	h.scanResultRepo = &scanResultRepoStub{byAddress: []*domain.ScanResultEntity{{ID: uuid.New()}, ent}}
	o := &orderStub{}
	h.SetEnrichmentOrderer(o)
	if status, _, raw := postOrder(t, h, orderScanID.String(), `{"families":["deployer"]}`); status != 200 || o.calls != 1 || o.latest { // CA5.4: the service refuses
		t.Fatalf("status = %d calls = %d latest = %v body = %s", status, o.calls, o.latest, raw)
	}
}

func TestPostWalletScanEnrichments_BadInput(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, scanID, body string }{
		{"scan id not a UUID", "nope", `{"families":["deployer"]}`},
		{"unreadable body", orderScanID.String(), `{`},
		{"empty list", orderScanID.String(), `{"families":[]}`},
		{"missing list", orderScanID.String(), `{}`},
		{"unknown family", orderScanID.String(), `{"families":["foo"]}`},
		{"repeated family", orderScanID.String(), `{"families":["deployer","deployer"]}`}, // §6.26 rule 3
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			o := &orderStub{}
			ent := offerDetailEntity(orderScanID, offerUser, scan.StateSUCCESS)
			status, doc, raw := postOrder(t, orderHandler(ent, o), tc.scanID, tc.body)
			if status != 400 || doc["error"] != "invalid_request" || o.calls != 0 {
				t.Fatalf("status = %d calls = %d body = %s", status, o.calls, raw)
			}
			if tc.scanID == "nope" && doc["message"] != "scan_id must be a UUID" {
				t.Fatalf("message = %v", doc["message"])
			}
			if tc.scanID != "nope" && tc.body != `{` && doc["message"] != "families must list known enrichment families, each once" {
				t.Fatalf("message = %v", doc["message"])
			}
		})
	}
}

func TestPostWalletScanEnrichments_NotFoundAndOwnership(t *testing.T) {
	t.Parallel()
	other := offerDetailEntity(orderScanID, uuid.New(), scan.StateSUCCESS)
	for name, ent := range map[string]*domain.ScanResultEntity{"no row": nil, "another user's scan": other} { // S4
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			o := &orderStub{}
			h := orderHandler(ent, o)
			status, doc, raw := postOrder(t, h, orderScanID.String(), `{"families":["deployer"]}`)
			if status != 404 || doc["error"] != "not_found" || doc["message"] != "scan not found" || o.calls != 0 {
				t.Fatalf("status = %d calls = %d body = %s", status, o.calls, raw)
			}
		})
	}
}

func TestPostWalletScanEnrichments_Unavailable(t *testing.T) {
	t.Parallel()
	ent := offerDetailEntity(orderScanID, offerUser, scan.StateSUCCESS)
	t.Run("nil orderer", func(t *testing.T) { // §6.26 rule 2
		t.Parallel()
		status, doc, raw := postOrder(t, orderHandler(ent, nil), orderScanID.String(), `{"families":["deployer"]}`)
		if status != 503 || doc["error"] != "service_unavailable" {
			t.Fatalf("status = %d body = %s", status, raw)
		}
	})
	t.Run("scan read down", func(t *testing.T) {
		t.Parallel()
		o := &orderStub{}
		h := orderHandler(ent, o)
		h.scanRead = orderReadStub{err: errors.Join(errors.New("secret detail"), scanread.ErrUnavailable)}
		status, doc, raw := postOrder(t, h, orderScanID.String(), `{"families":["deployer"]}`)
		if status != 503 || doc["message"] != "scan detail is temporarily unavailable" || o.calls != 0 || strings.Contains(raw, "secret detail") {
			t.Fatalf("status = %d calls = %d body = %s", status, o.calls, raw)
		}
	})
	t.Run("latest lookup fails", func(t *testing.T) {
		t.Parallel()
		o := &orderStub{}
		h := orderHandler(ent, o)
		h.scanResultRepo = &failingListRepo{}
		status, doc, raw := postOrder(t, h, orderScanID.String(), `{"families":["deployer"]}`)
		if status != 503 || doc["message"] != "enrichment order is temporarily unavailable" || o.calls != 0 || strings.Contains(raw, "store down") {
			t.Fatalf("status = %d calls = %d body = %s", status, o.calls, raw)
		}
	})
}
