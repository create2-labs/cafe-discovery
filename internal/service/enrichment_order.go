package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/repository"
	"cafe-discovery/pkg/scan"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
)

// sourceOrder is the metric source of the order record transitions (design §6.24 rule 2.5).
const sourceOrder = "order"

// Outcomes of the order metric (design §6.24 rule 6).
const (
	orderOutcomeOrdered           = "ordered"
	orderOutcomeAlreadyOrdered    = "already_ordered"
	orderOutcomeNotOrderable      = "not_orderable"
	orderOutcomeNotOffered        = "not_offered"
	orderOutcomeWorkerUnavailable = "worker_unavailable"
	orderOutcomeLimitReached      = "limit_reached"
	orderOutcomeRecordFailed      = "record_failed"
	orderOutcomePublishFailed     = "publish_failed"
)

// orderPublishCause is the error of the ERROR record of a family whose publication failed.
const orderPublishCause = "publication failed"

var (
	// ErrEnrichmentNotOrderable means the scan is not a latest SUCCESS result.
	ErrEnrichmentNotOrderable = errors.New("enrichment not orderable")
	// ErrFamilyNotOffered means the family is not offered on this scan; it is wrapped with the family.
	ErrFamilyNotOffered = errors.New("enrichment family not offered")
	// ErrEnrichmentWorkerUnavailable means no worker serves the family; it is wrapped with the family.
	ErrEnrichmentWorkerUnavailable = errors.New("enrichment worker unavailable")
	// ErrEnrichmentUnavailable means the order could not be reserved or recorded.
	ErrEnrichmentUnavailable = errors.New("enrichment unavailable")
)

// EnrichmentLimitError means the wallet quota refuses the order; Usage is the plan usage.
type EnrichmentLimitError struct {
	Usage *PlanUsage
}

func (e *EnrichmentLimitError) Error() string {
	return "enrichment limit reached"
}

// EnrichmentOrderer checks, reserves, and records an enrichment order (design §6.24).
type EnrichmentOrderer struct {
	sources FamilySources
	// present tells whether a worker of the family is present.
	present func(enrichmentrequestv1.Family) bool
	// reserve takes one wallet-bucket credit for the enrichment.
	reserve func(userID, enrichmentID uuid.UUID) (repository.EnrichmentReservation, *PlanUsage, error)
	// release gives back the credit of the enrichment.
	release func(enrichmentID uuid.UUID) error
	// apply posts a transition command to Persistence.
	apply enrichmentApply
	// publish publishes a request on a subject.
	publish func(subject string, payload any) error
	// record counts one family order by family and outcome.
	record func(family, outcome string)
	// recordTransition counts one enrichment transition by source and outcome.
	recordTransition func(source, outcome string)
}

// NewEnrichmentOrderer builds an EnrichmentOrderer from its functions.
func NewEnrichmentOrderer(
	sources FamilySources,
	present func(enrichmentrequestv1.Family) bool,
	reserve func(userID, enrichmentID uuid.UUID) (repository.EnrichmentReservation, *PlanUsage, error),
	release func(enrichmentID uuid.UUID) error,
	apply enrichmentApply,
	publish func(subject string, payload any) error,
	record func(family, outcome string),
	recordTransition func(source, outcome string),
) *EnrichmentOrderer {
	return &EnrichmentOrderer{
		sources:          sources,
		present:          present,
		reserve:          reserve,
		release:          release,
		apply:            apply,
		publish:          publish,
		record:           record,
		recordTransition: recordTransition,
	}
}

// orderItem is one requested family while an order runs.
type orderItem struct {
	family       enrichmentrequestv1.Family
	enrichmentID uuid.UUID
	// kept is the enrichment already ordered, read as stored; nil for a new family.
	kept *domain.ScanEnrichment
	// chains are the chains the order records and requests.
	chains []domain.EnrichmentChain
	// reserved is true when this call took the credit; a Duplicate belongs to a concurrent order.
	reserved bool
	// outcome is the metric outcome of the family; empty until known.
	outcome string
}

