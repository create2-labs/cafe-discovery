package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"cafe-discovery/internal/persistence/scanhttp"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog"
)

type enrichmentLifeCase struct {
	name    string
	subject string
	payload []byte
	metaErr error
	replies []lifeReply
	calls   int
	waits   int
	ack     int
	term    int
	nak     bool
	records []string
	log     string
}

// CA4.2, CA4.3: a completed history reaches Persistence and is acknowledged once stored.
// CA4.4: a worker failure becomes a stored history error.
func TestSettleEnrichmentLifecycle(t *testing.T) {
	started := enrichmentSamplePayloads(t)[enrichmentlifecyclev1.SubjectEnrichmentStarted]
	completed := enrichmentPayload(t, enrichmentBase(map[string]any{
		"completed_at": enrichmentTestWhen, "public_key_recovery": "unresolved",
		"chains": []map[string]any{{"chain_id": 1, "outcome": "observed", "transaction_hash": enrichmentTestTxA}},
	}))
	failed := enrichmentSamplePayloads(t)[enrichmentlifecyclev1.SubjectEnrichmentFailed]
	deployerCompleted := enrichmentPayload(t, enrichmentDeployerBase(map[string]any{
		"completed_at": enrichmentTestWhen,
		"chains": []map[string]any{
			{"chain_id": 1, "outcome": "observed", "deployer": enrichmentTestDeployer, "creation_tx_hash": enrichmentTestCreateTx},
		},
		"related_addresses": []map[string]any{{"role": "deployer", "chain_id": 1, "address": enrichmentTestDeployer}},
	}))
	const sStarted, sCompleted, sFailed = enrichmentlifecyclev1.SubjectEnrichmentStarted, enrichmentlifecyclev1.SubjectEnrichmentCompleted, enrichmentlifecyclev1.SubjectEnrichmentFailed
	boom := errors.New("unavailable")
	retry := lifeReply{outcome: "retryable_error"}
	cases := []enrichmentLifeCase{
		{name: "started applied", subject: sStarted, payload: started, replies: []lifeReply{{outcome: "applied"}}, calls: 1, ack: 1, records: []string{"applied"}},
		{name: "completed applied", subject: sCompleted, payload: completed, replies: []lifeReply{{outcome: "applied"}}, calls: 1, ack: 1, records: []string{"applied"}},
		{name: "completed already applied", subject: sCompleted, payload: completed, replies: []lifeReply{{outcome: "already_applied"}}, calls: 1, ack: 1, records: []string{"already_applied"}},
		{name: "deployer completed applied", subject: sCompleted, payload: deployerCompleted, replies: []lifeReply{{outcome: "applied"}}, calls: 1, ack: 1, records: []string{"applied"}},
		{name: "failed applied", subject: sFailed, payload: failed, replies: []lifeReply{{outcome: "applied"}}, calls: 1, ack: 1, records: []string{"applied"}},
		{name: "already running", subject: sStarted, payload: started, replies: []lifeReply{{outcome: "already_running"}}, calls: 1, ack: 1, records: []string{"already_running"}},
		{name: "already terminal", subject: sFailed, payload: failed, replies: []lifeReply{{outcome: "already_terminal"}}, calls: 1, ack: 1, records: []string{"already_terminal"}},
		{name: "rejected", subject: sCompleted, payload: completed, replies: []lifeReply{{outcome: "rejected"}}, calls: 1, term: 1, records: []string{"rejected"}, log: `"level":"warn"`},
		{name: "two retryable", subject: sCompleted, payload: completed, replies: []lifeReply{retry, retry}, calls: 2, waits: 1, nak: true, records: []string{"retryable_error", "retryable_error"}, log: "enrichment lifecycle alert"},
		{name: "two transport errors", subject: sStarted, payload: started, replies: []lifeReply{{err: boom}, {err: boom}}, calls: 2, waits: 1, nak: true, records: []string{"transport", "transport"}, log: "enrichment lifecycle alert"},
		{name: "unknown outcome twice", subject: sStarted, payload: started, replies: []lifeReply{{outcome: "weird"}, {outcome: "weird"}}, calls: 2, waits: 1, nak: true, log: "enrichment lifecycle alert"},
		{name: "retryable then applied", subject: sFailed, payload: failed, replies: []lifeReply{retry, {outcome: "applied"}}, calls: 2, waits: 1, ack: 1, records: []string{"retryable_error", "applied"}},
		{name: "metadata", subject: sStarted, payload: started, metaErr: errors.New("no metadata"), nak: true, records: []string{"metadata"}, log: `"level":"error"`},
		{name: "invalid", subject: sStarted, payload: []byte("{"), term: 1, records: []string{"invalid"}, log: `"level":"warn"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodies [][]byte
			var records []string
			var waits int
			var buf bytes.Buffer
			msg := &lifeMsg{subject: tc.subject, data: tc.payload, metaErr: tc.metaErr,
				meta: &jetstream.MsgMetadata{Stream: enrichmentTestStream, Sequence: jetstream.SequencePair{Consumer: 7, Stream: enrichmentTestSeq}}}
			enrichmentDeliverySettler{
				apply: func(_ context.Context, _, _, _ uuid.UUID, body []byte) (string, string, error) {
					bodies = append(bodies, append([]byte(nil), body...))
					if len(bodies) > len(tc.replies) {
						return "", "", errors.New("unexpected apply")
					}
					r := tc.replies[len(bodies)-1]
					return r.outcome, r.status, r.err
				},
				wait: func(_ context.Context, d time.Duration) error {
					waits++
					if d != walletLifecycleGap {
						t.Errorf("gap = %s", d)
					}
					return nil
				},
				record: func(source, outcome string) {
					if source != "lifecycle" {
						t.Errorf("source = %q", source)
					}
					records = append(records, outcome)
				},
				log: zerolog.New(&buf),
			}.settle(t.Context(), msg)
			if len(bodies) != tc.calls || waits != tc.waits || msg.ack != tc.ack || msg.term != tc.term {
				t.Fatalf("calls=%d waits=%d ack=%d term=%d", len(bodies), waits, msg.ack, msg.term)
			}
			if tc.nak != (msg.nakN == 1 && msg.nak == walletLifecycleNakDelay) || (!tc.nak && msg.nakN != 0) {
				t.Fatalf("nak n=%d delay=%s", msg.nakN, msg.nak)
			}
			if tc.records != nil && !slices.Equal(records, tc.records) {
				t.Fatalf("records = %v, want %v", records, tc.records)
			}
			if !strings.Contains(buf.String(), tc.log) {
				t.Fatalf("log %q lacks %q", buf.String(), tc.log)
			}
			if tc.calls > 0 {
				cmd := mustEnrichmentCommand(t, tc.subject, tc.payload)
				want, _ := json.Marshal(cmd)
				for i, raw := range bodies {
					if !bytes.Equal(raw, want) {
						t.Fatalf("body %d = %s, want %s", i, raw, want)
					}
				}
			}
		})
	}
}

func TestSettleEnrichmentLifecycleHTTP503Twice(t *testing.T) {
	var bodies [][]byte
	path := scanhttp.V1Base + strings.NewReplacer(
		"{scan_id}", enrichmentTestScanID, "{enrichment_id}", enrichmentTestID,
	).Replace(scanhttp.WalletScanEnrichmentTransition)
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+path, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		bodies = append(bodies, raw)
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	client := scanhttp.NewClient(scanhttp.Config{BaseURL: srv.URL, Token: "tok", HTTPClient: srv.Client()})
	msg := &lifeMsg{
		subject: enrichmentlifecyclev1.SubjectEnrichmentStarted,
		data:    enrichmentSamplePayloads(t)[enrichmentlifecyclev1.SubjectEnrichmentStarted],
		meta:    &jetstream.MsgMetadata{Stream: enrichmentTestStream, Sequence: jetstream.SequencePair{Consumer: 7, Stream: enrichmentTestSeq}},
	}
	SettleEnrichmentLifecycle(t.Context(), client, msg)
	if len(bodies) != 2 || !bytes.Equal(bodies[0], bodies[1]) {
		t.Fatalf("physical requests = %d", len(bodies))
	}
	if msg.ack != 0 || msg.term != 0 || msg.nakN != 1 || msg.nak != walletLifecycleNakDelay {
		t.Fatalf("ack=%d term=%d nak=%d %s", msg.ack, msg.term, msg.nakN, msg.nak)
	}
}
