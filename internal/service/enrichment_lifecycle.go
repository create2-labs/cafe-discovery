package service

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"cafe-discovery/internal/metrics"
	"cafe-discovery/internal/persistence/scanhttp"
	"cafe-discovery/pkg/nats"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

const (
	enrichmentLifecycleAlert = "enrichment lifecycle alert"
	sourceLifecycle          = "lifecycle"
)

type enrichmentApply func(ctx context.Context, userID, scanID, enrichmentID uuid.UUID, body []byte) (outcome, status string, err error)

// enrichmentDeliverySettler settles one enrichment lifecycle delivery
// (design §6.17 rule 2).
type enrichmentDeliverySettler struct {
	apply enrichmentApply
	wait  func(ctx context.Context, d time.Duration) error
	// record counts one enrichment transition by source and outcome.
	record func(source, outcome string)
	log    zerolog.Logger
}

// settle settles one delivery. msg is the wallet lifecycle message interface,
// which jetstream.Msg implements. An enrichment transition writes no projection.
func (s enrichmentDeliverySettler) settle(ctx context.Context, msg WalletLifecycleMessage) {
	meta, err := msg.Metadata()
	if err != nil || meta == nil {
		if err == nil {
			err = errors.New("jetstream metadata is missing")
		}
		s.log.Error().Err(err).Msg("enrichment lifecycle metadata unavailable")
		s.record(sourceLifecycle, walletLifecycleMetadata)
		s.finish(msg.NakWithDelay(walletLifecycleNakDelay), "nak")
		return
	}

	cmd, err := EnrichmentTransitionCommand(msg.Subject(), msg.Data(), meta.Stream, meta.Sequence.Stream)
	var body []byte
	if err == nil {
		body, err = json.Marshal(cmd)
	}
	if err != nil {
		s.log.Warn().Err(err).Msg("enrichment lifecycle invalid")
		s.record(sourceLifecycle, walletLifecycleInvalid)
		s.finish(msg.Term(), "term")
		return
	}

	transport := false
	for attempt := 0; attempt < walletLifecycleAttempts; attempt++ {
		if attempt > 0 {
			if err := s.wait(ctx, walletLifecycleGap); err != nil {
				s.log.Warn().Err(err).Msg("enrichment lifecycle delivery interrupted")
				return
			}
		}
		callCtx, cancel := context.WithTimeout(ctx, walletLifecycleTimeout)
		outcome, _, err := s.apply(callCtx, cmd.UserID, cmd.ScanID, cmd.EnrichmentID, body)
		cancel()
		if err != nil {
			transport = true
			s.record(sourceLifecycle, walletLifecycleTransport)
			continue
		}
		s.record(sourceLifecycle, outcome)
		switch outcome {
		case "applied", "already_applied", "already_running", "already_terminal":
			s.finish(msg.Ack(), "ack")
			return
		case "rejected":
			s.log.Warn().Str("outcome", outcome).Msg("enrichment lifecycle rejected")
			s.finish(msg.Term(), "term")
			return
		case "retryable_error":
		default:
			transport = true
		}
	}

	reason := walletLifecycleRetryable
	if transport {
		reason = walletLifecycleTransport
	}
	s.log.Error().Str("reason", reason).Msg(enrichmentLifecycleAlert)
	s.finish(msg.NakWithDelay(walletLifecycleNakDelay), "nak")
}

func (s enrichmentDeliverySettler) finish(err error, action string) {
	if err != nil {
		s.log.Error().Err(err).Str("action", action).Msg("enrichment lifecycle acknowledgement failed")
	}
}

// SettleEnrichmentLifecycle settles one delivery.
// It posts the transition command at most walletLifecycleAttempts times.
func SettleEnrichmentLifecycle(ctx context.Context, client *scanhttp.Client, msg WalletLifecycleMessage) {
	enrichmentDeliverySettler{
		apply:  client.ApplyEnrichmentTransition,
		wait:   waitWalletLifecycle,
		record: metrics.Get().RecordEnrichmentTransition,
		log:    log.Logger,
	}.settle(ctx, msg)
}

// RunEnrichmentLifecycleConsumer binds discovery-enrichment-lifecycle.
// Each delivery is settled by SettleEnrichmentLifecycle.
func RunEnrichmentLifecycleConsumer(ctx context.Context, conn nats.Connection, client *scanhttp.Client) {
	err := conn.ConsumeEnrichmentLifecycle(ctx, func(msg jetstream.Msg) {
		SettleEnrichmentLifecycle(ctx, client, msg)
	})
	if err != nil {
		log.Error().Err(err).Msg("enrichment lifecycle consumer failed")
	}
}
