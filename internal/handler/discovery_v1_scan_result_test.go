package handler

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/service"
	"cafe-discovery/pkg/scan"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

// resultDoc encodes the result as the API does and decodes it generically.
func resultDoc(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func assertNoRemovedKeys(t *testing.T, doc map[string]any) {
	t.Helper()
	for _, k := range []string{"wallet_type", "type", "networks", "delegations"} {
		if _, ok := doc[k]; ok {
			t.Fatalf("removed key %q is still served", k)
		}
	}
}

func jsonList(t *testing.T, doc map[string]any, key string) []any {
	t.Helper()
	l, ok := doc[key].([]any)
	if !ok {
		t.Fatalf("%s = %#v, want a JSON array", key, doc[key])
	}
	return l
}

func TestWalletScanResultV1_EOA(t *testing.T) {
	t.Parallel()
	observed := time.Date(2026, 10, 5, 8, 47, 0, 123, time.UTC)
	nonce, exposed := uint64(5), false
	designator := "0x1111111111111111111111111111111111111111"
	ent := &domain.ScanResultEntity{
		ID:          uuid.MustParse("aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"),
		Address:     "0xAbCdEf0123456789abcdef0123456789AbCdEf01",
		AccountType: addressv1.AccountTypeEOA,
		ObservedAt:  &observed,
		Algorithm:   "ECDSA",
		NISTLevel:   2,
		RiskScore:   0.42,
		KeyExposed:  true,
		Chains: []addressv1.Chain{
			{ChainID: 8453, Qualification: addressv1.QualificationEOA, KeyExposed: ptr(true)}, // CA2.6: no nonce
			{ChainID: 1, Qualification: addressv1.QualificationEOA, Nonce: &nonce, KeyExposed: &exposed},
		},
		UnobservedChainIDs: []int64{10},
		RelatedAddresses: []domain.RelatedAddress{
			{ChainID: 8453, Role: addressv1.RelatedRoleDelegationTarget, Address: designator},
		},
		Status:    scan.StateSUCCESS,
		UpdatedAt: observed.Add(time.Hour),
	}
	doc := resultDoc(t, walletScanResultV1(ent, nil))
	assertNoRemovedKeys(t, doc)
	if doc["account_type"] != "eoa" { // CA1.2
		t.Fatalf("account_type = %v", doc["account_type"])
	}
	if doc["observed_at"] != observed.Format(time.RFC3339Nano) { // CA1.5
		t.Fatalf("observed_at = %v", doc["observed_at"])
	}
	if doc["scanned_at"] != doc["observed_at"] {
		t.Fatalf("scanned_at = %v", doc["scanned_at"])
	}
	if doc["algorithm"] != "ECDSA" || doc["nist_level"] != float64(2) || doc["risk_score"] != 0.42 || doc["key_exposed"] != true {
		t.Fatalf("posture fields = %#v", doc)
	}
	if got := jsonList(t, doc, "chain_ids"); len(got) != 2 || got[0] != float64(1) || got[1] != float64(8453) { // CA2.1
		t.Fatalf("chain_ids = %v", got)
	}
	chains := jsonList(t, doc, "chains")
	if len(chains) != 2 {
		t.Fatalf("chains = %v", chains)
	}
	for _, c := range chains {
		if c.(map[string]any)["qualification"] != "eoa" { // CA1.2, CA2.1
			t.Fatalf("chain = %v", c)
		}
	}
	d := chains[0].(map[string]any) // CA2.6, CA1.3: designator chain, key exposed, no nonce
	if d["chain_id"] != float64(8453) || d["key_exposed"] != true {
		t.Fatalf("designator chain = %v", d)
	}
	if _, ok := d["nonce"]; ok {
		t.Fatalf("designator chain must omit nonce: %v", d)
	}
	if n := chains[1].(map[string]any); n["nonce"] != float64(5) || n["key_exposed"] != false {
		t.Fatalf("plain chain = %v", n)
	}
	rel := jsonList(t, doc, "related_addresses") // CA1.3
	if len(rel) != 1 {
		t.Fatalf("related_addresses = %v", rel)
	}
	if r := rel[0].(map[string]any); r["chain_id"] != float64(8453) || r["role"] != "delegation_target" || r["address"] != designator {
		t.Fatalf("related address = %v", r)
	}
	if u := jsonList(t, doc, "unobserved_chain_ids"); len(u) != 1 || u[0] != float64(10) {
		t.Fatalf("unobserved_chain_ids = %v", u)
	}
	if len(jsonList(t, doc, "anomalies")) != 0 {
		t.Fatalf("anomalies = %v", doc["anomalies"])
	}
}

func TestWalletScanResultV1_Contract(t *testing.T) {
	t.Parallel()
	observed := time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)
	nonce := uint64(0)
	target := "0x2222222222222222222222222222222222222222"
	ent := &domain.ScanResultEntity{
		Address:     "0x3333333333333333333333333333333333333333",
		AccountType: addressv1.AccountTypeContract,
		ObservedAt:  &observed,
		Chains: []addressv1.Chain{
			{ChainID: 1, Qualification: addressv1.QualificationContract},
			{ChainID: 10, Qualification: addressv1.QualificationNotDeployed, Nonce: &nonce},
		},
		Anomalies: []addressv1.Anomaly{addressv1.AnomalyContractWithEOAActivity},
		RelatedAddresses: []domain.RelatedAddress{
			{ChainID: 10, Role: addressv1.RelatedRoleDelegationTarget, Address: target},
		},
		Status: scan.StateSUCCESS,
	}
	doc := resultDoc(t, walletScanResultV1(ent, nil))
	assertNoRemovedKeys(t, doc)
	if doc["account_type"] != "contract" {
		t.Fatalf("account_type = %v", doc["account_type"])
	}
	chains := jsonList(t, doc, "chains")
	if len(chains) != 2 || chains[0].(map[string]any)["qualification"] != "contract" || chains[1].(map[string]any)["qualification"] != "not_deployed" { // CA1.1
		t.Fatalf("chains = %v", chains)
	}
	if _, ok := chains[0].(map[string]any)["nonce"]; ok {
		t.Fatalf("contract chain must omit nonce: %v", chains[0])
	}
	if a := jsonList(t, doc, "anomalies"); len(a) != 1 || a[0] != "contract_with_eoa_activity" { // CA1.7
		t.Fatalf("anomalies = %v", a)
	}
	rel := jsonList(t, doc, "related_addresses")
	if len(rel) != 1 || rel[0].(map[string]any)["role"] != "delegation_target" || rel[0].(map[string]any)["address"] != target {
		t.Fatalf("related_addresses = %v", rel)
	}
}

