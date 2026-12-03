package cbom

import (
	"encoding/json"
	"testing"
	"time"

	"cafe-discovery/internal/domain"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
)

func eoaEntity() *domain.ScanResultEntity {
	return &domain.ScanResultEntity{
		Address:     "0xAbC",
		AccountType: addressv1.AccountTypeEOA,
		Algorithm:   domain.AlgorithmECDSAsecp256k1,
		NISTLevel:   domain.NISTLevel1,
		KeyExposed:  true,
		RiskScore:   0.85,
	}
}

func toDoc(t *testing.T, out map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

// CA1.4: an eoa presents its algorithm component.
func TestWallet_CycloneDXEnvelope(t *testing.T) {
	t.Parallel()
	at := time.Date(2025, 1, 15, 10, 30, 0, 123, time.UTC)
	e := eoaEntity()
	e.ObservedAt = &at
	e.Chains = []addressv1.Chain{{ChainID: 10}, {ChainID: 1}}
	doc := toDoc(t, Wallet(e, "0xabc"))
	if len(doc) == 0 {
		t.Fatal("expected non-nil CBOM")
	}
	for _, k := range []string{"address", "account_type", "algorithm", "nist_level", "key_exposed", "risk_score",
		"public_key", "transaction_hash", "exposed_network", "public_key_recovery", "chain_ids", "related_addresses", "scanned_at", "cbom"} {
		if _, ok := doc[k]; !ok {
			t.Errorf("missing key %q", k)
		}
	}
	for _, k := range []string{"type", "networks", "delegations"} {
		if _, ok := doc[k]; ok {
			t.Errorf("removed key %q present", k)
		}
	}
	if doc["address"] != "0xabc" || doc["account_type"] != "eoa" || doc["scanned_at"] != "2025-01-15T10:30:00.000000123Z" {
		t.Fatalf("address/account_type/scanned_at = %v / %v / %v", doc["address"], doc["account_type"], doc["scanned_at"])
	}
	if ids, _ := doc["chain_ids"].([]any); len(ids) != 2 || ids[0] != float64(1) || ids[1] != float64(10) {
		t.Fatalf("chain_ids = %v", doc["chain_ids"])
	}
	inner, _ := doc["cbom"].(map[string]any)
	if inner["bomFormat"] != "CycloneDX" || inner["specVersion"] != "1.7" {
		t.Fatalf("envelope = %v", inner)
	}
	if comps, _ := inner["components"].([]any); len(comps) != 1 {
		t.Fatalf("components = %v", inner["components"])
	}
}

func TestWallet_PublishesRecoveryFields(t *testing.T) {
	t.Parallel()
	e := eoaEntity()
	e.PublicKey, e.TransactionHash, e.ExposedNetwork = "0x04abcd", "0xhash", "ethereum"
	e.PublicKeyRecovery = domain.PublicKeyRecoveryRecovered
	out := Wallet(e, "0xabc")
	if out == nil {
		t.Fatal("expected non-nil CBOM")
	}
	if out["public_key"] != "0x04abcd" || out["transaction_hash"] != "0xhash" || out["exposed_network"] != "ethereum" ||
		out["public_key_recovery"] != string(domain.PublicKeyRecoveryRecovered) {
		t.Fatalf("recovery proof = %#v", out)
	}
}

func TestWallet_NilRelatedEncodesAsEmptyArray(t *testing.T) {
	t.Parallel()
	out := Wallet(eoaEntity(), "0xabc")
	if out == nil {
		t.Fatal("expected non-nil CBOM")
	}
	doc := toDoc(t, out)
	if r, ok := doc["related_addresses"].([]any); !ok || len(r) != 0 {
		t.Fatalf("related_addresses = %#v", doc["related_addresses"])
	}
}
