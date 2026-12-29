package app

import (
	"io"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"cafe-discovery/internal/discoveryroutes"

	"github.com/gofiber/fiber/v3"
)

type testV1WalletHandlers struct {
	last atomic.Value // string: which wallet handler ran
}

func (t *testV1WalletHandlers) GetAllWallets(c fiber.Ctx) error {
	t.last.Store("list")
	return c.SendStatus(fiber.StatusOK)
}

func (t *testV1WalletHandlers) CreateWallet(c fiber.Ctx) error {
	t.last.Store("create")
	return c.SendStatus(fiber.StatusCreated)
}

func (t *testV1WalletHandlers) GetWallet(c fiber.Ctx) error {
	t.last.Store("get:" + c.Params("pubKeyHash"))
	return c.SendStatus(fiber.StatusOK)
}

func (t *testV1WalletHandlers) UpdateWallet(c fiber.Ctx) error {
	t.last.Store("put:" + c.Params("pubKeyHash"))
	return c.SendStatus(fiber.StatusOK)
}

func (t *testV1WalletHandlers) DeleteWallet(c fiber.Ctx) error {
	t.last.Store("del:" + c.Params("pubKeyHash"))
	return c.SendStatus(fiber.StatusOK)
}

func TestDiscoveryV1Routes_WalletsScansNotCapturedAsPubKeyHash(t *testing.T) {
	t.Parallel()
	app := fiber.New(fiber.Config{})
	v1 := app.Group(discoveryroutes.V1Base)
	h := &testV1WalletHandlers{}
	registerDiscoveryV1Routes(v1, nil, nil, h)

	// Literal /wallets/scans must hit 501 stub, not GetWallet(pubKeyHash="scans").
	req := httptest.NewRequest("GET", discoveryroutes.WalletScans, nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotImplemented {
		t.Fatalf("GET .../wallets/scans status = %d, want %d (Not Implemented stub)", resp.StatusCode, fiber.StatusNotImplemented)
	}
	if got := h.last.Load(); got != nil {
		t.Fatalf("wallet handler should not run for .../wallets/scans, last=%v", got)
	}
	_ = resp.Body.Close()

	cbom := httptest.NewRequest("GET", discoveryroutes.WalletScanCBOMByID("550e8400-e29b-41d4-a716-446655440000"), nil)
	respCbom, err := app.Test(cbom, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("GET wallets/scans/:id/cbom: %v", err)
	}
	if respCbom.StatusCode != fiber.StatusNotImplemented {
		t.Fatalf("GET .../wallets/scans/:id/cbom status = %d, want %d", respCbom.StatusCode, fiber.StatusNotImplemented)
	}
	_ = respCbom.Body.Close()

	order := httptest.NewRequest("POST", discoveryroutes.WalletScans+"/550e8400-e29b-41d4-a716-446655440000/enrichments", nil)
	respOrder, err := app.Test(order, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("POST wallets/scans/:id/enrichments: %v", err)
	}
	if respOrder.StatusCode != fiber.StatusNotImplemented {
		t.Fatalf("POST .../wallets/scans/:id/enrichments status = %d, want %d", respOrder.StatusCode, fiber.StatusNotImplemented)
	}
	_ = respOrder.Body.Close()

	del := httptest.NewRequest("DELETE", discoveryroutes.WalletScans+"/"+"550e8400-e29b-41d4-a716-446655440000", nil)
	respDel, err := app.Test(del, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("DELETE wallets/scans: %v", err)
	}
	if respDel.StatusCode != fiber.StatusNotImplemented {
		t.Fatalf("DELETE .../wallets/scans/:id status = %d, want %d", respDel.StatusCode, fiber.StatusNotImplemented)
	}
	_ = respDel.Body.Close()
}

func TestDiscoveryV1Routes_WalletByPubKeyHashUsesParamRoute(t *testing.T) {
	t.Parallel()
	app := fiber.New(fiber.Config{})
	v1 := app.Group(discoveryroutes.V1Base)
	h := &testV1WalletHandlers{}
	registerDiscoveryV1Routes(v1, nil, nil, h)

	req := httptest.NewRequest("GET", discoveryroutes.Wallets+"/0xabc123", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if got, _ := h.last.Load().(string); got != "get:0xabc123" {
		t.Fatalf("last handler = %q, want get:0xabc123", got)
	}
	_ = resp.Body.Close()
}

func TestDiscoveryV1Routes_TLSAndScanStubs(t *testing.T) {
	t.Parallel()
	app := fiber.New(fiber.Config{})
	v1 := app.Group(discoveryroutes.V1Base)
	registerDiscoveryV1Routes(v1, nil, nil, &testV1WalletHandlers{})

	for _, path := range []string{
		discoveryroutes.TLSScans,
		discoveryroutes.TLSScansDefaults,
		discoveryroutes.TLSScanCBOMByID("550e8400-e29b-41d4-a716-446655440000"),
		discoveryroutes.TLSScans + "/" + "550e8400-e29b-41d4-a716-446655440000",
	} {
		req := httptest.NewRequest("GET", path, nil)
		resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		if resp.StatusCode != fiber.StatusNotImplemented {
			t.Fatalf("GET %s status = %d, want %d", path, resp.StatusCode, fiber.StatusNotImplemented)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}

	delTLS := httptest.NewRequest("DELETE", discoveryroutes.TLSScans+"/"+"550e8400-e29b-41d4-a716-446655440000", nil)
	respDel, err := app.Test(delTLS, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("DELETE tls scan: %v", err)
	}
	if respDel.StatusCode != fiber.StatusNotImplemented {
		t.Fatalf("DELETE .../tls/scans/:id status = %d, want %d", respDel.StatusCode, fiber.StatusNotImplemented)
	}
	_, _ = io.Copy(io.Discard, respDel.Body)
	_ = respDel.Body.Close()

	post := httptest.NewRequest("POST", discoveryroutes.PostScan, nil)
	resp, err := app.Test(post, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("POST /scan: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotImplemented {
		t.Fatalf("POST .../scan status = %d, want %d", resp.StatusCode, fiber.StatusNotImplemented)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}
