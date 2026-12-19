package service

import (
	"errors"
	"fmt"
	"strconv"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

// Enrichment states and causes of the enrichment
// transition command (ADR_20261023_scanner_onchain, §4.2).
const (
	enrichmentStatePending = "PENDING"
	enrichmentStateRunning = "RUNNING"
	enrichmentStateDone    = "DONE"
	enrichmentStateError   = "ERROR"

	enrichmentCauseNoChainAnswered = "no chain answered"
)

// enrichmentNamespace is the fixed UUIDv5 namespace of enrichment identifiers.
// It never changes: a change would give every open enrichment a second identity.
var enrichmentNamespace = uuid.MustParse("ea4656da-8a52-4c32-a703-37b15d3555ce")

// ErrInvalidEnrichmentEvent is an enrichment lifecycle message that cannot be
// mapped to a transition command.
var ErrInvalidEnrichmentEvent = errors.New("invalid enrichment lifecycle event")

// enrichmentCommand is the JSON body of ApplyEnrichmentTransition.
// ScanID and EnrichmentID are path identifiers and are not part of that body.
type enrichmentCommand struct {
	ScanID       uuid.UUID                  `json:"-"`
	EnrichmentID uuid.UUID                  `json:"-"`
	TransitionID string                     `json:"transition_id"`
	UserID       uuid.UUID                  `json:"user_id"`
	Family       enrichmentrequestv1.Family `json:"family"`
	SourceStates []string                   `json:"source_states"`
	TargetState  string                     `json:"target_state"`
	QuotaAction  string                     `json:"quota_action"`
	Result       *enrichmentResult          `json:"result,omitempty"`
	Error        string                     `json:"error,omitempty"`
}

// enrichmentResult is the result of a DONE or ERROR transition.
type enrichmentResult struct {
	Chains            []enrichmentChain   `json:"chains"`
	PublicKey         string              `json:"public_key,omitempty"`
	TransactionHash   string              `json:"transaction_hash,omitempty"`
	ExposedNetwork    string              `json:"exposed_network,omitempty"`
	PublicKeyRecovery string              `json:"public_key_recovery,omitempty"`
	RelatedAddresses  []addressv1.Related `json:"related_addresses,omitempty"`
}

// enrichmentChain is the outcome of the enrichment on one chain.
type enrichmentChain struct {
	ChainID         int64  `json:"chain_id"`
	Outcome         string `json:"outcome"`
	Code            string `json:"code,omitempty"`
	TransactionHash string `json:"transaction_hash,omitempty"`
	Deployer        string `json:"deployer,omitempty"`
	CreationTxHash  string `json:"creation_tx_hash,omitempty"`
}

// enrichmentQuota returns the quota action of a transition of the family to
// target (design §6.23 rule 4): only the ordered family moves a credit, kept on
// DONE and released on ERROR. It mirrors the rule of Persistence (§5.21).
func enrichmentQuota(family enrichmentrequestv1.Family, target string) string {
	if family != enrichmentrequestv1.FamilyDeployer {
		return walletQuotaNone
	}
	switch target {
	case enrichmentStateDone:
		return walletQuotaKeep
	case enrichmentStateError:
		return walletQuotaRelease
	default:
		return walletQuotaNone
	}
}

// EnrichmentID returns the UUIDv5 identifier of the enrichment of a scan and a
// family: SHA-1 of "<scan_id>:<family>" under enrichmentNamespace.
func EnrichmentID(scanID uuid.UUID, family enrichmentrequestv1.Family) uuid.UUID {
	return uuid.NewSHA1(enrichmentNamespace, []byte(scanID.String()+":"+string(family)))
}

// EnrichmentTransitionCommand maps one enrichment lifecycle payload to a
// transition command. It does not call HTTP, acknowledge a message, or read
// state. The same inputs return the same command.
func EnrichmentTransitionCommand(subject string, payload []byte, stream string, sequence uint64) (enrichmentCommand, error) {
	switch subject {
	case enrichmentlifecyclev1.SubjectEnrichmentStarted:
		msg, err := enrichmentlifecyclev1.DecodeStarted(payload)
		if err != nil {
			return enrichmentCommand{}, invalidEnrichmentEvent(err)
		}
		cmd, err := newEnrichmentCommand(msg.EnrichmentID, msg.ScanID, msg.UserID, msg.Family, stream, sequence)
		if err != nil {
			return enrichmentCommand{}, err
		}
		cmd.SourceStates = []string{enrichmentStatePending}
		cmd.TargetState = enrichmentStateRunning
		cmd.QuotaAction = enrichmentQuota(msg.Family, cmd.TargetState)
		return cmd, nil
	case enrichmentlifecyclev1.SubjectEnrichmentCompleted:
		msg, err := enrichmentlifecyclev1.DecodeCompleted(payload)
		if err != nil {
			return enrichmentCommand{}, invalidEnrichmentEvent(err)
		}
		cmd, err := newEnrichmentCommand(msg.EnrichmentID, msg.ScanID, msg.UserID, msg.Family, stream, sequence)
		if err != nil {
			return enrichmentCommand{}, err
		}
		cmd.SourceStates = []string{enrichmentStatePending, enrichmentStateRunning}
		cmd.Result = &enrichmentResult{Chains: make([]enrichmentChain, 0, len(msg.Chains))}
		answered := false
		for _, c := range msg.Chains {
			answered = answered || c.Outcome == enrichmentlifecyclev1.OutcomeObserved || c.Outcome == enrichmentlifecyclev1.OutcomeNotObserved
			cmd.Result.Chains = append(cmd.Result.Chains, enrichmentChain{
				ChainID: c.ChainID, Outcome: string(c.Outcome), Code: c.Code, TransactionHash: c.TransactionHash,
				Deployer: c.Deployer, CreationTxHash: c.CreationTxHash,
			})
		}
		if !answered {
			cmd.TargetState = enrichmentStateError
			cmd.Error = enrichmentCauseNoChainAnswered
			cmd.QuotaAction = enrichmentQuota(msg.Family, cmd.TargetState)
			return cmd, nil
		}
		cmd.TargetState = enrichmentStateDone
		cmd.Result.PublicKey = msg.PublicKey
		cmd.Result.TransactionHash = msg.TransactionHash
		cmd.Result.ExposedNetwork = msg.ExposedNetwork
		cmd.Result.PublicKeyRecovery = string(msg.PublicKeyRecovery)
		cmd.Result.RelatedAddresses = msg.RelatedAddresses
		cmd.QuotaAction = enrichmentQuota(msg.Family, cmd.TargetState)
		return cmd, nil
	case enrichmentlifecyclev1.SubjectEnrichmentFailed:
		msg, err := enrichmentlifecyclev1.DecodeFailed(payload)
		if err != nil {
			return enrichmentCommand{}, invalidEnrichmentEvent(err)
		}
		cmd, err := newEnrichmentCommand(msg.EnrichmentID, msg.ScanID, msg.UserID, msg.Family, stream, sequence)
		if err != nil {
			return enrichmentCommand{}, err
		}
		cmd.SourceStates = []string{enrichmentStatePending, enrichmentStateRunning}
		cmd.TargetState = enrichmentStateError
		cmd.Error = msg.Error
		cmd.QuotaAction = enrichmentQuota(msg.Family, cmd.TargetState)
		return cmd, nil
	default:
		return enrichmentCommand{}, invalidEnrichmentEvent(fmt.Errorf("subject %s", subject))
	}
}

// newEnrichmentCommand checks the identity of a decoded message and returns the
// command part common to every transition. The caller sets states, result and error.
func newEnrichmentCommand(enrichmentID, scanID, userID string, family enrichmentrequestv1.Family, stream string, sequence uint64) (enrichmentCommand, error) {
	if family != enrichmentrequestv1.FamilyHistory && family != enrichmentrequestv1.FamilyDeployer {
		return enrichmentCommand{}, invalidEnrichmentEvent(errors.New("family"))
	}
	sid, err := uuid.Parse(scanID)
	if err != nil {
		return enrichmentCommand{}, invalidEnrichmentEvent(errors.New("scan_id"))
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return enrichmentCommand{}, invalidEnrichmentEvent(errors.New("user_id"))
	}
	eid, err := uuid.Parse(enrichmentID)
	if err != nil || eid != EnrichmentID(sid, family) {
		return enrichmentCommand{}, invalidEnrichmentEvent(errors.New("enrichment_id"))
	}
	return enrichmentCommand{
		ScanID:       sid,
		EnrichmentID: eid,
		TransitionID: stream + ":" + strconv.FormatUint(sequence, 10),
		UserID:       uid,
		Family:       family,
		QuotaAction:  walletQuotaNone,
	}, nil
}

// invalidEnrichmentEvent wraps err, which names a field or a subject and never a
// payload value, into ErrInvalidEnrichmentEvent.
func invalidEnrichmentEvent(err error) error {
	return fmt.Errorf("%w: %v", ErrInvalidEnrichmentEvent, err)
}