// Order checks the order of families on e, reserves one credit per new family, and records
// each as PENDING, in request order (design §6.24 rule 2). Each family this call reserved is
// published after its record (design §6.25). It returns one enrichment per requested family.
func (o *EnrichmentOrderer) Order(
	ctx context.Context,
	userID uuid.UUID,
	e *domain.ScanResultEntity,
	latest bool,
	families []enrichmentrequestv1.Family,
) ([]domain.ScanEnrichment, error) {
	items := make([]*orderItem, len(families))
	for i, f := range families {
		items[i] = &orderItem{family: f}
	}
	if e == nil || !latest || !strings.EqualFold(strings.TrimSpace(e.Status), scan.StateSUCCESS) {
		o.finish(items, orderOutcomeNotOrderable, true)
		return nil, ErrEnrichmentNotOrderable
	}

	// Step 2: the families already ordered are kept; the others must be offered.
	offered := OrderableFamilies(e, latest, o.sources)
	var pending []*orderItem
	for _, it := range items {
		it.enrichmentID = EnrichmentID(e.ID, it.family)
		if i := slices.IndexFunc(e.Enrichments, func(en domain.ScanEnrichment) bool { return en.Family == string(it.family) }); i >= 0 {
			it.kept = &e.Enrichments[i]
			it.outcome = orderOutcomeAlreadyOrdered
			continue
		}
		pending = append(pending, it)
	}
	for _, it := range pending {
		if !slices.ContainsFunc(offered, func(f OrderableFamily) bool { return f.Family == it.family }) {
			o.finish(items, orderOutcomeNotOffered, false)
			return nil, fmt.Errorf("%w: %s", ErrFamilyNotOffered, it.family)
		}
	}

	// Step 3: a worker must be present; nothing is reserved yet.
	for _, it := range pending {
		if !o.present(it.family) {
			o.finish(items, orderOutcomeWorkerUnavailable, true)
			return nil, fmt.Errorf("%w: %s", ErrEnrichmentWorkerUnavailable, it.family)
		}
	}

	// Rule 4: the requests are checked before any reservation.
	for _, it := range pending {
		for _, id := range FamilyChainIDs(e, it.family) {
			it.chains = append(it.chains, domain.EnrichmentChain{ChainID: id, Outcome: "pending"})
		}
		if err := orderRequest(userID, e, it).Validate(); err != nil {
			o.finish(items, orderOutcomeRecordFailed, false)
			return nil, fmt.Errorf("%w: %s request: %w", ErrEnrichmentUnavailable, it.family, err)
		}
	}

	// Step 4: one credit per new family.
	for _, it := range pending {
		res, usage, err := o.reserve(userID, it.enrichmentID)
		if err != nil {
			o.releaseFrom(e.ID, pending)
			o.finish(items, orderOutcomeRecordFailed, false)
			return nil, fmt.Errorf("%w: reserve %s: %w", ErrEnrichmentUnavailable, it.family, err)
		}
		switch res.Outcome {
		case repository.EnrichmentReserved:
			it.reserved = true
		case repository.EnrichmentDuplicate:
			// A concurrent order holds the credit: record the family, never release it.
		case repository.EnrichmentQuota:
			o.releaseFrom(e.ID, pending)
			o.finish(items, orderOutcomeLimitReached, false)
			return nil, &EnrichmentLimitError{Usage: usage}
		default:
			o.releaseFrom(e.ID, pending)
			o.finish(items, orderOutcomeRecordFailed, false)
			return nil, fmt.Errorf("%w: reserve %s: unknown outcome %q", ErrEnrichmentUnavailable, it.family, res.Outcome)
		}
	}

	// Step 5: the record and the publication of each new family, one after another.
	// A family reserved by a concurrent order (Duplicate) is recorded, never published.
	for n, it := range pending {
		if err := o.recordFamily(ctx, userID, e, it); err != nil {
			o.releaseFrom(e.ID, pending[n:])
			o.finish(items, orderOutcomeRecordFailed, false)
			return nil, fmt.Errorf("%w: record %s: %w", ErrEnrichmentUnavailable, it.family, err)
		}
		if it.reserved {
			if err := o.publishFamily(ctx, userID, e, it); err != nil {
				o.releaseFrom(e.ID, pending[n+1:])
				it.outcome = orderOutcomePublishFailed
				o.finish(items, orderOutcomeRecordFailed, false)
				return nil, fmt.Errorf("%w: publish %s: %w", ErrEnrichmentUnavailable, it.family, err)
			}
		}
		it.outcome = orderOutcomeOrdered
	}
	o.finish(items, "", false)

	out := make([]domain.ScanEnrichment, len(items))
	for i, it := range items {
		if it.kept != nil {
			out[i] = *it.kept
			continue
		}
		out[i] = domain.ScanEnrichment{EnrichmentID: it.enrichmentID, Family: string(it.family), Status: enrichmentStatePending, Chains: it.chains}
	}
	return out, nil
}

// orderRequest returns the request published for a new family (design §6.24 rule 4).
func orderRequest(userID uuid.UUID, e *domain.ScanResultEntity, it *orderItem) enrichmentrequestv1.Request {
	chains := make([]enrichmentrequestv1.Chain, len(it.chains))
	for i, c := range it.chains {
		chains[i] = enrichmentrequestv1.Chain{ChainID: c.ChainID}
	}
	return enrichmentrequestv1.Request{
		EnrichmentID: it.enrichmentID.String(),
		ScanID:       e.ID.String(),
		UserID:       userID.String(),
		Address:      strings.ToLower(e.Address),
		Family:       it.family,
		Chains:       chains,
	}
}

