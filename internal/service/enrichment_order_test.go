package service

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/repository"
	"cafe-discovery/pkg/scan"

	"github.com/google/uuid"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
)

type orderReply struct {
	outcome string
	err     error
}

// CA3.1, CA3.7, CA5.1-CA5.5, CA5.9
func TestOrder(t *testing.T) {
	t.Parallel()
	userID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	boom := errors.New("boom")
	usage := &PlanUsage{WalletScansUsed: 3}
	dep := []enrichmentrequestv1.Family{enrichmentrequestv1.FamilyDeployer}
	contract := func() *domain.ScanResultEntity {
		e := offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1), contractChain(137),
			addressv1.Chain{ChainID: 10, Qualification: addressv1.QualificationNotDeployed})
		e.ID = uuid.MustParse("22222222-2222-4222-8222-222222222222")
		e.Address = "0xAbC0000000000000000000000000000000000001"
		return e
	}
	ordered := func(status string) *domain.ScanResultEntity {
		e := contract()
		e.Enrichments = []domain.ScanEnrichment{{EnrichmentID: EnrichmentID(e.ID, enrichmentrequestv1.FamilyDeployer), Family: "deployer", Status: status}}
		return e
	}
	failed := contract()
	failed.Status = scan.StateFAILED
	eoa := offerScan(scan.StateSUCCESS, addressv1.AccountTypeEOA, addressv1.Chain{ChainID: 1, Qualification: addressv1.QualificationEOA})
	reserved := repository.EnrichmentReservation{Outcome: repository.EnrichmentReserved}
	duplicate := repository.EnrichmentReservation{Outcome: repository.EnrichmentDuplicate}
	quota := repository.EnrichmentReservation{Outcome: repository.EnrichmentQuota}
	applied, retry, rejected := orderReply{outcome: "applied"}, orderReply{outcome: "retryable_error"}, orderReply{outcome: "rejected"}
	history := []enrichmentrequestv1.Family{enrichmentrequestv1.FamilyHistory}

	tests := []struct {
		name      string
		e         *domain.ScanResultEntity
		latest    bool
		families  []enrichmentrequestv1.Family
		absent    bool
		sources   FamilySources
		res       repository.EnrichmentReservation
		resErr    error
		replies   []orderReply
		wantErr   error
		wantCalls []string
		metric    string
		status    string
	}{
		{name: "records PENDING per chain", e: contract(), latest: true, families: dep, res: reserved, replies: []orderReply{applied},
			wantCalls: []string{"present", "reserve", "apply"}, metric: "ordered", status: "PENDING"},
		{name: "already_applied counts as ordered", e: contract(), latest: true, families: dep, res: reserved, replies: []orderReply{{outcome: "already_applied"}},
			wantCalls: []string{"present", "reserve", "apply"}, metric: "ordered", status: "PENDING"},
		{name: "retryable then applied", e: contract(), latest: true, families: dep, res: reserved, replies: []orderReply{retry, applied},
			wantCalls: []string{"present", "reserve", "apply", "apply"}, metric: "ordered", status: "PENDING"},
		{name: "not latest", e: contract(), families: dep, wantErr: ErrEnrichmentNotOrderable, metric: "not_orderable"},
		{name: "scan in error", e: failed, latest: true, families: dep, wantErr: ErrEnrichmentNotOrderable, metric: "not_orderable"},
		{name: "eoa not offered", e: eoa, latest: true, families: dep, wantErr: ErrFamilyNotOffered, metric: "not_offered"},
		{name: "no declared chain not offered", e: contract(), latest: true, families: dep, sources: declaredChains{}, wantErr: ErrFamilyNotOffered, metric: "not_offered"},
		{name: "history not offered", e: contract(), latest: true, families: history, wantErr: ErrFamilyNotOffered, metric: "not_offered"},
		{name: "already ordered DONE", e: ordered("DONE"), latest: true, families: dep, metric: "already_ordered", status: "DONE"},
		{name: "already ordered ERROR", e: ordered("ERROR"), latest: true, families: dep, metric: "already_ordered", status: "ERROR"},
		{name: "worker absent", e: contract(), latest: true, families: dep, absent: true, wantErr: ErrEnrichmentWorkerUnavailable,
			wantCalls: []string{"present"}, metric: "worker_unavailable"},
		{name: "quota refused", e: contract(), latest: true, families: dep, res: quota, wantErr: &EnrichmentLimitError{},
			wantCalls: []string{"present", "reserve"}, metric: "limit_reached"},
		{name: "reserve error", e: contract(), latest: true, families: dep, resErr: boom, wantErr: ErrEnrichmentUnavailable,
			wantCalls: []string{"present", "reserve"}, metric: "record_failed"},
		{name: "duplicate recorded without credit", e: contract(), latest: true, families: dep, res: duplicate, replies: []orderReply{{outcome: "already_applied"}},
			wantCalls: []string{"present", "reserve", "apply"}, metric: "ordered", status: "PENDING"},
		// F3: a Duplicate belongs to a concurrent order; a record failure never releases it.
		{name: "duplicate record failure keeps the credit", e: contract(), latest: true, families: dep, res: duplicate, replies: []orderReply{rejected},
			wantErr: ErrEnrichmentUnavailable, wantCalls: []string{"present", "reserve", "apply"}, metric: "record_failed"},
		{name: "reserved rejected releases", e: contract(), latest: true, families: dep, res: reserved, replies: []orderReply{rejected},
			wantErr: ErrEnrichmentUnavailable, wantCalls: []string{"present", "reserve", "apply", "release"}, metric: "record_failed"},
		{name: "reserved retryable twice releases", e: contract(), latest: true, families: dep, res: reserved, replies: []orderReply{retry, retry},
			wantErr: ErrEnrichmentUnavailable, wantCalls: []string{"present", "reserve", "apply", "apply", "release"}, metric: "record_failed"},
		{name: "reserved transport errors release", e: contract(), latest: true, families: dep, res: reserved, replies: []orderReply{{err: boom}, {err: boom}},
			wantErr: ErrEnrichmentUnavailable, wantCalls: []string{"present", "reserve", "apply", "apply", "release"}, metric: "record_failed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			wantID := EnrichmentID(tc.e.ID, enrichmentrequestv1.FamilyDeployer)
			var calls, metrics []string
			var bodies [][]byte
			sources := tc.sources
			if sources == nil {
				sources = declaredChains{1: true}
			}
			o := NewEnrichmentOrderer(sources,
				func(f enrichmentrequestv1.Family) bool { calls = append(calls, "present"); return !tc.absent },
				func(u, id uuid.UUID) (repository.EnrichmentReservation, *PlanUsage, error) {
					calls = append(calls, "reserve")
					if u != userID || id != wantID {
						t.Errorf("reserve(%s, %s), want (%s, %s)", u, id, userID, wantID)
					}
					return tc.res, usage, tc.resErr
				},
				func(id uuid.UUID) error {
					calls = append(calls, "release")
					if id != wantID {
						t.Errorf("release(%s), want %s", id, wantID)
					}
					return nil
				},
				func(_ context.Context, _, _, id uuid.UUID, body []byte) (string, string, error) {
					calls = append(calls, "apply")
					bodies = append(bodies, body)
					if id != wantID || len(bodies) > len(tc.replies) {
						t.Errorf("apply(%s) call %d unexpected", id, len(bodies))
						return "", "", errors.New("unexpected apply")
					}
					r := tc.replies[len(bodies)-1]
					return r.outcome, "", r.err
				},
				func(string, any) error { t.Error("publish called before OC-P65d"); return nil },
				func(family, outcome string) { metrics = append(metrics, family+"/"+outcome) },
				func(source, _ string) {
					if source != "order" {
						t.Errorf("transition source = %q", source)
					}
				})
			got, err := o.Order(t.Context(), userID, tc.e, tc.latest, tc.families)
			switch want := tc.wantErr.(type) {
			case nil:
				if err != nil {
					t.Fatalf("Order: %v", err)
				}
			case *EnrichmentLimitError:
				var le *EnrichmentLimitError
				if !errors.As(err, &le) || le.Usage != usage {
					t.Fatalf("err = %v, want EnrichmentLimitError with the usage", err)
				}
			default:
				if !errors.Is(err, want) {
					t.Fatalf("err = %v, want %v", err, want)
				}
			}
			if !slices.Equal(calls, tc.wantCalls) {
				t.Fatalf("calls = %v, want %v", calls, tc.wantCalls)
			}
			if tc.metric != "" && !slices.Equal(metrics, []string{string(tc.families[0]) + "/" + tc.metric}) {
				t.Fatalf("metrics = %v, want outcome %s", metrics, tc.metric)
			}
			if tc.status == "" {
				return
			}
			if len(got) != 1 || got[0].Family != "deployer" || got[0].Status != tc.status || got[0].EnrichmentID != wantID {
				t.Fatalf("result = %+v, want deployer %s", got, tc.status)
			}
			if tc.status == "PENDING" {
				if len(got[0].Chains) != 2 || got[0].Chains[0] != (domain.EnrichmentChain{ChainID: 1, Outcome: "pending"}) || got[0].Chains[1].ChainID != 137 {
					t.Fatalf("chains = %+v, want 1 and 137 pending", got[0].Chains)
				}
				assertOrderBody(t, bodies[len(bodies)-1], userID, wantID)
			}
		})
	}
}

