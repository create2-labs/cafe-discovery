package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"cafe-discovery/internal/config"
	"cafe-discovery/internal/domain"
	"cafe-discovery/pkg/scan"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

type failingListRepo struct{ scanResultRepoStub }

func (failingListRepo) ListOwnerWalletScansByAddress(uuid.UUID, string) ([]*domain.ScanResultEntity, error) {
	return nil, errors.New("store down")
}

func offerDetailEntity(id, userID uuid.UUID, status string) *domain.ScanResultEntity {
	return &domain.ScanResultEntity{
		ID: id, UserID: userID, Address: "0x742d35cc6634c0532925a3b844bc454e4438f44e", Status: status,
		AccountType: addressv1.AccountTypeContract,
		Chains:      []addressv1.Chain{{ChainID: 1, Qualification: addressv1.QualificationContract}},
	}
}

func getOfferDetail(t *testing.T, h *DiscoveryHandler, userID, scanID uuid.UUID) (int, map[string]any) {
	t.Helper()
	app := fiber.New(fiber.Config{})
	app.Get("/wallets/scans/:scan_id", func(c fiber.Ctx) error {
		c.Locals("user_id", userID)
		return h.GetDiscoveryV1WalletScan(c)
	})
	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/wallets/scans/"+scanID.String(), nil), fiber.TestConfig{Timeout: 0, FailOnTimeout: false})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("body = %s", raw)
	}
	return resp.StatusCode, doc
}

func offerDetailHandler(repo *scanResultRepoStub) *DiscoveryHandler {
	return &DiscoveryHandler{
		cfgChain: &config.ChainConfig{Blockchains: []config.Blockchain{
			{Name: "chain-b", ChainID: 1, EnrichmentFamilies: []enrichmentrequestv1.Family{enrichmentrequestv1.FamilyDeployer}},
		}},
		scanRead:       NewRepoScanReadStub(repo),
		scanResultRepo: repo,
	}
}

var offerUser = uuid.MustParse("11111111-1111-1111-1111-111111111111")

// CA5.1: the detail of the latest completed contract scan carries the offer.
func TestGetDiscoveryV1WalletScan_LatestScanCarriesOffer(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	ent := offerDetailEntity(id, offerUser, scan.StateSUCCESS)
	repo := &scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{id: ent}, byAddress: []*domain.ScanResultEntity{ent}}
	status, doc := getOfferDetail(t, offerDetailHandler(repo), offerUser, id)
	if status != fiber.StatusOK {
		t.Fatalf("status = %d", status)
	}
	got := jsonList(t, doc["result"].(map[string]any), "orderable_families")
	want := []any{map[string]any{"family": "deployer", "cost": float64(1), "chain_ids": []any{float64(1)}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("orderable_families = %#v, want %#v", got, want)
	}
}

// CA5.4: an older scan of the address carries [].
func TestGetDiscoveryV1WalletScan_OlderScanCarriesNoOffer(t *testing.T) {
	t.Parallel()
	oldID := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	newID := uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb")
	older := offerDetailEntity(oldID, offerUser, scan.StateSUCCESS)
	newer := offerDetailEntity(newID, offerUser, scan.StateSUCCESS)
	repo := &scanResultRepoStub{
		byID:      map[uuid.UUID]*domain.ScanResultEntity{oldID: older, newID: newer},
		byAddress: []*domain.ScanResultEntity{newer, older},
	}
	status, doc := getOfferDetail(t, offerDetailHandler(repo), offerUser, oldID)
	if status != fiber.StatusOK {
		t.Fatalf("status = %d", status)
	}
	if l := jsonList(t, doc["result"].(map[string]any), "orderable_families"); len(l) != 0 {
		t.Fatalf("orderable_families = %v, want []", l)
	}
}

// A repository failure answers 503, never a hidden or invented offer.
func TestGetDiscoveryV1WalletScan_LatestLookupFailureAnswers503(t *testing.T) {
	t.Parallel()
	id := uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa")
	ent := offerDetailEntity(id, offerUser, scan.StateSUCCESS)
	repo := &failingListRepo{scanResultRepoStub{byID: map[uuid.UUID]*domain.ScanResultEntity{id: ent}}}
	h := offerDetailHandler(&repo.scanResultRepoStub)
	h.scanResultRepo = repo
	status, doc := getOfferDetail(t, h, offerUser, id)
	if status != fiber.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", status)
	}
	if doc["error"] != "service_unavailable" {
		t.Fatalf("error = %v", doc["error"])
	}
}
