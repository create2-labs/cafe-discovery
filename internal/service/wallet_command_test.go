package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"

	"cafe-discovery/pkg/scan"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	lifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/scanlifecycle/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

const (
	walletCommandScanID = "6f1c0c1e-9b2a-4d3e-8f7a-1c2b3d4e5f60"
	walletCommandUserID = "11111111-1111-4111-8111-111111111111"
	walletCommandStream = "SCAN_LIFECYCLE"
	walletCommandWhen   = "2026-10-20T12:00:00Z"
	walletCommandAddrIn = "0x742d35Cc6634C0532925a3b844Bc454e4438f44e"
	walletCommandAddr   = "0x742d35cc6634c0532925a3b844bc454e4438f44e"
	walletCommandSeq    = uint64(12345)
	walletCommandResult = `{"address":"0x742d35Cc6634C0532925a3b844Bc454e4438f44e","account_type":"blank","observed_at":"2026-10-20T12:00:00Z","chains":[{"chain_id":1,"qualification":"blank","nonce":0}],"unobserved_chain_ids":[],"x_future":true}`
)

func TestWalletCommandStarted(t *testing.T) {
	t.Parallel()
	payload := lifecyclePayload(t, map[string]any{
		"scan_id": walletCommandScanID, "kind": scan.KindWallet, "user_id": walletCommandUserID,
		"started_at": walletCommandWhen, "address": walletCommandAddrIn,
	})
	cmd := mustWalletCommand(t, lifecyclev1.SubjectScanStarted, payload)
	again := mustWalletCommand(t, lifecyclev1.SubjectScanStarted, payload)
	if !reflect.DeepEqual(cmd, again) {
		t.Fatalf("same inputs = %#v and %#v", cmd, again)
	}
	want := walletCommand{
		ScanID: uuid.MustParse(walletCommandScanID), TransitionID: "SCAN_LIFECYCLE:12345",
		UserID: uuid.MustParse(walletCommandUserID), Address: walletCommandAddr,
		SourceStates: []string{scan.StatePENDING}, TargetState: scan.StateRUNNING, QuotaAction: walletQuotaNone,
	}
	if !reflect.DeepEqual(cmd, want) {
		t.Fatalf("command = %#v, want %#v", cmd, want)
	}
	assertAbsent(t, cmd, "result", "error")
}

func TestWalletCommandCompletedKeepsUnknownResult(t *testing.T) {
	t.Parallel()
	payload := []byte(`{"scan_id":"` + walletCommandScanID + `","kind":"wallet","user_id":"` + walletCommandUserID +
		`","completed_at":"` + walletCommandWhen + `","address":"` + walletCommandAddrIn + `","result":` + walletCommandResult + `}`)
	cmd := mustWalletCommand(t, lifecyclev1.SubjectScanCompleted, payload)
	if cmd.TargetState != scan.StateSUCCESS || cmd.QuotaAction != walletQuotaKeep {
		t.Fatalf("target %s quota %s", cmd.TargetState, cmd.QuotaAction)
	}
	if !slices.Equal(cmd.SourceStates, []string{scan.StatePENDING, scan.StateRUNNING}) {
		t.Fatalf("sources = %v", cmd.SourceStates)
	}
	if cmd.Error != "" || !bytes.Equal(cmd.Result, []byte(walletCommandResult)) {
		t.Fatalf("error %q result %s", cmd.Error, cmd.Result)
	}
	if cmd.Address != walletCommandAddr {
		t.Fatalf("address = %s", cmd.Address)
	}
	raw, err := json.Marshal(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(walletCommandResult)) {
		t.Fatalf("marshaled result changed: %s", raw)
	}
	assertAbsent(t, cmd, "error")
}