func TestWalletScanResultV1_Blank(t *testing.T) {
	t.Parallel()
	observed := time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)
	nonce := uint64(0)
	ent := &domain.ScanResultEntity{
		Address:     "0x4444444444444444444444444444444444444444",
		AccountType: addressv1.AccountTypeBlank,
		ObservedAt:  &observed,
		Chains:      []addressv1.Chain{{ChainID: 1, Qualification: addressv1.QualificationBlank, Nonce: &nonce}},
		Status:      scan.StateSUCCESS,
	}
	doc := resultDoc(t, walletScanResultV1(ent, nil))
	assertNoRemovedKeys(t, doc)
	if doc["account_type"] != "blank" {
		t.Fatalf("account_type = %v", doc["account_type"])
	}
	c := jsonList(t, doc, "chains")[0].(map[string]any) // CA1.4
	if c["qualification"] != "blank" || c["nonce"] != float64(0) {
		t.Fatalf("chain = %v", c)
	}
	if _, ok := c["key_exposed"]; ok {
		t.Fatalf("blank chain must omit key_exposed: %v", c)
	}
	if doc["algorithm"] != "" || doc["key_exposed"] != false || doc["current_pq_posture"] != "unknown" {
		t.Fatalf("posture fields = %#v", doc)
	}
}

