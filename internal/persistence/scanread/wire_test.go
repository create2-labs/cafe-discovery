package scanread

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"cafe-discovery/internal/domain"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

const (
	rowID     = "aaaaaaaa-aaaa-4aaa-8aaa-aaaaaaaaaaaa"
	rowUserID = "bbbbbbbb-bbbb-4bbb-8bbb-bbbbbbbbbbbb"
	rowAddr   = "0x1111111111111111111111111111111111111111"
	rowTarget = "0x2222222222222222222222222222222222222222"
	rowTxHash = "0x3333333333333333333333333333333333333333333333333333333333333333"
	enrID     = "cccccccc-cccc-4ccc-8ccc-cccccccccccc"
)

// decodeRow decodes a row literal as the client does.
func decodeRow(t *testing.T, raw string) WalletScanRowWire {
	t.Helper()
	var w WalletScanRowWire
	if err := json.Unmarshal([]byte(raw), &w); err != nil {
		t.Fatalf("decode row: %v", err)
	}
	return w
}

func u64(v uint64) *uint64 { return &v }
func bptr(v bool) *bool    { return &v }

// CA1.2, CA1.3, CA1.5, CA2.1, CA2.2, CA2.6
func TestWalletRowToEntity_EOA(t *testing.T) {
	t.Parallel()
	w := decodeRow(t, `{
		"id":"`+rowID+`","user_id":"`+rowUserID+`","address":"`+rowAddr+`",
		"account_type":"eoa","observed_at":"2026-10-05T08:47:00Z",
		"chains":[
			{"chain_id":1,"qualification":"eoa","nonce":3,"key_exposed":true},
			{"chain_id":31337,"qualification":"eoa","key_exposed":true}
		],
		"unobserved_chain_ids":[31338],
		"anomalies":[],
		"related_addresses":[
			{"chain_id":31337,"role":"delegation_target","address":"`+rowTarget+`","enrichment_id":"ignored-key"}
		],
		"algorithm":"ECDSA-secp256k1","nist_level":1,"key_exposed":true,
		"public_key":"0x04abcd","transaction_hash":"0xhash","exposed_network":"ethereum",
		"public_key_recovery":"recovered","risk_score":7.5,"status":"SUCCESS",
		"created_at":"2026-10-05T08:40:00Z","updated_at":"2026-10-05T08:48:00Z"
	}`)
	ent, err := WalletRowToEntity(w)
	if err != nil {
		t.Fatalf("WalletRowToEntity: %v", err)
	}
	if ent.ID.String() != rowID || ent.UserID.String() != rowUserID || ent.Address != rowAddr {
		t.Fatalf("identifiers = %s %s %s", ent.ID, ent.UserID, ent.Address)
	}
	if ent.AccountType != addressv1.AccountTypeEOA {
		t.Fatalf("account_type = %q", ent.AccountType)
	}
	if ent.ObservedAt == nil || !ent.ObservedAt.Equal(time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)) {
		t.Fatalf("observed_at = %v", ent.ObservedAt)
	}
	wantChains := []addressv1.Chain{
		{ChainID: 1, Qualification: addressv1.QualificationEOA, Nonce: u64(3), KeyExposed: bptr(true)},
		{ChainID: 31337, Qualification: addressv1.QualificationEOA, KeyExposed: bptr(true)},
	}
	if !reflect.DeepEqual(ent.Chains, wantChains) {
		t.Fatalf("chains = %#v", ent.Chains)
	}
	if ent.Chains[1].Nonce != nil {
		t.Fatalf("designator chain nonce = %v, want nil", *ent.Chains[1].Nonce)
	}
	if !reflect.DeepEqual(ent.UnobservedChainIDs, []int64{31338}) {
		t.Fatalf("unobserved_chain_ids = %v", ent.UnobservedChainIDs)
	}
	if ent.Anomalies == nil || len(ent.Anomalies) != 0 {
		t.Fatalf("anomalies = %#v, want empty non-nil", ent.Anomalies)
	}
	wantRel := []domain.RelatedAddress{{ChainID: 31337, Role: addressv1.RelatedRoleDelegationTarget, Address: rowTarget}}
	if !reflect.DeepEqual(ent.RelatedAddresses, wantRel) {
		t.Fatalf("related_addresses = %#v", ent.RelatedAddresses)
	}
	if ent.Algorithm != domain.AlgorithmECDSAsecp256k1 || ent.NISTLevel != 1 || !ent.KeyExposed ||
		ent.PublicKey != "0x04abcd" || ent.TransactionHash != "0xhash" || ent.ExposedNetwork != "ethereum" ||
		ent.PublicKeyRecovery != domain.PublicKeyRecoveryRecovered || ent.RiskScore != 7.5 || ent.Status != "SUCCESS" {
		t.Fatalf("kept columns = %#v", ent)
	}
	if !ent.CreatedAt.Equal(time.Date(2026, 10, 5, 8, 40, 0, 0, time.UTC)) ||
		!ent.UpdatedAt.Equal(time.Date(2026, 10, 5, 8, 48, 0, 0, time.UTC)) {
		t.Fatalf("timestamps = %v %v", ent.CreatedAt, ent.UpdatedAt)
	}
}