func TestWalletCommandFailed(t *testing.T) {
	t.Parallel()
	payload := lifecyclePayload(t, map[string]any{
		"scan_id": walletCommandScanID, "kind": scan.KindWallet, "user_id": walletCommandUserID,
		"error": "indexer timeout", "completed_at": walletCommandWhen, "address": walletCommandAddrIn,
	})
	cmd := mustWalletCommand(t, lifecyclev1.SubjectScanFailed, payload)
	if cmd.TargetState != scan.StateFAILED || cmd.QuotaAction != walletQuotaRelease || cmd.Error != "indexer timeout" {
		t.Fatalf("command = %#v", cmd)
	}
	if !slices.Equal(cmd.SourceStates, []string{scan.StatePENDING, scan.StateRUNNING}) || len(cmd.Result) != 0 {
		t.Fatalf("sources %v result %s", cmd.SourceStates, cmd.Result)
	}
	if cmd.TransitionID != walletCommandStream+":12345" {
		t.Fatalf("transition_id = %s", cmd.TransitionID)
	}
	assertAbsent(t, cmd, "result")
}

func TestWalletCommandInvalid(t *testing.T) {
	t.Parallel()
	started := lifecyclePayload(t, map[string]any{
		"scan_id": walletCommandScanID, "kind": scan.KindWallet, "user_id": walletCommandUserID,
		"started_at": walletCommandWhen, "address": "0x1234",
	})
	cases := []struct {
		name    string
		subject string
		payload []byte
	}{
		{name: "malformed", subject: lifecyclev1.SubjectScanStarted, payload: []byte("{")},
		{name: "undecodable", subject: lifecyclev1.SubjectScanStarted, payload: []byte(`{"kind":"wallet"}`)},
		{name: "bad address", subject: lifecyclev1.SubjectScanStarted, payload: started},
		{name: "undecodable result", subject: lifecyclev1.SubjectScanCompleted, payload: []byte(`{"scan_id":"` + walletCommandScanID + `","kind":"wallet","user_id":"` + walletCommandUserID +
			`","completed_at":"` + walletCommandWhen + `","address":"` + walletCommandAddrIn + `","result":{"type":"unknown"}}`)}, // CA4.1
		{name: "unknown subject", subject: lifecyclev1.SubjectScanReady, payload: []byte(`{"kind":"tls"}`)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cmd, err := WalletTransitionCommand(tc.subject, tc.payload, walletCommandStream, walletCommandSeq)
			if !reflect.DeepEqual(cmd, walletCommand{}) {
				t.Fatalf("command = %#v", cmd)
			}
			if !errors.Is(err, ErrInvalidWalletEvent) || errors.Is(err, ErrNotWalletEvent) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func TestWalletCommandNotWallet(t *testing.T) {
	t.Parallel()
	payload := lifecyclePayload(t, map[string]any{
		"scan_id": walletCommandScanID, "kind": scan.KindTLS, "user_id": walletCommandUserID,
		"started_at": walletCommandWhen, "endpoint": "example.com",
	})
	cmd, err := WalletTransitionCommand(lifecyclev1.SubjectScanStarted, payload, walletCommandStream, walletCommandSeq)
	if !reflect.DeepEqual(cmd, walletCommand{}) {
		t.Fatalf("command = %#v", cmd)
	}
	if !errors.Is(err, ErrNotWalletEvent) || errors.Is(err, ErrInvalidWalletEvent) {
		t.Fatalf("error = %v", err)
	}
}

func mustWalletCommand(t *testing.T, subject string, payload []byte) walletCommand {
	t.Helper()
	cmd, err := WalletTransitionCommand(subject, payload, walletCommandStream, walletCommandSeq)
	if err != nil {
		t.Fatalf("command: %v", err)
	}
	return cmd
}

func lifecyclePayload(t *testing.T, fields map[string]any) []byte {
	t.Helper()
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func assertAbsent(t *testing.T, cmd walletCommand, keys ...string) {
	t.Helper()
	raw, err := json.Marshal(cmd)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, key := range keys {
		if _, ok := doc[key]; ok {
			t.Fatalf("body has %s: %s", key, raw)
		}
	}
}

const (
	historyTestTransition = "SCAN_LIFECYCLE:12345"
	historyTestTarget     = "0x2222222222222222222222222222222222222222"
)

type historyChain struct {
	id      int64
	outcome string
	code    string
}

func nonce(n uint64) *uint64 { return &n }

func historyResult(accountType addressv1.AccountType, chains ...addressv1.Chain) addressv1.Result {
	r := addressv1.Result{Address: walletCommandAddrIn, AccountType: accountType, Chains: chains}
	for _, c := range chains {
		if c.Nonce == nil && c.Qualification == addressv1.QualificationEOA {
			r.RelatedAddresses = append(r.RelatedAddresses, addressv1.Related{
				Role: addressv1.RelatedRoleDelegationTarget, ChainID: c.ChainID, Address: historyTestTarget,
			})
		}
	}
	return r
}

func eoaChain(id int64, n *uint64) addressv1.Chain {
	return addressv1.Chain{ChainID: id, Qualification: addressv1.QualificationEOA, Nonce: n}
}

func TestHistoryTriggerPlan(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name     string
		result   addressv1.Result
		target   string
		chains   []historyChain
		recovery string
		cause    string
		requests []int64
	}{
		{
			name:   "pending not observed and unread nonce", // CA4.1 CA4.7 CA4.8
			result: historyResult(addressv1.AccountTypeEOA, eoaChain(1, nonce(3)), eoaChain(10, nonce(0)), eoaChain(8453, nil)),
			target: enrichmentStatePending,
			chains: []historyChain{
				{1, enrichmentOutcomePending, ""},
				{10, string(enrichmentlifecyclev1.OutcomeNotObserved), ""},
				{8453, string(enrichmentlifecyclev1.OutcomeError), enrichmentCodeNonceUnread},
			},
			requests: []int64{1},
		},
		{
			name:   "two zero nonces", // CA4.7 CA4.9
			result: historyResult(addressv1.AccountTypeEOA, eoaChain(1, nonce(0)), eoaChain(10, nonce(0))),
			target: enrichmentStateDone,
			chains: []historyChain{
				{1, string(enrichmentlifecyclev1.OutcomeNotObserved), ""},
				{10, string(enrichmentlifecyclev1.OutcomeNotObserved), ""},
			},
			recovery: string(enrichmentlifecyclev1.PublicKeyRecoveryUnresolved),
		},
		{
			name:   "unread nonce alone", // CA4.8
			result: historyResult(addressv1.AccountTypeEOA, eoaChain(8453, nil)),
			target: enrichmentStateError,
			chains: []historyChain{{8453, string(enrichmentlifecyclev1.OutcomeError), enrichmentCodeNonceUnread}},
			cause:  "every chain has an unread nonce",
		},
		{
			name:   "unread nonce and zero nonce", // CA4.9
			result: historyResult(addressv1.AccountTypeEOA, eoaChain(8453, nil), eoaChain(1, nonce(0))),
			target: enrichmentStateDone,
			chains: []historyChain{
				{8453, string(enrichmentlifecyclev1.OutcomeError), enrichmentCodeNonceUnread},
				{1, string(enrichmentlifecyclev1.OutcomeNotObserved), ""},
			},
			recovery: string(enrichmentlifecyclev1.PublicKeyRecoveryUnresolved),
		},
		{
			name:     "two requested chains in order", // CA1.6
			result:   historyResult(addressv1.AccountTypeEOA, eoaChain(10, nonce(7)), eoaChain(1, nonce(2))),
			target:   enrichmentStatePending,
			chains:   []historyChain{{10, enrichmentOutcomePending, ""}, {1, enrichmentOutcomePending, ""}},
			requests: []int64{10, 1},
		},
		{name: "contract", result: historyResult(addressv1.AccountTypeContract, addressv1.Chain{ChainID: 1, Qualification: addressv1.QualificationContract})},         // CA4.6
		{name: "blank", result: historyResult(addressv1.AccountTypeBlank, addressv1.Chain{ChainID: 1, Qualification: addressv1.QualificationBlank, Nonce: nonce(0)})}, // CA4.6
	}
	id := walletEventIdentity{
		scanID: uuid.MustParse(walletCommandScanID), userID: uuid.MustParse(walletCommandUserID), address: walletCommandAddr,
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			trigger := historyTriggerFor(id, tc.result, historyTestTransition)
			if tc.target == "" {
				if trigger != nil {
					t.Fatalf("trigger = %#v, want nil", trigger)
				}
				return
			}
			if trigger == nil {
				t.Fatal("trigger is nil")
			}
			cmd := trigger.command
			if cmd.TargetState != tc.target || !slices.Equal(cmd.SourceStates, []string{enrichmentStatePending}) {
				t.Fatalf("target %s sources %v", cmd.TargetState, cmd.SourceStates)
			}
			if cmd.TransitionID != historyTestTransition+":history" || cmd.QuotaAction != walletQuotaNone { // CA4.5
				t.Fatalf("transition %s quota %s", cmd.TransitionID, cmd.QuotaAction)
			}
			if cmd.Family != enrichmentrequestv1.FamilyHistory || cmd.ScanID != id.scanID || cmd.UserID != id.userID ||
				cmd.EnrichmentID != EnrichmentID(id.scanID, enrichmentrequestv1.FamilyHistory) {
				t.Fatalf("identity = %#v", cmd)
			}
			if cmd.Result == nil || cmd.Result.PublicKeyRecovery != tc.recovery || cmd.Error != tc.cause {
				t.Fatalf("result %#v error %q", cmd.Result, cmd.Error)
			}
			var got []historyChain
			for _, c := range cmd.Result.Chains {
				got = append(got, historyChain{c.ChainID, c.Outcome, c.Code})
			}
			if !slices.Equal(got, tc.chains) {
				t.Fatalf("chains = %v, want %v", got, tc.chains)
			}
			assertHistoryRequest(t, id, trigger.request, tc.requests)
		})
	}
}

func assertHistoryRequest(t *testing.T, id walletEventIdentity, req *enrichmentrequestv1.Request, want []int64) {
	t.Helper()
	if len(want) == 0 {
		if req != nil {
			t.Fatalf("request = %#v, want nil", req)
		}
		return
	}
	if req == nil {
		t.Fatal("request is nil")
	}
	raw, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(raw, []byte(historyTestTarget)) { // CA1.6
		t.Fatalf("request names a related address: %s", raw)
	}
	dec, err := enrichmentrequestv1.DecodeRequest(raw)
	if err != nil {
		t.Fatalf("decode request: %v", err)
	}
	if dec.Address != id.address || dec.ScanID != id.scanID.String() || dec.UserID != id.userID.String() ||
		dec.EnrichmentID != EnrichmentID(id.scanID, enrichmentrequestv1.FamilyHistory).String() {
		t.Fatalf("request = %#v", dec)
	}
	var ids []int64
	for _, c := range dec.Chains {
		ids = append(ids, c.ChainID)
	}
	if !slices.Equal(ids, want) {
		t.Fatalf("requested chains = %v, want %v", ids, want)
	}
}

func TestWalletCommandCompletedHistory(t *testing.T) {
	t.Parallel()
	eoa := `{"address":"` + walletCommandAddrIn + `","account_type":"eoa","observed_at":"2026-10-23T10:00:00Z","chains":[{"chain_id":1,"qualification":"eoa","nonce":3,"key_exposed":true}],"unobserved_chain_ids":[],"eoa":{"key_exposed":true,"algorithm":"ECDSA-secp256k1","nist_level":1,"risk_score":0.9}}`
	for result, wantTrigger := range map[string]bool{eoa: true, walletCommandResult: false} {
		payload := []byte(`{"scan_id":"` + walletCommandScanID + `","kind":"wallet","user_id":"` + walletCommandUserID +
			`","completed_at":"` + walletCommandWhen + `","address":"` + walletCommandAddrIn + `","result":` + result + `}`)
		cmd := mustWalletCommand(t, lifecyclev1.SubjectScanCompleted, payload)
		if (cmd.history != nil) != wantTrigger { // CA4.1 CA4.6
			t.Fatalf("history = %#v, want trigger %v", cmd.history, wantTrigger)
		}
		if wantTrigger && cmd.history.command.TransitionID != walletCommandStream+":12345:history" {
			t.Fatalf("transition = %s", cmd.history.command.TransitionID)
		}
	}
	for _, subject := range []string{lifecyclev1.SubjectScanStarted, lifecyclev1.SubjectScanFailed} {
		payload := lifecyclePayload(t, map[string]any{
			"scan_id": walletCommandScanID, "kind": scan.KindWallet, "user_id": walletCommandUserID,
			"started_at": walletCommandWhen, "completed_at": walletCommandWhen, "error": "x", "address": walletCommandAddrIn,
		})
		if cmd := mustWalletCommand(t, subject, payload); cmd.history != nil { // CA4.6
			t.Fatalf("%s history = %#v", subject, cmd.history)
		}
	}
}
