package metrics_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"cafe-discovery/internal/metrics"

	"github.com/gofiber/fiber/v3"
)

func TestMetricsHandlerReturns200(t *testing.T) {
	m := metrics.Init()
	m.WalletScansTotal.WithLabelValues("wallet").Inc()

	rec := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics status=%d body=%q", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Fatal("GET /metrics returned empty body")
	}
}

func TestMetricsHandlerThroughFiber(t *testing.T) {
	metrics.Init()

	app := fiber.New()
	app.Use(metrics.HTTPMiddleware())
	app.Get("/metrics", metrics.Handler())

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/metrics", nil), fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status=%d body=%q", resp.StatusCode, string(body))
	}
}

func TestMetricsHandlerAfterUnmatchedRequests(t *testing.T) {
	metrics.Init()

	app := fiber.New()
	app.Use(metrics.HTTPMiddleware())
	app.Get("/metrics", metrics.Handler())

	for _, path := range []string{
		"/robots.txt",
		"/discovery/v1/wallets/scans/not-a-uuid",
		"/%ff%fe",
		"/path/with\"quote",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if _, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false}); err != nil {
			t.Fatalf("request %q: %v", path, err)
		}
	}

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/metrics", nil), fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /metrics status=%d body=%q", resp.StatusCode, string(body))
	}
}

func TestRecordEnrichmentTransition(t *testing.T) {
	m := metrics.Init()
	m.RecordEnrichmentTransition("trigger", "applied")

	rec := httptest.NewRecorder()
	metrics.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	want := `cafe_discovery_enrichment_transitions_total{outcome="applied",source="trigger"}`
	if !strings.Contains(rec.Body.String(), want) {
		t.Fatalf("metrics lack %s", want)
	}
}
