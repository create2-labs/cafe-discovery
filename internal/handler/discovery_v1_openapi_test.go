package handler

import (
	"os"
	"reflect"
	"sort"
	"testing"
	"time"

	"cafe-discovery/internal/domain"
	"cafe-discovery/pkg/scan"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
	"gopkg.in/yaml.v3"
)

func stringList(t *testing.T, v any) []string {
	t.Helper()
	items, ok := v.([]any)
	if !ok {
		t.Fatalf("not a list: %#v", v)
	}
	out := make([]string, 0, len(items))
	for _, item := range items {
		s, ok := item.(string)
		if !ok {
			t.Fatalf("not a string: %#v", item)
		}
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestWalletScanResultOpenAPI(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../openapi/discovery-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	schemas := yamlMap(t, yamlMap(t, doc, "components"), "schemas")
	if _, ok := schemas["WalletDelegation"]; ok {
		t.Fatal("WalletDelegation must be removed")
	}

	result := yamlMap(t, schemas, "WalletScanResult")
	wantProps := []string{
		"account_type", "algorithm", "anomalies", "chain_ids", "chains", "current_pq_posture",
		"enrichments", "exposed_network", "key_exposed", "nist_level", "observations", "observed_at",
		"orderable_families", "public_key", "public_key_recovery", "related_addresses", "risk_score", "scanned_at",
		"target_address", "transaction_hash", "unobserved_chain_ids",
	}
	props := yamlMap(t, result, "properties")
	if got := sortedKeys(props); !reflect.DeepEqual(got, wantProps) {
		t.Fatalf("properties = %v, want %v", got, wantProps)
	}
	wantRequired := []string{
		"anomalies", "chain_ids", "chains", "enrichments", "exposed_network", "orderable_families",
		"public_key", "public_key_recovery", "related_addresses", "transaction_hash", "unobserved_chain_ids",
	}
	if got := stringList(t, result["required"]); !reflect.DeepEqual(got, wantRequired) {
		t.Fatalf("required = %v, want %v", got, wantRequired)
	}
	accountType := yamlMap(t, props, "account_type")
	if got := stringList(t, accountType["enum"]); !reflect.DeepEqual(got, []string{"blank", "contract", "eoa"}) {
		t.Fatalf("account_type enum = %v", got)
	}

	chain := yamlMap(t, schemas, "AddressQualificationChain")
	chainProps := yamlMap(t, chain, "properties")
	if got := sortedKeys(chainProps); !reflect.DeepEqual(got, []string{"chain_id", "key_exposed", "nonce", "qualification"}) {
		t.Fatalf("chain properties = %v", got)
	}
	if got := stringList(t, chain["required"]); !reflect.DeepEqual(got, []string{"chain_id", "qualification"}) {
		t.Fatalf("chain required = %v", got)
	}
	qualification := yamlMap(t, chainProps, "qualification")
	if got := stringList(t, qualification["enum"]); !reflect.DeepEqual(got, []string{"blank", "contract", "eoa", "not_deployed"}) {
		t.Fatalf("qualification enum = %v", got)
	}

	// CA4.1-CA4.4, CA4.7: the enrichment schemas and their two enums.
	enr := yamlMap(t, schemas, "ScanEnrichment")
	enrProps := yamlMap(t, enr, "properties")
	if got := sortedKeys(enrProps); !reflect.DeepEqual(got, []string{"chains", "enrichment_id", "error", "family", "status"}) {
		t.Fatalf("ScanEnrichment properties = %v", got)
	}
	if got := stringList(t, enr["required"]); !reflect.DeepEqual(got, []string{"chains", "enrichment_id", "family", "status"}) {
		t.Fatalf("ScanEnrichment required = %v", got)
	}
	if got := stringList(t, yamlMap(t, enrProps, "status")["enum"]); !reflect.DeepEqual(got, []string{"DONE", "ERROR", "PENDING", "RUNNING"}) {
		t.Fatalf("ScanEnrichment status enum = %v", got)
	}
	enrChain := yamlMap(t, schemas, "EnrichmentChain")
	enrChainProps := yamlMap(t, enrChain, "properties")
	if got := sortedKeys(enrChainProps); !reflect.DeepEqual(got, []string{"chain_id", "code", "creation_tx_hash", "deployer", "outcome", "transaction_hash"}) {
		t.Fatalf("EnrichmentChain properties = %v", got)
	}
	if got := stringList(t, enrChain["required"]); !reflect.DeepEqual(got, []string{"chain_id", "outcome"}) {
		t.Fatalf("EnrichmentChain required = %v", got)
	}
	if got := stringList(t, yamlMap(t, enrChainProps, "outcome")["enum"]); !reflect.DeepEqual(got, []string{"error", "not_observed", "observed", "pending"}) {
		t.Fatalf("EnrichmentChain outcome enum = %v", got)
	}

	// CA5.1: the offer schema, one credit per family.
	offer := yamlMap(t, schemas, "OrderableFamily")
	if got := sortedKeys(yamlMap(t, offer, "properties")); !reflect.DeepEqual(got, []string{"chain_ids", "cost", "family"}) {
		t.Fatalf("OrderableFamily properties = %v", got)
	}
	if got := stringList(t, offer["required"]); !reflect.DeepEqual(got, []string{"chain_ids", "cost", "family"}) {
		t.Fatalf("OrderableFamily required = %v", got)
	}
	if got := stringList(t, yamlMap(t, schemas, "EnrichmentFamily")["enum"]); !reflect.DeepEqual(got, []string{"deployer"}) {
		t.Fatalf("EnrichmentFamily enum = %v", got)
	}
}

func TestWalletScanResultV1MatchesOpenAPI(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../openapi/discovery-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	result := yamlMap(t, yamlMap(t, yamlMap(t, doc, "components"), "schemas"), "WalletScanResult")
	props := yamlMap(t, result, "properties")

	observed := time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)
	nonce, exposed := uint64(1), true
	body := walletScanResultV1(&domain.ScanResultEntity{
		Address:     "0x5555555555555555555555555555555555555555",
		AccountType: addressv1.AccountTypeEOA,
		ObservedAt:  &observed,
		Chains:      []addressv1.Chain{{ChainID: 1, Qualification: addressv1.QualificationEOA, Nonce: &nonce, KeyExposed: &exposed}},
		Status:      scan.StateSUCCESS,
		Enrichments: []domain.ScanEnrichment{{
			EnrichmentID: uuid.MustParse("cccccccc-cccc-4ccc-8ccc-cccccccccccc"), Family: "history", Status: "PENDING",
			Chains: []domain.EnrichmentChain{{ChainID: 1, Outcome: "pending"}},
		}},
	}, nil)
	for key := range body {
		if _, ok := props[key]; !ok {
			t.Errorf("served key %q is not a WalletScanResult property", key)
		}
	}
	for _, key := range stringList(t, result["required"]) {
		if _, ok := body[key]; !ok {
			t.Errorf("required property %q is not served", key)
		}
	}
}

func TestEnrichmentOrderOpenAPI(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile("../../openapi/discovery-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	post := yamlMap(t, yamlMap(t, yamlMap(t, doc, "paths"), "/wallets/scans/{scan_id}/enrichments"), "post")
	if post["operationId"] != "orderWalletScanEnrichments" {
		t.Fatalf("operationId = %v", post["operationId"])
	}
	responses := yamlMap(t, post, "responses")
	for _, code := range []string{"200", "400", "401", "403", "404", "409", "503"} {
		if _, ok := responses[code]; !ok {
			t.Fatalf("response %s is missing", code)
		}
	}
	schemas := yamlMap(t, yamlMap(t, doc, "components"), "schemas")
	families := yamlMap(t, yamlMap(t, yamlMap(t, schemas, "EnrichmentOrderRequest"), "properties"), "families")
	if families["minItems"] != 1 || families["uniqueItems"] != true {
		t.Fatalf("families = %v", families)
	}
	if got := stringList(t, yamlMap(t, schemas, "EnrichmentOrderRequest")["required"]); !reflect.DeepEqual(got, []string{"families"}) {
		t.Fatalf("request required = %v", got)
	}
	if got := stringList(t, yamlMap(t, schemas, "EnrichmentOrderResponse")["required"]); !reflect.DeepEqual(got, []string{"enrichments"}) {
		t.Fatalf("response required = %v", got)
	}
}