// CA3.1, CA5.2: the record posts one PENDING chain per contract chain, no quota action.
func assertOrderBody(t *testing.T, raw []byte, userID, id uuid.UUID) {
	t.Helper()
	var b struct {
		TransitionID string   `json:"transition_id"`
		UserID       string   `json:"user_id"`
		Family       string   `json:"family"`
		SourceStates []string `json:"source_states"`
		TargetState  string   `json:"target_state"`
		QuotaAction  string   `json:"quota_action"`
		Result       struct {
			Chains []struct {
				ChainID int64  `json:"chain_id"`
				Outcome string `json:"outcome"`
			} `json:"chains"`
		} `json:"result"`
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		t.Fatalf("body %s: %v", raw, err)
	}
	if b.TransitionID != "order:"+id.String() || b.UserID != userID.String() || b.Family != "deployer" ||
		!slices.Equal(b.SourceStates, []string{"PENDING"}) || b.TargetState != "PENDING" || b.QuotaAction != "none" {
		t.Fatalf("body = %s", raw)
	}
	if len(b.Result.Chains) != 2 || b.Result.Chains[0].ChainID != 1 || b.Result.Chains[1].ChainID != 137 ||
		b.Result.Chains[0].Outcome != "pending" || b.Result.Chains[1].Outcome != "pending" {
		t.Fatalf("chains = %+v, want 1 and 137 pending", b.Result.Chains)
	}
}
