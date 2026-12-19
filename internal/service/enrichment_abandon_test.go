package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"cafe-discovery/internal/persistence/scanhttp"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	"github.com/google/uuid"
	"github.com/rs/zerolog"
)

func abandonItem(family enrichmentrequestv1.Family) scanhttp.OpenEnrichment {
	return scanhttp.OpenEnrichment{
		EnrichmentID: uuid.New(), ScanID: uuid.New(), UserID: uuid.New(),
		Family: family, Status: "PENDING",
	}
}

// CA4.4: an open history past its delay moves to ERROR with the cause timeout.
func TestAbandonEnrichmentCommand(t *testing.T) {
	item := abandonItem(enrichmentrequestv1.FamilyHistory)
	cmd := AbandonEnrichmentCommand(item)

	if cmd.TargetState != "ERROR" || cmd.Error != "timeout" || cmd.QuotaAction != "none" {
		t.Errorf("target/error/quota = %q/%q/%q", cmd.TargetState, cmd.Error, cmd.QuotaAction)
	}
	if !slices.Equal(cmd.SourceStates, []string{"PENDING", "RUNNING"}) {
		t.Errorf("source states = %v", cmd.SourceStates)
	}
	if cmd.TransitionID != "abandon:"+item.EnrichmentID.String() {
		t.Errorf("transition id = %q", cmd.TransitionID)
	}
	if cmd.UserID != item.UserID || cmd.Family != item.Family {
		t.Errorf("user/family = %v/%q", cmd.UserID, cmd.Family)
	}
	if cmd.ScanID != item.ScanID || cmd.EnrichmentID != item.EnrichmentID {
		t.Errorf("path ids = %v/%v", cmd.ScanID, cmd.EnrichmentID)
	}
	if cmd.Result != nil {
		t.Errorf("result = %+v, want nil", cmd.Result)
	}
	body, err := json.Marshal(cmd)
	if err != nil || bytes.Contains(body, []byte(`"result"`)) {
		t.Errorf("body %s, err %v: want no result", body, err)
	}

	// CA3.4, CA5.8: an abandoned deployer releases its credit; a history never moves one.
	for family, want := range map[enrichmentrequestv1.Family]string{
		enrichmentrequestv1.FamilyDeployer: walletQuotaRelease,
		enrichmentrequestv1.FamilyHistory:  walletQuotaNone,
	} {
		if got := AbandonEnrichmentCommand(abandonItem(family)).QuotaAction; got != want {
			t.Errorf("%s: quota_action = %q, want %q", family, got, want)
		}
	}
}

type abandonStep struct {
	outcome string
	err     error
}

type abandonHarness struct {
	items     []scanhttp.OpenEnrichment
	listErr   error
	steps     map[uuid.UUID]abandonStep
	gotBefore time.Time
	gotLimit  int
	posted    []uuid.UUID
	records   []string
	logs      bytes.Buffer
}

func (h *abandonHarness) abandoner() *EnrichmentAbandoner {
	return &EnrichmentAbandoner{
		list: func(_ context.Context, before time.Time, limit int) ([]scanhttp.OpenEnrichment, error) {
			h.gotBefore, h.gotLimit = before, limit
			return h.items, h.listErr
		},
		apply: func(_ context.Context, _, _, id uuid.UUID, _ []byte) (string, string, error) {
			h.posted = append(h.posted, id)
			s, ok := h.steps[id]
			if !ok {
				s = abandonStep{outcome: "applied"}
			}
			return s.outcome, "", s.err
		},
		record:   func(source, outcome string) { h.records = append(h.records, source+"/"+outcome) },
		log:      zerolog.New(&h.logs),
		rejected: map[uuid.UUID]struct{}{},
	}
}