func TestWalletScanResultV1_UnobservedChainCarriesNoQualification(t *testing.T) {
	t.Parallel()
	observed := time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)
	nonce, exposed := uint64(1), true
	ent := &domain.ScanResultEntity{
		Address:            "0x5555555555555555555555555555555555555555",
		AccountType:        addressv1.AccountTypeEOA,
		ObservedAt:         &observed,
		Chains:             []addressv1.Chain{{ChainID: 1, Qualification: addressv1.QualificationEOA, Nonce: &nonce, KeyExposed: &exposed}},
		UnobservedChainIDs: []int64{10},
		Status:             scan.StateSUCCESS,
	}
	doc := resultDoc(t, walletScanResultV1(ent, nil))
	if u := jsonList(t, doc, "unobserved_chain_ids"); len(u) != 1 || u[0] != float64(10) { // CA2.2
		t.Fatalf("unobserved_chain_ids = %v", u)
	}
	if ids := jsonList(t, doc, "chain_ids"); len(ids) != 1 || ids[0] != float64(1) {
		t.Fatalf("chain_ids = %v", ids)
	}
	for _, c := range jsonList(t, doc, "chains") {
		if c.(map[string]any)["chain_id"] == float64(10) {
			t.Fatalf("unobserved chain presented in chains: %v", c)
		}
	}
}

func TestWalletScanResultV1_FailedScan(t *testing.T) {
	t.Parallel()
	updated := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	ent := &domain.ScanResultEntity{
		Address:   "0x6666666666666666666666666666666666666666",
		Status:    scan.StateFAILED,
		UpdatedAt: updated,
	}
	doc := resultDoc(t, walletScanResultV1(ent, nil))
	assertNoRemovedKeys(t, doc)
	for _, k := range []string{"account_type", "observed_at"} {
		if _, ok := doc[k]; ok {
			t.Fatalf("failed scan must omit %q", k)
		}
	}
	for _, k := range []string{"chain_ids", "chains", "unobserved_chain_ids", "related_addresses", "anomalies", "enrichments"} {
		if l := jsonList(t, doc, k); len(l) != 0 {
			t.Fatalf("%s = %v, want []", k, l)
		}
	}
	if doc["scanned_at"] != updated.Format(time.RFC3339Nano) {
		t.Fatalf("scanned_at = %v", doc["scanned_at"])
	}
}

func TestWalletScanResultV1_recoveryFieldsAndScanTime(t *testing.T) {
	t.Parallel()
	created := time.Date(2026, 10, 5, 8, 0, 0, 0, time.UTC)
	updated := created.Add(time.Hour)
	observed := time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)
	ent := &domain.ScanResultEntity{
		Address:           "0x742d35cc6634c0532925a3b844bc454e4438f44e",
		AccountType:       addressv1.AccountTypeEOA,
		ObservedAt:        &observed,
		Algorithm:         domain.AlgorithmECDSAsecp256k1,
		Status:            scan.StateSUCCESS,
		PublicKey:         "0x04abcd",
		TransactionHash:   "0xhash",
		ExposedNetwork:    "ethereum",
		PublicKeyRecovery: domain.PublicKeyRecoveryRecovered,
		CreatedAt:         created,
		UpdatedAt:         updated,
	}
	body := walletScanResultV1(ent, nil)
	if _, ok := body["first_seen"]; ok {
		t.Fatalf("first_seen = %v", body["first_seen"])
	}
	if _, ok := body["last_seen"]; ok {
		t.Fatalf("last_seen = %v", body["last_seen"])
	}
	if body["public_key"] != "0x04abcd" {
		t.Fatalf("public_key = %v", body["public_key"])
	}
	if body["transaction_hash"] != "0xhash" {
		t.Fatalf("transaction_hash = %v", body["transaction_hash"])
	}
	if body["exposed_network"] != "ethereum" {
		t.Fatalf("exposed_network = %v", body["exposed_network"])
	}
	if body["public_key_recovery"] != string(domain.PublicKeyRecoveryRecovered) {
		t.Fatalf("public_key_recovery = %v", body["public_key_recovery"])
	}
	// CA1.5: the scan time is the observation time, not the last update.
	want := observed.Format(time.RFC3339Nano)
	if body["observed_at"] != want || body["scanned_at"] != want {
		t.Fatalf("observed_at = %v, scanned_at = %v, want %s", body["observed_at"], body["scanned_at"], want)
	}
}

