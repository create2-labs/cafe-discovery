package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"cafe-discovery/internal/config"
	"cafe-discovery/internal/domain"
	"cafe-discovery/pkg/scan"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func TestListDiscoveryV1WalletScans_ChainIDWithoutAddress(t *testing.T) {
	t.Parallel()
	h := &DiscoveryHandler{
		cfgChain: &config.ChainConfig{},
		scanRead: nil,
	}
	app := fiber.New(fiber.Config{})
	app.Get("/wallets/scans", func(c fiber.Ctx) error {
		c.Locals("user_id", uuid.MustParse("11111111-1111-1111-1111-111111111111"))
		return h.ListDiscoveryV1WalletScans(c)
	})
	req := httptest.NewRequest(http.MethodGet, "/wallets/scans?chain_id=1", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
}

func TestListDiscoveryV1TLSScans_ForbiddenAddressQuery(t *testing.T) {
	t.Parallel()
	h := &TLSHandler{scanRead: nil}
	app := fiber.New(fiber.Config{})
	app.Get("/tls/scans", func(c fiber.Ctx) error {
		c.Locals("user_id", uuid.MustParse("22222222-2222-2222-2222-222222222222"))
		return h.ListDiscoveryV1TLSScans(c)
	})
	req := httptest.NewRequest(http.MethodGet, "/tls/scans?address=0xabc", nil)
	resp, err := app.Test(req, fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("status = %d, want 400", resp.StatusCode)
	}
	_, _ = io.Copy(io.Discard, resp.Body)
}

func TestWalletScanListItemV1_ChainIDsFromObservedChains(t *testing.T) {
	t.Parallel()
	success := &domain.ScanResultEntity{
		Status: scan.StateSUCCESS,
		Chains: []addressv1.Chain{
			{ChainID: 137, Qualification: addressv1.QualificationEOA},
			{ChainID: 1, Qualification: addressv1.QualificationEOA},
		},
		UnobservedChainIDs: []int64{10},
	}
	// CA2.1: the observed chains are listed, sorted. CA2.2: the unobserved chain 10 is absent.
	got, ok := walletScanListItemV1(success)["chain_ids"].([]int64)
	if !ok || !slices.Equal(got, []int64{1, 137}) {
		t.Fatalf("chain_ids = %v, want [1 137]", got)
	}

	// Before SUCCESS nothing is observed: an empty list, never null.
	running := &domain.ScanResultEntity{Status: scan.StateRUNNING}
	got, ok = walletScanListItemV1(running)["chain_ids"].([]int64)
	if !ok || got == nil || len(got) != 0 {
		t.Fatalf("RUNNING chain_ids = %#v, want non-nil empty", got)
	}
}
