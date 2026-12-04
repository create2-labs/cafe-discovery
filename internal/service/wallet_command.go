package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"cafe-discovery/internal/address"
	"cafe-discovery/pkg/scan"

	enrichmentlifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentlifecycle/v1"
	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	lifecyclev1 "github.com/create2-labs/cafe-contracts/discovery/scanlifecycle/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

const (
	walletQuotaNone    = "none"
	walletQuotaKeep    = "keep"
	walletQuotaRelease = "release"
)

// Values the history trigger writes that no contract constant provides
// (design §6.16 rule 2). The other chain outcomes are the constants of
// enrichmentlifecyclev1.
const (
	enrichmentOutcomePending  = "pending"
	enrichmentCodeNonceUnread = "nonce_unread"
)

var (
	// ErrInvalidWalletEvent is a lifecycle payload that cannot be decoded,
	// or a wallet event whose address is not a valid Ethereum address.
	ErrInvalidWalletEvent = errors.New("invalid wallet lifecycle event")
	// ErrNotWalletEvent is a decoded lifecycle event whose kind is not wallet.
	ErrNotWalletEvent = errors.New("lifecycle event is not wallet")
)

// walletCommand is the JSON body of ApplyWalletTransition.
// ScanID is the path identifier and is not part of that body.
type walletCommand struct {
	ScanID       uuid.UUID       `json:"-"`
	TransitionID string          `json:"transition_id"`
	UserID       uuid.UUID       `json:"user_id"`
	Address      string          `json:"address"`
	SourceStates []string        `json:"source_states"`
	TargetState  string          `json:"target_state"`
	QuotaAction  string          `json:"quota_action"`
	Result       json.RawMessage `json:"result,omitempty"`
	Error        string          `json:"error,omitempty"`

	// history is the enrichment the wallet transition starts, or nil. It is
	// never part of the Persistence body.
	history *historyTrigger `json:"-"`
}

// historyTrigger is the history enrichment of one completed eoa scan: the
// command that records it before its request, and the request to publish,
// nil when no chain needs a source read.
type historyTrigger struct {
	command enrichmentCommand
	request *enrichmentrequestv1.Request
}

type walletEventIdentity struct {
	scanID  uuid.UUID
	userID  uuid.UUID
	address string
}

// WalletTransitionCommand maps one lifecycle payload to a transition command.
// It does not call HTTP, acknowledge a message, or read pending or wallet state.
// The same inputs return the same command.
func WalletTransitionCommand(subject string, payload []byte, stream string, sequence uint64) (walletCommand, error) {
	switch subject {
	case lifecyclev1.SubjectScanStarted:
		msg, err := lifecyclev1.DecodeStarted(payload)
		if err != nil {
			return walletCommand{}, invalidWalletEvent(err)
		}
		return startedCommand(msg, stream, sequence)
	case lifecyclev1.SubjectScanCompleted:
		msg, err := lifecyclev1.DecodeCompleted(payload)
		if err != nil {
			return walletCommand{}, invalidWalletEvent(err)
		}
		return completedCommand(msg, stream, sequence)
	case lifecyclev1.SubjectScanFailed:
		msg, err := lifecyclev1.DecodeFailed(payload)
		if err != nil {
			return walletCommand{}, invalidWalletEvent(err)
		}
		return failedCommand(msg, stream, sequence)
	default:
		return walletCommand{}, invalidWalletEvent(fmt.Errorf("subject %s", subject))
	}
}

func startedCommand(msg lifecyclev1.Started, stream string, sequence uint64) (walletCommand, error) {
	id, err := walletIdentity(msg.Kind, msg.ScanID, msg.UserID, msg.Address)
	if err != nil {
		return walletCommand{}, err
	}
	return id.command(stream, sequence, []string{scan.StatePENDING}, scan.StateRUNNING, walletQuotaNone), nil
}

func completedCommand(msg lifecyclev1.Completed, stream string, sequence uint64) (walletCommand, error) {
	id, err := walletIdentity(msg.Kind, msg.ScanID, msg.UserID, msg.Address)
	if err != nil {
		return walletCommand{}, err
	}
	cmd := id.command(stream, sequence, []string{scan.StatePENDING, scan.StateRUNNING}, scan.StateSUCCESS, walletQuotaKeep)
	cmd.Result = cloneRaw(msg.Result)
	result, err := addressv1.DecodeResult(msg.Result)
	if err != nil {
		return walletCommand{}, invalidWalletEvent(err)
	}
	cmd.history = historyTriggerFor(id, result, cmd.TransitionID)
	return cmd, nil
}