// recordFamily posts the PENDING record of a new family, at most walletLifecycleAttempts
// times (design §6.24 rule 2.5, §6.16 rule 3).
func (o *EnrichmentOrderer) recordFamily(ctx context.Context, userID uuid.UUID, e *domain.ScanResultEntity, it *orderItem) error {
	cmd := enrichmentCommand{
		ScanID:       e.ID,
		EnrichmentID: it.enrichmentID,
		TransitionID: "order:" + it.enrichmentID.String(),
		UserID:       userID,
		Family:       it.family,
		SourceStates: []string{enrichmentStatePending},
		TargetState:  enrichmentStatePending,
		QuotaAction:  walletQuotaNone,
		Result:       &enrichmentResult{Chains: make([]enrichmentChain, len(it.chains))},
	}
	for i, c := range it.chains {
		cmd.Result.Chains[i] = enrichmentChain{ChainID: c.ChainID, Outcome: c.Outcome}
	}
	body, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("encode: %w", err)
	}
	lastErr := errors.New("no attempt")
	for attempt := 0; attempt < walletLifecycleAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(walletLifecycleGap):
			}
		}
		callCtx, cancel := context.WithTimeout(ctx, walletLifecycleTimeout)
		outcome, _, err := o.apply(callCtx, userID, e.ID, it.enrichmentID, body)
		cancel()
		if err != nil {
			o.recordTransition(sourceOrder, walletLifecycleTransport)
			lastErr = fmt.Errorf("post: %w", err)
			continue
		}
		o.recordTransition(sourceOrder, outcome)
		switch outcome {
		case "applied", "already_applied":
			return nil
		case "retryable_error":
			lastErr = errors.New("retryable_error")
		default:
			return fmt.Errorf("outcome %q", outcome)
		}
	}
	return lastErr
}

// publishFamily publishes the request of a recorded family. When the publication fails, the
// family is closed at once and its credit released (design §6.25 rule 2): the ERROR post
// is sent once; unless it is answered applied, already_applied, or already_terminal, the
// ledger row is released directly and the record is left to the abandon.
func (o *EnrichmentOrderer) publishFamily(ctx context.Context, userID uuid.UUID, e *domain.ScanResultEntity, it *orderItem) error {
	pubErr := o.publish(enrichmentrequestv1.Subject(it.family), orderRequest(userID, e, it))
	if pubErr == nil {
		return nil
	}
	cmd := enrichmentCommand{
		ScanID:       e.ID,
		EnrichmentID: it.enrichmentID,
		TransitionID: "publish:" + it.enrichmentID.String(),
		UserID:       userID,
		Family:       it.family,
		SourceStates: []string{enrichmentStatePending},
		TargetState:  enrichmentStateError,
		QuotaAction:  enrichmentQuota(it.family, enrichmentStateError),
		Error:        orderPublishCause,
	}
	closed := false
	if body, err := json.Marshal(cmd); err != nil {
		log.Error().Err(err).Str("scan_id", e.ID.String()).Str("enrichment_id", it.enrichmentID.String()).Msg("enrichment order: close encode failed")
	} else {
		callCtx, cancel := context.WithTimeout(ctx, walletLifecycleTimeout)
		outcome, _, err := o.apply(callCtx, userID, e.ID, it.enrichmentID, body)
		cancel()
		if err != nil {
			o.recordTransition(sourceOrder, walletLifecycleTransport)
		} else {
			o.recordTransition(sourceOrder, outcome)
			closed = outcome == "applied" || outcome == "already_applied" || outcome == "already_terminal"
		}
	}
	if closed {
		// Persistence released the credit in its transaction.
		it.reserved = false
	} else {
		log.Error().Str("scan_id", e.ID.String()).Str("enrichment_id", it.enrichmentID.String()).Str("family", string(it.family)).Msg("enrichment order: close after failed publication not applied; releasing the credit directly")
		o.releaseFrom(e.ID, []*orderItem{it})
	}
	return pubErr
}

// releaseFrom gives back the credit of the families of items this call reserved. A family
// held by a concurrent order (Duplicate) is never released.
func (o *EnrichmentOrderer) releaseFrom(scanID uuid.UUID, items []*orderItem) {
	for _, it := range items {
		if !it.reserved {
			continue
		}
		if err := o.release(it.enrichmentID); err != nil {
			log.Error().Err(err).Str("scan_id", scanID.String()).Str("enrichment_id", it.enrichmentID.String()).Str("family", string(it.family)).Msg("enrichment order: release failed")
		}
		it.reserved = false
	}
}

// finish records one metric outcome per requested family. A family whose outcome is known
// (kept, or recorded) keeps it unless overwrite is set; the others get fallback.
func (o *EnrichmentOrderer) finish(items []*orderItem, fallback string, overwrite bool) {
	for _, it := range items {
		if overwrite || it.outcome == "" {
			it.outcome = fallback
		}
		o.record(string(it.family), it.outcome)
	}
}
