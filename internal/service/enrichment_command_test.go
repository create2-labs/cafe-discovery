package service

import (
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

const (
	enrichmentTestScanID = "0b0e5c7a-1111-4a2b-8c3d-000000000001"
	enrichmentTestUserID = "11111111-1111-4111-8111-111111111111"
	enrichmentTestStream = "ENRICHMENT_LIFECYCLE"
	enrichmentTestWhen   = "2026-10-20T12:00:00Z"
	enrichmentTestSeq    = uint64(777)
	// Literal of EnrichmentID(enrichmentTestScanID, history).
	enrichmentTestID  = "48640859-793d-5170-898b-a304b8bd67fb"
	enrichmentTestTxA = "0xaaaa000000000000000000000000000000000000000000000000000000000001"
	// Literal of EnrichmentID(enrichmentTestScanID, deployer).
	enrichmentTestDeployerID = "1c018ee7-36f0-5ae1-bc1e-3829f85ebfaa"
	enrichmentTestCreateTx   = "0xbbbb000000000000000000000000000000000000000000000000000000000002"
	enrichmentTestDeployer   = "0x00000000000000000000000000000000000000a1"
)

// Exact keys of a DONE body (design 6.15, rule 2); no other key is ever encoded.
var (
	enrichmentDoneBodyKeys = []string{"transition_id", "user_id", "family", "source_states", "target_state", "quota_action", "result"}
	enrichmentResultKeys   = []string{"chains", "public_key", "transaction_hash", "exposed_network", "public_key_recovery"}
)

func TestEnrichmentID(t *testing.T) {
	t.Parallel()
	scan := uuid.MustParse(enrichmentTestScanID)
	for family, want := range map[enrichmentrequestv1.Family]string{
		enrichmentrequestv1.FamilyHistory:  "48640859-793d-5170-898b-a304b8bd67fb",
		enrichmentrequestv1.FamilyDeployer: "1c018ee7-36f0-5ae1-bc1e-3829f85ebfaa",
	} {
		got := EnrichmentID(scan, family)
		if got.String() != want {
			t.Errorf("EnrichmentID(%s) = %s, want %s", family, got, want)
		}
		if again := EnrichmentID(scan, family); again != got {
			t.Errorf("EnrichmentID(%s) not deterministic: %s then %s", family, got, again)
		}
	}
}

func TestEnrichmentCommandStarted(t *testing.T) {
	t.Parallel()
	payload := enrichmentPayload(t, enrichmentBase(map[string]any{"started_at": enrichmentTestWhen}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentStarted, payload)
	again := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentStarted, payload)
	if !reflect.DeepEqual(cmd, again) {
		t.Fatalf("same inputs = %#v and %#v", cmd, again)
	}
	want := enrichmentCommand{
		ScanID: uuid.MustParse(enrichmentTestScanID), EnrichmentID: uuid.MustParse(enrichmentTestID),
		TransitionID: "ENRICHMENT_LIFECYCLE:777", UserID: uuid.MustParse(enrichmentTestUserID),
		Family: enrichmentrequestv1.FamilyHistory, SourceStates: []string{enrichmentStatePending},
		TargetState: enrichmentStateRunning, QuotaAction: walletQuotaNone,
	}
	if !reflect.DeepEqual(cmd, want) {
		t.Fatalf("command = %#v, want %#v", cmd, want)
	}
	doc := enrichmentBodyDoc(t, cmd)
	if _, ok := doc["result"]; ok {
		t.Errorf("started body has result")
	}
	if _, ok := doc["error"]; ok {
		t.Errorf("started body has error")
	}
}

// CA4.2: the history facts of the source reach Persistence as the wallet scan presents them.
func TestEnrichmentCommandCompletedDone(t *testing.T) {
	t.Parallel()
	payload := enrichmentPayload(t, enrichmentBase(map[string]any{
		"completed_at": enrichmentTestWhen,
		"chains": []map[string]any{
			{"chain_id": 137, "outcome": "not_observed"},
			{"chain_id": 1, "outcome": "observed", "transaction_hash": enrichmentTestTxA},
			{"chain_id": 10, "outcome": "error", "code": enrichmentCodeNonceUnread},
		},
		"public_key_recovery": "recovered", "public_key": "0x04abcd",
		"transaction_hash": enrichmentTestTxA, "exposed_network": "ethereum",
	}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentCompleted, payload)
	if cmd.TargetState != enrichmentStateDone || cmd.Error != "" {
		t.Fatalf("target %q error %q", cmd.TargetState, cmd.Error)
	}
	if !slices.Equal(cmd.SourceStates, []string{enrichmentStatePending, enrichmentStateRunning}) {
		t.Fatalf("sources = %v", cmd.SourceStates)
	}
	wantResult := &enrichmentResult{
		Chains: []enrichmentChain{
			{ChainID: 137, Outcome: string(enrichmentlifecyclev1.OutcomeNotObserved)},
			{ChainID: 1, Outcome: string(enrichmentlifecyclev1.OutcomeObserved), TransactionHash: enrichmentTestTxA},
			{ChainID: 10, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: enrichmentCodeNonceUnread},
		},
		PublicKey: "0x04abcd", TransactionHash: enrichmentTestTxA, ExposedNetwork: "ethereum", PublicKeyRecovery: "recovered",
	}
	if !reflect.DeepEqual(cmd.Result, wantResult) {
		t.Fatalf("result = %#v, want %#v", cmd.Result, wantResult)
	}
	doc := enrichmentBodyDoc(t, cmd)
	assertKeys(t, "body", doc, enrichmentDoneBodyKeys...)
	var result map[string]json.RawMessage
	mustUnmarshal(t, doc["result"], &result)
	assertKeys(t, "result", result, enrichmentResultKeys...)
	var chains []map[string]json.RawMessage
	mustUnmarshal(t, result["chains"], &chains)
	if len(chains) != 3 {
		t.Fatalf("chains = %d", len(chains))
	}
	assertKeys(t, "chain 0", chains[0], "chain_id", "outcome")
	assertKeys(t, "chain 1", chains[1], "chain_id", "outcome", "transaction_hash")
	assertKeys(t, "chain 2", chains[2], "chain_id", "outcome", "code")
}

func TestEnrichmentCommandCompletedDoneUnresolved(t *testing.T) {
	t.Parallel()
	payload := enrichmentPayload(t, enrichmentBase(map[string]any{
		"completed_at":        enrichmentTestWhen,
		"chains":              []map[string]any{{"chain_id": 1, "outcome": "not_observed"}},
		"public_key_recovery": "unresolved",
	}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentCompleted, payload)
	if cmd.TargetState != enrichmentStateDone || cmd.Result == nil || cmd.Result.PublicKeyRecovery != "unresolved" {
		t.Fatalf("command = %#v", cmd)
	}
	var result map[string]json.RawMessage
	mustUnmarshal(t, enrichmentBodyDoc(t, cmd)["result"], &result)
	for _, key := range []string{"public_key", "transaction_hash", "exposed_network"} {
		if _, ok := result[key]; ok {
			t.Errorf("unresolved result has %s", key)
		}
	}
}

// CA4.4: a source that does not respond gives a history error.
func TestEnrichmentCommandCompletedNoChainAnswered(t *testing.T) {
	t.Parallel()
	payload := enrichmentPayload(t, enrichmentBase(map[string]any{
		"completed_at": enrichmentTestWhen,
		"chains": []map[string]any{
			{"chain_id": 10, "outcome": "error", "code": "deadline_exceeded"},
			{"chain_id": 1, "outcome": "error", "code": enrichmentCodeNonceUnread},
		},
		"public_key_recovery": "unresolved",
	}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentCompleted, payload)
	if cmd.TargetState != enrichmentStateError || cmd.Error != enrichmentCauseNoChainAnswered {
		t.Fatalf("target %q error %q", cmd.TargetState, cmd.Error)
	}
	if !slices.Equal(cmd.SourceStates, []string{enrichmentStatePending, enrichmentStateRunning}) {
		t.Fatalf("sources = %v", cmd.SourceStates)
	}
	want := &enrichmentResult{Chains: []enrichmentChain{
		{ChainID: 10, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: "deadline_exceeded"},
		{ChainID: 1, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: enrichmentCodeNonceUnread},
	}}
	if !reflect.DeepEqual(cmd.Result, want) {
		t.Fatalf("result = %#v, want chains only %#v", cmd.Result, want)
	}
	var result map[string]json.RawMessage
	mustUnmarshal(t, enrichmentBodyDoc(t, cmd)["result"], &result)
	assertKeys(t, "result", result, "chains")
}

// CA4.4: a failed enrichment is an ERROR without result.
func TestEnrichmentCommandFailed(t *testing.T) {
	t.Parallel()
	payload := enrichmentPayload(t, enrichmentBase(map[string]any{
		"error": "source unreachable", "completed_at": enrichmentTestWhen,
	}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentFailed, payload)
	if cmd.TargetState != enrichmentStateError || cmd.Error != "source unreachable" || cmd.Result != nil {
		t.Fatalf("command = %#v", cmd)
	}
	if !slices.Equal(cmd.SourceStates, []string{enrichmentStatePending, enrichmentStateRunning}) {
		t.Fatalf("sources = %v", cmd.SourceStates)
	}
	if _, ok := enrichmentBodyDoc(t, cmd)["result"]; ok {
		t.Errorf("failed body has result")
	}
}

// CA3.2, CA5.7: a deployer answer reaches Persistence with its deployer, its creation
// transaction and the related addresses; an answer on one chain keeps the credit.
func TestEnrichmentCommandDeployerDone(t *testing.T) {
	t.Parallel()
	related := []map[string]any{{"role": "deployer", "chain_id": 1, "address": enrichmentTestDeployer}}
	payload := enrichmentPayload(t, enrichmentDeployerBase(map[string]any{
		"completed_at": enrichmentTestWhen,
		"chains": []map[string]any{
			{"chain_id": 1, "outcome": "observed", "deployer": enrichmentTestDeployer, "creation_tx_hash": enrichmentTestCreateTx},
			{"chain_id": 137, "outcome": "not_observed"},
			{"chain_id": 10, "outcome": "error", "code": "no_provider"},
		},
		"related_addresses": related,
	}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentCompleted, payload)
	if cmd.TargetState != enrichmentStateDone || cmd.QuotaAction != walletQuotaKeep || cmd.Error != "" {
		t.Fatalf("target %q quota %q error %q", cmd.TargetState, cmd.QuotaAction, cmd.Error)
	}
	if cmd.Family != enrichmentrequestv1.FamilyDeployer || cmd.EnrichmentID != uuid.MustParse(enrichmentTestDeployerID) {
		t.Fatalf("family %q enrichment %s", cmd.Family, cmd.EnrichmentID)
	}
	want := &enrichmentResult{
		Chains: []enrichmentChain{
			{ChainID: 1, Outcome: string(enrichmentlifecyclev1.OutcomeObserved), Deployer: enrichmentTestDeployer, CreationTxHash: enrichmentTestCreateTx},
			{ChainID: 137, Outcome: string(enrichmentlifecyclev1.OutcomeNotObserved)},
			{ChainID: 10, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: "no_provider"},
		},
		RelatedAddresses: []addressv1.Related{{Role: addressv1.RelatedRoleDeployer, ChainID: 1, Address: enrichmentTestDeployer}},
	}
	if !reflect.DeepEqual(cmd.Result, want) {
		t.Fatalf("result = %#v, want %#v", cmd.Result, want)
	}
	doc := enrichmentBodyDoc(t, cmd)
	assertKeys(t, "body", doc, enrichmentDoneBodyKeys...)
	var result map[string]json.RawMessage
	mustUnmarshal(t, doc["result"], &result)
	assertKeys(t, "result", result, "chains", "related_addresses")
	var chains []map[string]json.RawMessage
	mustUnmarshal(t, result["chains"], &chains)
	if len(chains) != 3 {
		t.Fatalf("chains = %d", len(chains))
	}
	assertKeys(t, "chain 0", chains[0], "chain_id", "outcome", "deployer", "creation_tx_hash")
	assertKeys(t, "chain 1", chains[1], "chain_id", "outcome")
	assertKeys(t, "chain 2", chains[2], "chain_id", "outcome", "code")
}

// CA3.4, CA5.8: a deployer source that answers on no chain gives an error and releases the credit.
func TestEnrichmentCommandDeployerNoChainAnswered(t *testing.T) {
	t.Parallel()
	payload := enrichmentPayload(t, enrichmentDeployerBase(map[string]any{
		"completed_at": enrichmentTestWhen,
		"chains": []map[string]any{
			{"chain_id": 1, "outcome": "error", "code": "deadline_exceeded"},
			{"chain_id": 10, "outcome": "error", "code": "no_provider"},
		},
	}))
	cmd := mustEnrichmentCommand(t, enrichmentlifecyclev1.SubjectEnrichmentCompleted, payload)
	if cmd.TargetState != enrichmentStateError || cmd.QuotaAction != walletQuotaRelease || cmd.Error != enrichmentCauseNoChainAnswered {
		t.Fatalf("target %q quota %q error %q", cmd.TargetState, cmd.QuotaAction, cmd.Error)
	}
	want := &enrichmentResult{Chains: []enrichmentChain{
		{ChainID: 1, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: "deadline_exceeded"},
		{ChainID: 10, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: "no_provider"},
	}}
	if !reflect.DeepEqual(cmd.Result, want) {
		t.Fatalf("result = %#v, want chains only %#v", cmd.Result, want)
	}
	var result map[string]json.RawMessage
	mustUnmarshal(t, enrichmentBodyDoc(t, cmd)["result"], &result)
	assertKeys(t, "result", result, "chains")
}

// CA3.6, CA4.5: only the enrichment's own command moves a credit; a history never does.
func TestEnrichmentCommandQuota(t *testing.T) {
	t.Parallel()
	started := map[string]any{"started_at": enrichmentTestWhen}
	answered := map[string]any{"completed_at": enrichmentTestWhen, "chains": []map[string]any{{"chain_id": 1, "outcome": "not_observed"}}}
	unanswered := map[string]any{"completed_at": enrichmentTestWhen, "chains": []map[string]any{{"chain_id": 1, "outcome": "error", "code": "no_provider"}}}
	failed := map[string]any{"error": "source unreachable", "completed_at": enrichmentTestWhen}
	const sStarted, sCompleted, sFailed = enrichmentlifecyclev1.SubjectEnrichmentStarted, enrichmentlifecyclev1.SubjectEnrichmentCompleted, enrichmentlifecyclev1.SubjectEnrichmentFailed
	history := func(f map[string]any) []byte {
		return enrichmentPayload(t, enrichmentBase(mergeFields(map[string]any{"public_key_recovery": "unresolved"}, f)))
	}
	deployer := func(f map[string]any) []byte { return enrichmentPayload(t, enrichmentDeployerBase(f)) }
	for _, c := range []struct {
		name    string
		subject string
		payload []byte
		family  enrichmentrequestv1.Family
		quota   string
	}{
		{"history started", sStarted, history(started), enrichmentrequestv1.FamilyHistory, walletQuotaNone},
		{"history completed done", sCompleted, history(answered), enrichmentrequestv1.FamilyHistory, walletQuotaNone},
		{"history completed error", sCompleted, history(unanswered), enrichmentrequestv1.FamilyHistory, walletQuotaNone},
		{"history failed", sFailed, history(failed), enrichmentrequestv1.FamilyHistory, walletQuotaNone},
		{"deployer started", sStarted, deployer(started), enrichmentrequestv1.FamilyDeployer, walletQuotaNone},
		{"deployer completed done", sCompleted, deployer(answered), enrichmentrequestv1.FamilyDeployer, walletQuotaKeep},
		{"deployer completed error", sCompleted, deployer(unanswered), enrichmentrequestv1.FamilyDeployer, walletQuotaRelease},
		{"deployer failed", sFailed, deployer(failed), enrichmentrequestv1.FamilyDeployer, walletQuotaRelease},
	} {
		cmd := mustEnrichmentCommand(t, c.subject, c.payload)
		if cmd.QuotaAction != c.quota || cmd.Family != c.family {
			t.Errorf("%s: quota_action = %q family = %q, want %q %q", c.name, cmd.QuotaAction, cmd.Family, c.quota, c.family)
		}
	}
	for _, c := range []struct {
		family enrichmentrequestv1.Family
		target string
		want   string
	}{
		{enrichmentrequestv1.FamilyHistory, enrichmentStateRunning, walletQuotaNone},
		{enrichmentrequestv1.FamilyHistory, enrichmentStatePending, walletQuotaNone},
		{enrichmentrequestv1.FamilyHistory, enrichmentStateDone, walletQuotaNone},
		{enrichmentrequestv1.FamilyHistory, enrichmentStateError, walletQuotaNone},
		{enrichmentrequestv1.FamilyDeployer, enrichmentStateRunning, walletQuotaNone},
		{enrichmentrequestv1.FamilyDeployer, enrichmentStatePending, walletQuotaNone},
		{enrichmentrequestv1.FamilyDeployer, enrichmentStateDone, walletQuotaKeep},
		{enrichmentrequestv1.FamilyDeployer, enrichmentStateError, walletQuotaRelease},
	} {
		if got := enrichmentQuota(c.family, c.target); got != c.want {
			t.Errorf("enrichmentQuota(%s, %s) = %q, want %q", c.family, c.target, got, c.want)
		}
	}
}

// Rule 4: a redelivery carries the same transition_id; a new sequence a new one.
func TestEnrichmentCommandTransitionID(t *testing.T) {
	t.Parallel()
	for subject, payload := range enrichmentSamplePayloads(t) {
		first, err := EnrichmentTransitionCommand(subject, payload, enrichmentTestStream, enrichmentTestSeq)
		if err != nil {
			t.Fatalf("%s: %v", subject, err)
		}
		second, err := EnrichmentTransitionCommand(subject, payload, enrichmentTestStream, enrichmentTestSeq)
		if err != nil || first.TransitionID != second.TransitionID || first.TransitionID != "ENRICHMENT_LIFECYCLE:777" {
			t.Errorf("%s: redelivery ids %q, %q (%v)", subject, first.TransitionID, second.TransitionID, err)
		}
		next, err := EnrichmentTransitionCommand(subject, payload, enrichmentTestStream, enrichmentTestSeq+1)
		if err != nil || next.TransitionID == first.TransitionID {
			t.Errorf("%s: next sequence id %q (%v)", subject, next.TransitionID, err)
		}
	}
}

func TestEnrichmentCommandInvalid(t *testing.T) {
	t.Parallel()
	const marker = "payload-marker-value"
	started := func(over map[string]any) []byte {
		return enrichmentPayload(t, enrichmentBase(mergeFields(map[string]any{"started_at": enrichmentTestWhen}, over)))
	}
	for _, c := range []struct {
		name    string
		subject string
		payload []byte
	}{
		{"unreadable JSON", enrichmentlifecyclev1.SubjectEnrichmentStarted, []byte(`{"family":"` + marker)},
		{"empty payload", enrichmentlifecyclev1.SubjectEnrichmentStarted, nil},
		{"history message with the deployer enrichment_id", enrichmentlifecyclev1.SubjectEnrichmentStarted,
			started(map[string]any{"enrichment_id": enrichmentTestDeployerID})},
		{"deployer message with the history enrichment_id", enrichmentlifecyclev1.SubjectEnrichmentStarted,
			started(map[string]any{"family": "deployer"})},
		{"enrichment_id not derived", enrichmentlifecyclev1.SubjectEnrichmentStarted,
			started(map[string]any{"enrichment_id": "22222222-2222-4222-8222-222222222222"})},
		{"scan_id unparseable", enrichmentlifecyclev1.SubjectEnrichmentStarted, started(map[string]any{"scan_id": marker})},
		{"user_id unparseable", enrichmentlifecyclev1.SubjectEnrichmentStarted, started(map[string]any{"user_id": marker})},
		{"unknown subject", "enrichment.other", started(nil)},
		{"scan subject", "scan.started", started(nil)},
		{"completed without chains", enrichmentlifecyclev1.SubjectEnrichmentCompleted,
			enrichmentPayload(t, enrichmentBase(map[string]any{"completed_at": enrichmentTestWhen, "public_key_recovery": "unresolved"}))},
		{"failed without error", enrichmentlifecyclev1.SubjectEnrichmentFailed,
			enrichmentPayload(t, enrichmentBase(map[string]any{"completed_at": enrichmentTestWhen}))},
	} {
		cmd, err := EnrichmentTransitionCommand(c.subject, c.payload, enrichmentTestStream, enrichmentTestSeq)
		if !errors.Is(err, ErrInvalidEnrichmentEvent) {
			t.Errorf("%s: err = %v, want ErrInvalidEnrichmentEvent", c.name, err)
			continue
		}
		if !reflect.DeepEqual(cmd, enrichmentCommand{}) {
			t.Errorf("%s: command not zero on error: %#v", c.name, cmd)
		}
		for _, leak := range []string{marker, enrichmentTestUserID} {
			if strings.Contains(err.Error(), leak) {
				t.Errorf("%s: error text carries a payload value: %v", c.name, err)
			}
		}
	}
}

func enrichmentBase(over map[string]any) map[string]any {
	return mergeFields(map[string]any{
		"enrichment_id": enrichmentTestID, "scan_id": enrichmentTestScanID,
		"user_id": enrichmentTestUserID, "family": "history",
	}, over)
}

func enrichmentDeployerBase(over map[string]any) map[string]any {
	return mergeFields(map[string]any{
		"enrichment_id": enrichmentTestDeployerID, "scan_id": enrichmentTestScanID,
		"user_id": enrichmentTestUserID, "family": "deployer",
	}, over)
}

func mergeFields(base, over map[string]any) map[string]any {
	for k, v := range over {
		base[k] = v
	}
	return base
}

func enrichmentPayload(t *testing.T, fields map[string]any) []byte {
	t.Helper()
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func enrichmentSamplePayloads(t *testing.T) map[string][]byte {
	t.Helper()
	return map[string][]byte{
		enrichmentlifecyclev1.SubjectEnrichmentStarted: enrichmentPayload(t, enrichmentBase(map[string]any{"started_at": enrichmentTestWhen})),
		enrichmentlifecyclev1.SubjectEnrichmentCompleted: enrichmentPayload(t, enrichmentBase(map[string]any{
			"completed_at": enrichmentTestWhen, "public_key_recovery": "unresolved",
			"chains": []map[string]any{{"chain_id": 1, "outcome": "not_observed"}},
		})),
		enrichmentlifecyclev1.SubjectEnrichmentFailed: enrichmentPayload(t, enrichmentBase(map[string]any{
			"error": "source unreachable", "completed_at": enrichmentTestWhen,
		})),
	}
}

func mustEnrichmentCommand(t *testing.T, subject string, payload []byte) enrichmentCommand {
	t.Helper()
	cmd, err := EnrichmentTransitionCommand(subject, payload, enrichmentTestStream, enrichmentTestSeq)
	if err != nil {
		t.Fatalf("%s: %v", subject, err)
	}
	return cmd
}

func enrichmentBodyDoc(t *testing.T, cmd enrichmentCommand) map[string]json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(cmd)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]json.RawMessage
	mustUnmarshal(t, raw, &doc)
	return doc
}

func mustUnmarshal(t *testing.T, raw []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(raw, v); err != nil {
		t.Fatalf("unmarshal %s: %v", raw, err)
	}
}

// assertKeys fails unless doc has exactly the keys in want.
func assertKeys(t *testing.T, what string, doc map[string]json.RawMessage, want ...string) {
	t.Helper()
	got := make([]string, 0, len(doc))
	for k := range doc {
		got = append(got, k)
	}
	slices.Sort(got)
	w := slices.Clone(want)
	slices.Sort(w)
	if !slices.Equal(got, w) {
		t.Fatalf("%s keys = %v, want %v", what, got, w)
	}
}