func failedCommand(msg lifecyclev1.Failed, stream string, sequence uint64) (walletCommand, error) {
	id, err := walletIdentity(msg.Kind, msg.ScanID, msg.UserID, msg.Address)
	if err != nil {
		return walletCommand{}, err
	}
	cmd := id.command(stream, sequence, []string{scan.StatePENDING, scan.StateRUNNING}, scan.StateFAILED, walletQuotaRelease)
	cmd.Error = msg.Error
	return cmd, nil
}

func walletIdentity(kind, scanID, userID, rawAddress string) (walletEventIdentity, error) {
	if kind != scan.KindWallet {
		return walletEventIdentity{}, ErrNotWalletEvent
	}
	sid, err := uuid.Parse(scanID)
	if err != nil {
		return walletEventIdentity{}, invalidWalletEvent(err)
	}
	uid, err := uuid.Parse(userID)
	if err != nil {
		return walletEventIdentity{}, invalidWalletEvent(err)
	}
	normalized, err := address.ValidateAndNormalizeAddress(rawAddress)
	if err != nil {
		return walletEventIdentity{}, invalidWalletEvent(err)
	}
	return walletEventIdentity{scanID: sid, userID: uid, address: normalized}, nil
}

func (id walletEventIdentity) command(stream string, sequence uint64, sources []string, target, quota string) walletCommand {
	return walletCommand{
		ScanID:       id.scanID,
		TransitionID: stream + ":" + strconv.FormatUint(sequence, 10),
		UserID:       id.userID,
		Address:      id.address,
		SourceStates: append([]string(nil), sources...),
		TargetState:  target,
		QuotaAction:  quota,
	}
}

func invalidWalletEvent(err error) error {
	return fmt.Errorf("%w: %v", ErrInvalidWalletEvent, err)
}

func cloneRaw(raw json.RawMessage) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	out := make(json.RawMessage, len(raw))
	copy(out, raw)
	return out
}

// historyTriggerFor plans the history enrichment of a completed wallet scan.
// It returns nil unless result is an eoa (design §6.16 rule 2).
func historyTriggerFor(id walletEventIdentity, result addressv1.Result, transitionID string) *historyTrigger {
	if result.AccountType != addressv1.AccountTypeEOA {
		return nil
	}
	enrichmentID := EnrichmentID(id.scanID, enrichmentrequestv1.FamilyHistory)
	request := &enrichmentrequestv1.Request{
		EnrichmentID: enrichmentID.String(),
		ScanID:       id.scanID.String(),
		UserID:       id.userID.String(),
		Address:      id.address,
		Family:       enrichmentrequestv1.FamilyHistory,
	}
	chains := make([]enrichmentChain, 0, len(result.Chains))
	notObserved := false
	for _, c := range result.Chains {
		switch {
		case c.Nonce == nil:
			chains = append(chains, enrichmentChain{ChainID: c.ChainID, Outcome: string(enrichmentlifecyclev1.OutcomeError), Code: enrichmentCodeNonceUnread})
		case *c.Nonce == 0:
			notObserved = true
			chains = append(chains, enrichmentChain{ChainID: c.ChainID, Outcome: string(enrichmentlifecyclev1.OutcomeNotObserved)})
		default:
			chains = append(chains, enrichmentChain{ChainID: c.ChainID, Outcome: enrichmentOutcomePending})
			request.Chains = append(request.Chains, enrichmentrequestv1.Chain{ChainID: c.ChainID, Nonce: c.Nonce})
		}
	}
	cmd := enrichmentCommand{
		ScanID:       id.scanID,
		EnrichmentID: enrichmentID,
		TransitionID: transitionID + ":history",
		UserID:       id.userID,
		Family:       enrichmentrequestv1.FamilyHistory,
		SourceStates: []string{enrichmentStatePending},
		QuotaAction:  walletQuotaNone,
		Result:       &enrichmentResult{Chains: chains},
	}
	switch {
	case len(request.Chains) > 0:
		cmd.TargetState = enrichmentStatePending
		return &historyTrigger{command: cmd, request: request}
	case notObserved:
		cmd.TargetState = enrichmentStateDone
		cmd.Result.PublicKeyRecovery = string(enrichmentlifecyclev1.PublicKeyRecoveryUnresolved)
	default:
		cmd.TargetState = enrichmentStateError
		cmd.Error = "every chain has an unread nonce"
	}
	return &historyTrigger{command: cmd}
}