// CA1.1, CA1.7
func TestWalletRowToEntity_ContractWithAnomaly(t *testing.T) {
	t.Parallel()
	w := decodeRow(t, `{
		"id":"`+rowID+`","user_id":"`+rowUserID+`","address":"`+rowAddr+`",
		"account_type":"contract","observed_at":"2026-10-05T08:47:00Z",
		"chains":[
			{"chain_id":1,"qualification":"contract","nonce":5},
			{"chain_id":31337,"qualification":"not_deployed"}
		],
		"unobserved_chain_ids":[],
		"anomalies":["contract_with_eoa_activity"],
		"related_addresses":[
			{"chain_id":31337,"role":"delegation_target","address":"`+rowTarget+`"},
			{"chain_id":1,"role":"deployer","address":"`+rowTarget+`","creation_tx_hash":"`+rowTxHash+`"}
		],
		"status":"SUCCESS","created_at":"2026-10-05T08:40:00Z","updated_at":"2026-10-05T08:48:00Z"
	}`)
	ent, err := WalletRowToEntity(w)
	if err != nil {
		t.Fatalf("WalletRowToEntity: %v", err)
	}
	if ent.AccountType != addressv1.AccountTypeContract {
		t.Fatalf("account_type = %q", ent.AccountType)
	}
	if len(ent.Chains) != 2 ||
		ent.Chains[0].Qualification != addressv1.QualificationContract ||
		ent.Chains[1].Qualification != addressv1.QualificationNotDeployed {
		t.Fatalf("chains = %#v", ent.Chains)
	}
	if !reflect.DeepEqual(ent.Anomalies, []addressv1.Anomaly{addressv1.AnomalyContractWithEOAActivity}) {
		t.Fatalf("anomalies = %v", ent.Anomalies)
	}
	wantRel := []domain.RelatedAddress{
		{ChainID: 31337, Role: addressv1.RelatedRoleDelegationTarget, Address: rowTarget},
		{ChainID: 1, Role: addressv1.RelatedRoleDeployer, Address: rowTarget, CreationTxHash: rowTxHash},
	}
	if !reflect.DeepEqual(ent.RelatedAddresses, wantRel) {
		t.Fatalf("related_addresses = %#v", ent.RelatedAddresses)
	}
}

// CA1.4: a scan that is not completed carries no account type.
func TestWalletRowToEntity_NotCompleted(t *testing.T) {
	t.Parallel()
	w := decodeRow(t, `{
		"id":"`+rowID+`","user_id":"`+rowUserID+`","address":"`+rowAddr+`",
		"account_type":"","chains":[],"unobserved_chain_ids":[],"anomalies":[],
		"status":"RUNNING","created_at":"2026-10-05T08:40:00Z","updated_at":"2026-10-05T08:40:00Z"
	}`)
	ent, err := WalletRowToEntity(w)
	if err != nil {
		t.Fatalf("WalletRowToEntity: %v", err)
	}
	if ent.AccountType != "" || ent.ObservedAt != nil {
		t.Fatalf("account_type = %q observed_at = %v", ent.AccountType, ent.ObservedAt)
	}
	if ent.Chains == nil || ent.UnobservedChainIDs == nil || ent.Anomalies == nil || ent.RelatedAddresses == nil || ent.Enrichments == nil {
		t.Fatalf("lists must be non-nil: %#v", ent)
	}
	if len(ent.Chains)+len(ent.UnobservedChainIDs)+len(ent.Anomalies)+len(ent.RelatedAddresses) != 0 {
		t.Fatalf("lists must be empty: %#v", ent)
	}
}

// A row without any list key (nil slices after decoding) still gives empty non-nil lists.
func TestWalletRowToEntity_NilListsBecomeEmpty(t *testing.T) {
	t.Parallel()
	w := decodeRow(t, `{"id":"`+rowID+`","user_id":"`+rowUserID+`","address":"`+rowAddr+`","status":"RUNNING"}`)
	ent, err := WalletRowToEntity(w)
	if err != nil {
		t.Fatalf("WalletRowToEntity: %v", err)
	}
	if ent.Chains == nil || ent.UnobservedChainIDs == nil || ent.Anomalies == nil || ent.RelatedAddresses == nil || ent.Enrichments == nil {
		t.Fatalf("lists must be non-nil: %#v", ent)
	}
}

