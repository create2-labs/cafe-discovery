package service

import (
	"context"
	"encoding/json"
	"time"

	"cafe-discovery/internal/metrics"
	"cafe-discovery/internal/persistence/scanhttp"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// Abandon rule of an open enrichment (design §6.18).
const (
	// enrichmentAbandonAfter is the enrichment delay after which an open
	// enrichment becomes an error (ET7).
	enrichmentAbandonAfter = 15 * time.Minute
	// enrichmentAbandonEvery is the period between two ticks.
	enrichmentAbandonEvery = time.Minute
	// enrichmentAbandonLimit is the page size of one tick, the maximum of the list route.
	enrichmentAbandonLimit = 100
	// enrichmentAbandonCause is the error of an abandoned enrichment.
	enrichmentAbandonCause = "timeout"
	// sourceAbandon is the metric source of the abandon transitions.
	sourceAbandon = "abandon"
)

// enrichmentList lists the open enrichments created before createdBefore.
type enrichmentList func(ctx context.Context, createdBefore time.Time, limit int) ([]scanhttp.OpenEnrichment, error)

// EnrichmentAbandoner moves the enrichments still open after
// enrichmentAbandonAfter to ERROR (design §6.18 rule 3).
type EnrichmentAbandoner struct {
	list  enrichmentList
	apply enrichmentApply
	// record counts one enrichment transition by source and outcome.
	record func(source, outcome string)
	log    zerolog.Logger
	// rejected holds the enrichments Persistence rejected for good. It lives in memory.
	rejected map[uuid.UUID]struct{}
}

// AbandonEnrichmentCommand returns the transition command that moves an open
// enrichment to ERROR with the cause enrichmentAbandonCause. The fixed
// transition id makes a repeated abandon, or one from another replica,
// already_applied.
func AbandonEnrichmentCommand(item scanhttp.OpenEnrichment) enrichmentCommand {
	return enrichmentCommand{
		ScanID:       item.ScanID,
		EnrichmentID: item.EnrichmentID,
		TransitionID: "abandon:" + item.EnrichmentID.String(),
		UserID:       item.UserID,
		Family:       item.Family,
		SourceStates: []string{enrichmentStatePending, enrichmentStateRunning},
		TargetState:  enrichmentStateError,
		QuotaAction:  enrichmentQuota(item.Family, enrichmentStateError),
		Error:        enrichmentAbandonCause,
	}
}

// tick abandons one page of the open enrichments created before now minus
// enrichmentAbandonAfter. A retryable, transport or unknown outcome ends the
// tick; the next tick retries.
func (a *EnrichmentAbandoner) tick(ctx context.Context, now time.Time) {
	items, err := a.list(ctx, now.Add(-enrichmentAbandonAfter), enrichmentAbandonLimit)
	if err != nil {
		a.log.Warn().Err(err).Msg("enrichment abandon: list failed")
		a.record(sourceAbandon, walletLifecycleTransport)
		return
	}
	for _, item := range items {
		if _, skip := a.rejected[item.EnrichmentID]; skip {
			continue
		}
		body, err := json.Marshal(AbandonEnrichmentCommand(item))
		if err != nil {
			a.log.Error().Err(err).Str("enrichment_id", item.EnrichmentID.String()).Msg("enrichment abandon: encode failed")
			return
		}
		callCtx, cancel := context.WithTimeout(ctx, walletLifecycleTimeout)
		outcome, _, err := a.apply(callCtx, item.UserID, item.ScanID, item.EnrichmentID, body)
		cancel()
		if err != nil {
			a.log.Warn().Err(err).Str("enrichment_id", item.EnrichmentID.String()).Msg("enrichment abandon: post failed")
			a.record(sourceAbandon, walletLifecycleTransport)
			return
		}
		a.record(sourceAbandon, outcome)
		switch outcome {
		case "applied", "already_applied", "already_terminal":
		case "rejected":
			a.rejected[item.EnrichmentID] = struct{}{}
			a.log.Error().Str("enrichment_id", item.EnrichmentID.String()).Msg("enrichment abandon rejected")
		default:
			// retryable_error or an unknown outcome.
			return
		}
	}
}

// RunEnrichmentAbandoner runs one tick at start, then one per
// enrichmentAbandonEvery, until ctx ends.
func RunEnrichmentAbandoner(ctx context.Context, client *scanhttp.Client) {
	a := &EnrichmentAbandoner{
		list:     client.ListOpenEnrichments,
		apply:    client.ApplyEnrichmentTransition,
		record:   metrics.Get().RecordEnrichmentTransition,
		log:      log.Logger,
		rejected: map[uuid.UUID]struct{}{},
	}
	ticker := time.NewTicker(enrichmentAbandonEvery)
	defer ticker.Stop()
	for {
		a.tick(ctx, time.Now())
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}