// CA4.4, ET7: every open enrichment past its delay is abandoned, page by page.
func TestEnrichmentAbandonerTick(t *testing.T) {
	now := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)
	a, b, c := abandonItem("history"), abandonItem("deployer"), abandonItem("history")

	t.Run("lists the cutoff and the page size, posts each item in order", func(t *testing.T) {
		h := &abandonHarness{items: []scanhttp.OpenEnrichment{a, b}}
		h.abandoner().tick(context.Background(), now)
		if !h.gotBefore.Equal(now.Add(-15*time.Minute)) || h.gotLimit != 100 {
			t.Errorf("list got %v, %d", h.gotBefore, h.gotLimit)
		}
		if !slices.Equal(h.posted, []uuid.UUID{a.EnrichmentID, b.EnrichmentID}) {
			t.Errorf("posted %v", h.posted)
		}
	})

	t.Run("already_applied and already_terminal are counted and the tick goes on", func(t *testing.T) {
		h := &abandonHarness{items: []scanhttp.OpenEnrichment{a, b, c}, steps: map[uuid.UUID]abandonStep{
			a.EnrichmentID: {outcome: "already_applied"}, b.EnrichmentID: {outcome: "already_terminal"},
		}}
		h.abandoner().tick(context.Background(), now)
		want := []string{"abandon/already_applied", "abandon/already_terminal", "abandon/applied"}
		if len(h.posted) != 3 || !slices.Equal(h.records, want) {
			t.Errorf("posted %d, records %v", len(h.posted), h.records)
		}
	})

	t.Run("a rejected item is logged, remembered, and skipped at the next tick", func(t *testing.T) {
		h := &abandonHarness{items: []scanhttp.OpenEnrichment{a, b}, steps: map[uuid.UUID]abandonStep{
			a.EnrichmentID: {outcome: "rejected"},
		}}
		ab := h.abandoner()
		ab.tick(context.Background(), now)
		if len(h.posted) != 2 || !slices.Contains(h.records, "abandon/rejected") {
			t.Errorf("first tick posted %d, records %v", len(h.posted), h.records)
		}
		if !strings.Contains(h.logs.String(), `"level":"error"`) || !strings.Contains(h.logs.String(), a.EnrichmentID.String()) {
			t.Errorf("log %q: want an error naming the enrichment", h.logs.String())
		}
		h.posted = nil
		ab.tick(context.Background(), now)
		if !slices.Equal(h.posted, []uuid.UUID{b.EnrichmentID}) {
			t.Errorf("second tick posted %v, want only the second item", h.posted)
		}
	})

	for name, step := range map[string]abandonStep{
		"retryable_error": {outcome: "retryable_error"},
		"transport error": {err: errors.New("503")},
		"unknown outcome": {outcome: "surprise"},
	} {
		t.Run(name+" on the first item ends the tick", func(t *testing.T) {
			h := &abandonHarness{items: []scanhttp.OpenEnrichment{a, b}, steps: map[uuid.UUID]abandonStep{a.EnrichmentID: step}}
			h.abandoner().tick(context.Background(), now)
			if !slices.Equal(h.posted, []uuid.UUID{a.EnrichmentID}) || len(h.records) != 1 {
				t.Errorf("posted %v, records %v", h.posted, h.records)
			}
		})
	}

	t.Run("a list error is warned, counted transport, and posts nothing", func(t *testing.T) {
		h := &abandonHarness{items: []scanhttp.OpenEnrichment{a}, listErr: errors.New("down")}
		h.abandoner().tick(context.Background(), now)
		if len(h.posted) != 0 || !slices.Equal(h.records, []string{"abandon/transport"}) {
			t.Errorf("posted %v, records %v", h.posted, h.records)
		}
		if !strings.Contains(h.logs.String(), `"level":"warn"`) {
			t.Errorf("log %q: want a warning", h.logs.String())
		}
	})
}

// ET7: the delay, the period and the page size are fixed by the design.
func TestEnrichmentAbandonConstants(t *testing.T) {
	if enrichmentAbandonAfter != 15*time.Minute {
		t.Errorf("after = %v", enrichmentAbandonAfter)
	}
	if enrichmentAbandonEvery != time.Minute {
		t.Errorf("every = %v", enrichmentAbandonEvery)
	}
	if enrichmentAbandonLimit != 100 {
		t.Errorf("limit = %d", enrichmentAbandonLimit)
	}
	if enrichmentAbandonCause != "timeout" {
		t.Errorf("cause = %q", enrichmentAbandonCause)
	}
}