// CA1.4: only the three account types or "" are accepted.
func TestWalletRowToEntity_RejectsDefects(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		row  string
		want string
	}{
		{"account_type", `{"id":"` + rowID + `","user_id":"` + rowUserID + `","account_type":"smart_account"}`, "wallet scan row: account_type"},
		{"observed_at", `{"id":"` + rowID + `","user_id":"` + rowUserID + `","account_type":"eoa","observed_at":"not-a-time"}`, "wallet scan row: observed_at"},
		// CA4.1: an enrichment outside the stored vocabulary is a defect of the row.
		{"enrichment_id", `{"id":"` + rowID + `","user_id":"` + rowUserID + `","enrichments":[{"enrichment_id":"nope","family":"history","status":"PENDING","chains":[]}]}`, "wallet scan row: enrichments"},
		{"enrichment_family", `{"id":"` + rowID + `","user_id":"` + rowUserID + `","enrichments":[{"enrichment_id":"` + enrID + `","family":"unknown","status":"PENDING","chains":[]}]}`, "wallet scan row: enrichments"},
		{"enrichment_status", `{"id":"` + rowID + `","user_id":"` + rowUserID + `","enrichments":[{"enrichment_id":"` + enrID + `","family":"history","status":"COMPLETED","chains":[]}]}`, "wallet scan row: enrichments"},
		{"enrichment_chain_outcome", `{"id":"` + rowID + `","user_id":"` + rowUserID + `","enrichments":[{"enrichment_id":"` + enrID + `","family":"history","status":"PENDING","chains":[{"chain_id":1,"outcome":"unknown"}]}]}`, "wallet scan row: enrichments"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			ent, err := WalletRowToEntity(decodeRow(t, tc.row))
			if err == nil || err.Error() != tc.want {
				t.Fatalf("err = %v, want %q", err, tc.want)
			}
			if ent != nil {
				t.Fatalf("entity = %#v, want nil", ent)
			}
		})
	}
}

func TestWalletRowToEntity_AcceptsEveryAccountType(t *testing.T) {
	t.Parallel()
	for _, at := range []string{"eoa", "contract", "blank"} {
		w := decodeRow(t, `{"id":"`+rowID+`","user_id":"`+rowUserID+`","account_type":"`+at+`"}`)
		ent, err := WalletRowToEntity(w)
		if err != nil {
			t.Fatalf("%s: %v", at, err)
		}
		if string(ent.AccountType) != at {
			t.Fatalf("account_type = %q, want %q", ent.AccountType, at)
		}
	}
}

func TestOptionalTime(t *testing.T) {
	t.Parallel()
	got, err := optionalTime("")
	if err != nil || got != nil {
		t.Fatalf("empty: %v %v", got, err)
	}
	got, err = optionalTime("2026-10-05T08:47:00Z")
	if err != nil || got == nil || !got.Equal(time.Date(2026, 10, 5, 8, 47, 0, 0, time.UTC)) {
		t.Fatalf("valid: %v %v", got, err)
	}
	if _, err = optionalTime("not-a-time"); err == nil {
		t.Fatal("want an error for an unparsable time")
	}
}

// CA4.1, CA4.3, CA4.4: a PENDING history with pending, not_observed, and error chains maps unchanged.
func TestWalletRowToEntity_Enrichments(t *testing.T) {
	t.Parallel()
	w := decodeRow(t, `{
		"id":"`+rowID+`","user_id":"`+rowUserID+`","address":"`+rowAddr+`","account_type":"eoa","status":"SUCCESS",
		"enrichments":[{
			"enrichment_id":"`+enrID+`","family":"history","status":"PENDING","error":"",
			"chains":[
				{"chain_id":1,"outcome":"pending","code":"","transaction_hash":"","deployer":"","creation_tx_hash":""},
				{"chain_id":8453,"outcome":"not_observed","code":"","transaction_hash":"","deployer":"","creation_tx_hash":""},
				{"chain_id":10,"outcome":"error","code":"nonce_unread","transaction_hash":"","deployer":"","creation_tx_hash":""}
			]
		},{
			"enrichment_id":"dddddddd-dddd-4ddd-8ddd-dddddddddddd","family":"history","status":"DONE",
			"chains":[{"chain_id":1,"outcome":"observed","transaction_hash":"`+rowTxHash+`"}]
		}]
	}`)
	ent, err := WalletRowToEntity(w)
	if err != nil {
		t.Fatalf("WalletRowToEntity: %v", err)
	}
	want := []domain.ScanEnrichment{
		{
			EnrichmentID: uuid.MustParse(enrID), Family: "history", Status: "PENDING",
			Chains: []domain.EnrichmentChain{
				{ChainID: 1, Outcome: "pending"},
				{ChainID: 8453, Outcome: "not_observed"},
				{ChainID: 10, Outcome: "error", Code: "nonce_unread"},
			},
		},
		{
			EnrichmentID: uuid.MustParse("dddddddd-dddd-4ddd-8ddd-dddddddddddd"), Family: "history", Status: "DONE",
			Chains: []domain.EnrichmentChain{{ChainID: 1, Outcome: "observed", TransactionHash: rowTxHash}},
		},
	}
	if !reflect.DeepEqual(ent.Enrichments, want) {
		t.Fatalf("enrichments = %#v, want %#v", ent.Enrichments, want)
	}
}