func TestWalletScanResultV1_scanTimeFallsBackToUpdatedAt(t *testing.T) {
	t.Parallel()
	updated := time.Date(2026, 10, 5, 9, 0, 0, 0, time.UTC)
	ent := &domain.ScanResultEntity{
		Address:   "0x742d35cc6634c0532925a3b844bc454e4438f44e",
		Algorithm: domain.AlgorithmECDSAsecp256k1,
		Status:    scan.StateSUCCESS,
		UpdatedAt: updated,
	}
	body := walletScanResultV1(ent, nil)
	if body["public_key"] != "" || body["transaction_hash"] != "" || body["exposed_network"] != "" {
		t.Fatalf("empty recovery proof = %#v", body)
	}
	if body["public_key_recovery"] != "" {
		t.Fatalf("public_key_recovery = %v", body["public_key_recovery"])
	}
	if _, ok := body["observed_at"]; ok {
		t.Fatalf("observed_at = %v, want absent", body["observed_at"])
	}
	if body["scanned_at"] != updated.Format(time.RFC3339Nano) {
		t.Fatalf("scanned_at = %v", body["scanned_at"])
	}
}

func ptr[T any](v T) *T { return &v }

func TestTlsScanResultBodyV1_UIFields(t *testing.T) {
	t.Parallel()
	ent := &domain.TLSScanResultEntity{
		ID:              uuid.MustParse("bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"),
		URL:             "https://example.com",
		Host:            "example.com",
		Port:            443,
		ProtocolVersion: "TLS1.3",
		NISTLevel:       3,
		RiskScore:       0.15,
		PQCRisk:         "safe",
		Certificate:     `{"subject":"CN=example.com","issuer":"CN=CA","signature_algorithm":"sha256WithRSA","not_after":"2027-01-01T00:00:00Z"}`,
		CipherSuites:    `[{"name":"TLS_AES_128_GCM_SHA256","key_exchange":"x25519","nist_level":3}]`,
		Default:         true,
		Status:          scan.StateSUCCESS,
		CreatedAt:       time.Now().UTC(),
	}
	body := tlsScanResultBodyV1(ent)
	if body["risk_score"] != 0.15 {
		t.Fatalf("risk_score = %v", body["risk_score"])
	}
	if body["default"] != true {
		t.Fatalf("default = %v", body["default"])
	}
	suites, ok := body["cipher_suites"].([]domain.CipherSuiteInfo)
	if !ok || len(suites) != 1 {
		t.Fatalf("cipher_suites = %T %#v", body["cipher_suites"], body["cipher_suites"])
	}
	if body["endpoint"] != "https://example.com" {
		t.Fatalf("endpoint = %v", body["endpoint"])
	}
}

func TestTlsScanDetailV1_DefaultFlag(t *testing.T) {
	t.Parallel()
	ent := &domain.TLSScanResultEntity{
		ID:      uuid.New(),
		URL:     "https://catalog.example",
		Status:  scan.StateSUCCESS,
		Default: true,
	}
	raw, err := json.Marshal(tlsScanDetailV1(ent))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["is_default"] != true {
		t.Fatalf("is_default = %v", doc["is_default"])
	}
	if _, ok := doc["result"]; !ok {
		t.Fatal("expected result on terminal default scan")
	}
}

