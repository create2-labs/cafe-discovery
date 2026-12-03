package handler

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/persistence/scanpending"
	"cafe-discovery/pkg/scan"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func TestGetDiscoveryV1WalletScanCBOM_Success200(t *testing.T) {
	t.Parallel()
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	scanID := uuid.MustParse("550e8400-e29b-41d4-a716-446655440000")
	ent := &domain.ScanResultEntity{
		ID:          scanID,
		UserID:      userID,
		Address:     "0x742d35Cc6634C0532925a3b844Bc454e4438f44e",
		AccountType: addressv1.AccountTypeEOA,
		Algorithm:   domain.AlgorithmECDSAsecp256k1,
		NISTLevel:   domain.NISTLevel1,
		Status:      scan.StateSUCCESS,
		RiskScore:   0.5,
		Networks:    `["ethereum-mainnet"]`,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}
	h := &DiscoveryHandler{
		scanRead: NewRepoScanReadStub(&scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{scanID: ent}}, nil),
	}
	app := fiber.New()
	app.Get("/wallets/scans/:scan_id/cbom", func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		return h.GetDiscoveryV1WalletScanCBOM(c)
	})

	req := httptest.NewRequest("GET", "/wallets/scans/"+scanID.String()+"/cbom", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	var out map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	inner, ok := out["cbom"].(map[string]any)
	if !ok || inner["bomFormat"] != "CycloneDX" {
		t.Fatalf("cbom envelope missing or invalid: %v", out["cbom"])
	}
	if out["address"] != "0x742d35cc6634c0532925a3b844bc454e4438f44e" {
		t.Fatalf("address = %v, want normalized lowercase", out["address"])
	}
}

func TestGetDiscoveryV1WalletScanCBOM_NonSuccess404(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		status string
		errMsg string
	}{
		{name: "running", status: scan.StateRUNNING},
		{name: "failed", status: scan.StateFAILED},
		{name: "plan_limit_exceeded", status: scan.StateFAILED, errMsg: scan.ErrPlanLimitExceeded},
		{name: "timeout", status: scan.StateTIMEOUT},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
			scanID := uuid.New()
			ent := &domain.ScanResultEntity{
				ID: scanID, UserID: userID, Address: "0xabc", Status: tc.status, Error: tc.errMsg,
				AccountType: addressv1.AccountTypeEOA, Algorithm: domain.AlgorithmECDSAsecp256k1, NISTLevel: 1,
			}
			h := &DiscoveryHandler{
				scanRead: NewRepoScanReadStub(&scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{scanID: ent}}, nil),
			}
			app := fiber.New()
			app.Get("/wallets/scans/:scan_id/cbom", func(c fiber.Ctx) error {
				c.Locals("user_id", userID)
				return h.GetDiscoveryV1WalletScanCBOM(c)
			})
			req := httptest.NewRequest("GET", "/wallets/scans/"+scanID.String()+"/cbom", nil)
			resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			if resp.StatusCode != fiber.StatusNotFound {
				t.Fatalf("status = %d, want 404", resp.StatusCode)
			}
			var out map[string]any
			_ = json.NewDecoder(resp.Body).Decode(&out)
			if out["error"] != "not_found" {
				t.Fatalf("error = %v, want not_found", out["error"])
			}
		})
	}
}

func TestGetDiscoveryV1WalletScanCBOM_NotFound404(t *testing.T) {
	t.Parallel()
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	scanID := uuid.New()
	h := &DiscoveryHandler{scanRead: NewRepoScanReadStub(&scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{}}, nil)}
	app := fiber.New()
	app.Get("/wallets/scans/:scan_id/cbom", func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		return h.GetDiscoveryV1WalletScanCBOM(c)
	})
	req := httptest.NewRequest("GET", "/wallets/scans/"+scanID.String()+"/cbom", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

func TestGetDiscoveryV1WalletScanCBOM_Pending404(t *testing.T) {
	t.Parallel()
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	scanID := uuid.New()
	pending := newMemoryPendingV1Repo()
	_, _ = pending.ReserveWallet(context.TODO(), userID, "", &scanpending.Record{
		ScanID: scanID, UserID: userID, Family: "wallet", Address: "0xabc",
	})
	h := &DiscoveryHandler{
		scanRead:    NewRepoScanReadStub(&scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{}}, nil),
		scanPending: pending,
	}
	app := fiber.New()
	app.Get("/wallets/scans/:scan_id/cbom", func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		return h.GetDiscoveryV1WalletScanCBOM(c)
	})
	req := httptest.NewRequest("GET", "/wallets/scans/"+scanID.String()+"/cbom", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatalf("app.Test: %v", err)
	}
	if resp.StatusCode != fiber.StatusNotFound {
		t.Fatalf("status = %d, want 404", resp.StatusCode)
	}
}

// CA1.4: a contract, a blank, or a scan without account type has no CBOM.
func TestGetDiscoveryV1WalletScanCBOM_NotEOA404(t *testing.T) {
	t.Parallel()
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	for _, at := range []addressv1.AccountType{addressv1.AccountTypeContract, addressv1.AccountTypeBlank, ""} {
		t.Run("account_type_"+string(at), func(t *testing.T) {
			t.Parallel()
			scanID := uuid.New()
			ent := &domain.ScanResultEntity{ID: scanID, UserID: userID, Address: "0xabc", Status: scan.StateSUCCESS, AccountType: at}
			h := &DiscoveryHandler{
				scanRead: NewRepoScanReadStub(&scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{scanID: ent}}, nil),
			}
			app := fiber.New()
			app.Get("/wallets/scans/:scan_id/cbom", func(c fiber.Ctx) error {
				c.Locals("user_id", userID)
				return h.GetDiscoveryV1WalletScanCBOM(c)
			})
			resp, err := app.Test(httptest.NewRequest("GET", "/wallets/scans/"+scanID.String()+"/cbom", nil), fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
			if err != nil {
				t.Fatalf("app.Test: %v", err)
			}
			if resp.StatusCode != fiber.StatusNotFound {
				t.Fatalf("status = %d, want 404", resp.StatusCode)
			}
			var out map[string]any
			_ = json.NewDecoder(resp.Body).Decode(&out)
			if out["error"] != "not_found" || out["message"] != "scan not found" {
				t.Fatalf("body = %v", out)
			}
			if _, ok := out["cbom"]; ok {
				t.Fatal("cbom must be absent")
			}
		})
	}
}
