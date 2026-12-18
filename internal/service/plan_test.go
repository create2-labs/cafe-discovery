package service

import (
	"errors"
	"testing"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/repository"

	"github.com/google/uuid"
)

// CA5.2: one credit per ordered family in the wallet bucket.
func TestGetPlanUsage_CountsOrderedFamilies(t *testing.T) {
	t.Parallel()

	planID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	plan := &domain.Plan{ID: planID, WalletScanLimit: 5}
	user := &domain.User{ID: userID, PlanID: planID}
	svc := NewPlanService(&planQuotaPlanRepo{plan: plan}, &planQuotaUserRepo{user: user})

	// Two wallet scans, one of them deleted by the user, and one ordered family.
	ledger := &usageAPILedgerStub{walletUsed: 2, walletVisible: 1, enrichmentUsed: 1}

	usage, err := svc.GetPlanUsage(userID, ledger)
	if err != nil {
		t.Fatalf("GetPlanUsage: %v", err)
	}
	if usage.WalletScansUsed != 3 {
		t.Fatalf("WalletScansUsed = %d, want 3 (two scans and one ordered family)", usage.WalletScansUsed)
	}
	if usage.WalletScansDeletedByUser != 1 {
		t.Fatalf("WalletScansDeletedByUser = %d, want 1 (an ordered family is not a deleted scan)", usage.WalletScansDeletedByUser)
	}
	if usage.WalletScansLeft != 2 {
		t.Fatalf("WalletScansLeft = %d, want 2", usage.WalletScansLeft)
	}
}

// CA5.3: the order is refused against the wallet limit of the plan; unlimited passes 0.
func TestReserveEnrichmentQuota_UsesWalletLimit(t *testing.T) {
	t.Parallel()

	planID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	enrichmentID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	tests := []struct {
		name      string
		limit     int
		res       repository.EnrichmentReservation
		wantLimit int
	}{
		{"limited plan reserved", 3, repository.EnrichmentReservation{Outcome: repository.EnrichmentReserved, Used: 1}, 3},
		{"limited plan refused", 3, repository.EnrichmentReservation{Outcome: repository.EnrichmentQuota, Used: 3}, 3},
		{"unlimited plan passes zero", 0, repository.EnrichmentReservation{Outcome: repository.EnrichmentReserved, Used: 40}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			plan := &domain.Plan{ID: planID, WalletScanLimit: tt.limit}
			user := &domain.User{ID: userID, PlanID: planID}
			svc := NewPlanService(&planQuotaPlanRepo{plan: plan}, &planQuotaUserRepo{user: user})
			ledger := &usageAPILedgerStub{enrichRes: tt.res}

			res, usage, err := svc.ReserveEnrichmentQuota(userID, enrichmentID, ledger)
			if err != nil {
				t.Fatalf("ReserveEnrichmentQuota: %v", err)
			}
			if ledger.gotEnrichLimit != tt.wantLimit {
				t.Fatalf("quota limit passed to the ledger = %d, want %d", ledger.gotEnrichLimit, tt.wantLimit)
			}
			if res != tt.res {
				t.Fatalf("reservation = %+v, want %+v", res, tt.res)
			}
			if usage == nil {
				t.Fatal("usage is nil")
			}
			if int64(usage.WalletScansUsed) != tt.res.Used {
				t.Fatalf("WalletScansUsed = %d, want %d", usage.WalletScansUsed, tt.res.Used)
			}
			if usage.WalletScanLimit != tt.limit {
				t.Fatalf("WalletScanLimit = %d, want %d", usage.WalletScanLimit, tt.limit)
			}
		})
	}
}

// CA5.3: a ledger failure is an error, never a quota outcome.
func TestReserveEnrichmentQuota_LedgerErrorIsNotAQuotaRefusal(t *testing.T) {
	t.Parallel()

	planID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	userID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	plan := &domain.Plan{ID: planID, WalletScanLimit: 3}
	user := &domain.User{ID: userID, PlanID: planID}
	svc := NewPlanService(&planQuotaPlanRepo{plan: plan}, &planQuotaUserRepo{user: user})
	ledger := &usageAPILedgerStub{enrichErr: errors.New("ledger unavailable")}

	if _, _, err := svc.ReserveEnrichmentQuota(userID, uuid.New(), ledger); err == nil {
		t.Fatal("ledger error was swallowed")
	}
}