// CA4.1, CA4.2, CA4.3, CA4.4, CA4.7: the public enrichments object keeps the stored status and outcomes.
func TestWalletScanResultV1_Enrichments(t *testing.T) {
	t.Parallel()
	enrID := uuid.MustParse("cccccccc-cccc-4ccc-8ccc-cccccccccccc")
	txHash := "0x3333333333333333333333333333333333333333333333333333333333333333"
	cases := []struct {
		name string
		enr  domain.ScanEnrichment
		want map[string]any
	}{
		{
			name: "pending while the scan is terminal (CA4.1)",
			enr: domain.ScanEnrichment{EnrichmentID: enrID, Family: "history", Status: "PENDING", Chains: []domain.EnrichmentChain{
				{ChainID: 1, Outcome: "pending"},
				{ChainID: 8453, Outcome: "not_observed"},
				{ChainID: 10, Outcome: "error", Code: "nonce_unread"},
			}},
			want: map[string]any{"enrichment_id": enrID.String(), "family": "history", "status": "PENDING", "chains": []any{
				map[string]any{"chain_id": float64(1), "outcome": "pending"},
				map[string]any{"chain_id": float64(8453), "outcome": "not_observed"},
				map[string]any{"chain_id": float64(10), "outcome": "error", "code": "nonce_unread"},
			}},
		},
		{
			name: "done with an observed chain (CA4.2)",
			enr: domain.ScanEnrichment{EnrichmentID: enrID, Family: "history", Status: "DONE", Chains: []domain.EnrichmentChain{
				{ChainID: 1, Outcome: "observed", TransactionHash: txHash},
			}},
			want: map[string]any{"enrichment_id": enrID.String(), "family": "history", "status": "DONE", "chains": []any{
				map[string]any{"chain_id": float64(1), "outcome": "observed", "transaction_hash": txHash},
			}},
		},
		{
			name: "error after the abandon (CA4.4)",
			enr: domain.ScanEnrichment{EnrichmentID: enrID, Family: "history", Status: "ERROR", Error: "timeout", Chains: []domain.EnrichmentChain{
				{ChainID: 1, Outcome: "error"},
			}},
			want: map[string]any{"enrichment_id": enrID.String(), "family": "history", "status": "ERROR", "error": "timeout", "chains": []any{
				map[string]any{"chain_id": float64(1), "outcome": "error"},
			}},
		},
		{
			name: "zero nonce done with not_observed chains (CA4.3, CA4.7)",
			enr: domain.ScanEnrichment{EnrichmentID: enrID, Family: "history", Status: "DONE", Chains: []domain.EnrichmentChain{
				{ChainID: 1, Outcome: "not_observed"},
				{ChainID: 8453, Outcome: "not_observed"},
			}},
			want: map[string]any{"enrichment_id": enrID.String(), "family": "history", "status": "DONE", "chains": []any{
				map[string]any{"chain_id": float64(1), "outcome": "not_observed"},
				map[string]any{"chain_id": float64(8453), "outcome": "not_observed"},
			}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			observed := time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)
			ent := &domain.ScanResultEntity{
				Address:     "0x5555555555555555555555555555555555555555",
				AccountType: addressv1.AccountTypeEOA,
				ObservedAt:  &observed,
				Status:      scan.StateSUCCESS,
				Enrichments: []domain.ScanEnrichment{tc.enr},
			}
			list := jsonList(t, resultDoc(t, walletScanResultV1(ent, nil)), "enrichments")
			if len(list) != 1 || !reflect.DeepEqual(list[0], tc.want) {
				t.Fatalf("enrichments = %#v, want [%#v]", list, tc.want)
			}
		})
	}
}

// CA4.1: a scan without enrichment serves an empty list, not a missing key.
func TestWalletScanResultV1_NoEnrichmentsServesEmptyList(t *testing.T) {
	t.Parallel()
	doc := resultDoc(t, walletScanResultV1(&domain.ScanResultEntity{Address: "0x5555555555555555555555555555555555555555", Status: scan.StateSUCCESS}, nil))
	if l := jsonList(t, doc, "enrichments"); len(l) != 0 {
		t.Fatalf("enrichments = %v, want []", l)
	}
}

// CA5.1: the offers are served as {family, cost, chain_ids}; no offer serves [] (not a missing key).
func TestWalletScanResultV1_OrderableFamilies(t *testing.T) {
	t.Parallel()
	ent := &domain.ScanResultEntity{Address: "0x5555555555555555555555555555555555555555", Status: scan.StateSUCCESS}
	offers := []service.OrderableFamily{{Family: enrichmentrequestv1.FamilyDeployer, Cost: 1, ChainIDs: []int64{1, 137}}}
	got := jsonList(t, resultDoc(t, walletScanResultV1(ent, offers)), "orderable_families")
	want := []any{map[string]any{"family": "deployer", "cost": float64(1), "chain_ids": []any{float64(1), float64(137)}}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("orderable_families = %#v, want %#v", got, want)
	}
	for _, none := range [][]service.OrderableFamily{nil, {}} {
		if l := jsonList(t, resultDoc(t, walletScanResultV1(ent, none)), "orderable_families"); len(l) != 0 {
			t.Fatalf("orderable_families = %v, want []", l)
		}
	}
}
