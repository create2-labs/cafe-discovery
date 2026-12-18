package repository

import (
	"errors"
	"time"

	"cafe-discovery/internal/domain"
	"cafe-discovery/pkg/scan"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ScanUsageLedgerRepository implements success-only plan quota ledger queries (IMM-6b P1).
type ScanUsageLedgerRepository interface {
	RecordSuccessUsage(userID, scanID uuid.UUID, kind domain.ScanUsageKind) error
	CountSuccessUsage(userID uuid.UUID, kind domain.ScanUsageKind) (int64, error)
	CountInFlightScans(userID uuid.UUID, kind domain.ScanUsageKind) (int64, error)
	CountVisibleSuccessScans(userID uuid.UUID, kind domain.ScanUsageKind) (int64, error)
	// InTx variants for atomic completion handling (IMM-6b-4).
	RecordSuccessUsageInTx(tx *gorm.DB, userID, scanID uuid.UUID, kind domain.ScanUsageKind) error
	// ReserveScanUsage inserts one ledger row when quota and the parallel cap both allow it.
	// quotaLimit <= 0 skips the quota check. parallelCap is always enforced.
	// A refusal leaves the ledger unchanged.
	ReserveScanUsage(userID, scanID uuid.UUID, kind domain.ScanUsageKind, quotaLimit, parallelCap int) (ScanUsageReservation, error)
	// ReleaseSuccessUsageByScanID deletes the ledger row for this scan.
	ReleaseSuccessUsageByScanID(scanID uuid.UUID) error
	// ListOpenScanReservations returns ledger rows that do not yet have a terminal scan result.
	ListOpenScanReservations() ([]OpenScanReservation, error)
	// ReserveEnrichmentUsage reserves one wallet-bucket credit for an ordered enrichment family.
	// quotaLimit <= 0 means unlimited. A duplicate or a refusal leaves the ledger unchanged.
	ReserveEnrichmentUsage(userID, enrichmentID uuid.UUID, quotaLimit int) (EnrichmentReservation, error)
	// CountWalletBucketUsage counts the ledger rows of kind wallet or enrichment.
	CountWalletBucketUsage(userID uuid.UUID) (int64, error)
}

// EnrichmentReservationOutcome is the result of ReserveEnrichmentUsage.
type EnrichmentReservationOutcome string

const (
	EnrichmentReserved  EnrichmentReservationOutcome = "reserved"
	EnrichmentDuplicate EnrichmentReservationOutcome = "duplicate"
	EnrichmentQuota     EnrichmentReservationOutcome = "quota"
)

// EnrichmentReservation is the outcome of an enrichment credit reservation.
// Used is the wallet-bucket count taken before the insert.
type EnrichmentReservation struct {
	Outcome EnrichmentReservationOutcome
	Used    int64
}

// OpenScanReservation is a reserved scan that has not reached a terminal result.
type OpenScanReservation struct {
	ScanID     uuid.UUID
	UserID     uuid.UUID
	ScanKind   domain.ScanUsageKind
	ConsumedAt time.Time
}

// ScanUsageDeny is why a reservation was refused.
type ScanUsageDeny string

const (
	ScanUsageAllowed      ScanUsageDeny = ""
	ScanUsageDenyQuota    ScanUsageDeny = "quota"
	ScanUsageDenyParallel ScanUsageDeny = "parallel"
)

// ScanUsageReservation is the outcome of an atomic quota reservation.
// Counts are the snapshot taken before the insert.
type ScanUsageReservation struct {
	Reserved         bool
	Deny             ScanUsageDeny
	LedgerCount      int64
	ExtraInFlight    int64
	ParallelInFlight int64
}

type scanUsageLedgerRepository struct {
	db *gorm.DB
}

// NewScanUsageLedgerRepository creates a ledger repository backed by Postgres (or test DB).
func NewScanUsageLedgerRepository(db *gorm.DB) ScanUsageLedgerRepository {
	return &scanUsageLedgerRepository{db: db}
}

var scanUsageInFlightStatuses = []string{scan.StatePENDING, scan.StateRUNNING, ""}

func (r *scanUsageLedgerRepository) RecordSuccessUsage(userID, scanID uuid.UUID, kind domain.ScanUsageKind) error {
	return r.RecordSuccessUsageInTx(r.db, userID, scanID, kind)
}

func (r *scanUsageLedgerRepository) RecordSuccessUsageInTx(tx *gorm.DB, userID, scanID uuid.UUID, kind domain.ScanUsageKind) error {
	if err := validateScanUsageKind(kind); err != nil {
		return err
	}
	event := &domain.ScanUsageEventEntity{
		UserID:     userID,
		ScanID:     scanID,
		ScanKind:   kind,
		ConsumedAt: time.Now().UTC(),
	}
	return tx.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "scan_id"}},
		DoNothing: true,
	}).Create(event).Error
}

func (r *scanUsageLedgerRepository) CountSuccessUsage(userID uuid.UUID, kind domain.ScanUsageKind) (int64, error) {
	if err := validateScanUsageKind(kind); err != nil {
		return 0, err
	}
	var count int64
	err := r.db.Model(&domain.ScanUsageEventEntity{}).
		Where("user_id = ? AND scan_kind = ?", userID, kind).
		Count(&count).Error
	return count, err
}

func (r *scanUsageLedgerRepository) CountInFlightScans(userID uuid.UUID, kind domain.ScanUsageKind) (int64, error) {
	if err := validateScanUsageKind(kind); err != nil {
		return 0, err
	}
	return countInFlight(r.db, userID, kind)
}

func (r *scanUsageLedgerRepository) CountVisibleSuccessScans(userID uuid.UUID, kind domain.ScanUsageKind) (int64, error) {
	if err := validateScanUsageKind(kind); err != nil {
		return 0, err
	}
	switch kind {
	case domain.ScanUsageKindWallet:
		var count int64
		err := r.db.Model(&domain.ScanResultEntity{}).
			Where("user_id = ? AND status = ?", userID, scan.StateSUCCESS).
			Count(&count).Error
		return count, err
	case domain.ScanUsageKindEndpoint:
		var count int64
		err := r.db.Model(&domain.TLSScanResultEntity{}).
			Where("user_id = ? AND \"default\" = ? AND status = ?", userID, false, scan.StateSUCCESS).
			Count(&count).Error
		return count, err
	default:
		return 0, errInvalidScanUsageKind
	}
}

func (r *scanUsageLedgerRepository) ReserveScanUsage(
	userID, scanID uuid.UUID,
	kind domain.ScanUsageKind,
	quotaLimit, parallelCap int,
) (ScanUsageReservation, error) {
	if scanID == uuid.Nil {
		return ScanUsageReservation{}, errors.New("scan id required")
	}
	if err := validateScanUsageKind(kind); err != nil {
		return ScanUsageReservation{}, err
	}
	var out ScanUsageReservation
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := lockUserKindQuota(tx, userID, kind); err != nil {
			return err
		}
		snap, err := loadScanQuotaSnapshot(tx, userID, kind)
		if err != nil {
			return err
		}
		out.LedgerCount = snap.ledger
		out.ExtraInFlight = snap.extraInFlight
		out.ParallelInFlight = snap.parallel
		if quotaLimit > 0 && snap.ledger+snap.extraInFlight >= int64(quotaLimit) {
			out.Deny = ScanUsageDenyQuota
			return nil
		}
		if parallelCap > 0 && snap.parallel >= int64(parallelCap) {
			out.Deny = ScanUsageDenyParallel
			return nil
		}
		if err := r.RecordSuccessUsageInTx(tx, userID, scanID, kind); err != nil {
			return err
		}
		out.Reserved = true
		out.Deny = ScanUsageAllowed
		return nil
	})
	if err != nil {
		return ScanUsageReservation{}, err
	}
	return out, nil
}

func (r *scanUsageLedgerRepository) ReleaseSuccessUsageByScanID(scanID uuid.UUID) error {
	return r.db.Where("scan_id = ?", scanID).Delete(&domain.ScanUsageEventEntity{}).Error
}

func (r *scanUsageLedgerRepository) ReserveEnrichmentUsage(userID, enrichmentID uuid.UUID, quotaLimit int) (EnrichmentReservation, error) {
	if enrichmentID == uuid.Nil {
		return EnrichmentReservation{}, errors.New("enrichment id required")
	}
	var out EnrichmentReservation
	err := r.db.Transaction(func(tx *gorm.DB) error {
		// An order and an address scan of one user share one credit bucket, hence one lock.
		if err := lockUserKindQuota(tx, userID, domain.ScanUsageKindWallet); err != nil {
			return err
		}
		var existing int64
		if err := quotaStmt(tx).Model(&domain.ScanUsageEventEntity{}).
			Where("scan_id = ?", enrichmentID).
			Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			out.Outcome = EnrichmentDuplicate
			return nil
		}
		snap, err := loadScanQuotaSnapshot(tx, userID, domain.ScanUsageKindWallet)
		if err != nil {
			return err
		}
		out.Used = snap.ledger + snap.extraInFlight
		if quotaLimit > 0 && out.Used >= int64(quotaLimit) {
			out.Outcome = EnrichmentQuota
			return nil
		}
		res := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "scan_id"}}, DoNothing: true}).
			Create(&domain.ScanUsageEventEntity{
				UserID:     userID,
				ScanID:     enrichmentID,
				ScanKind:   domain.ScanUsageKindEnrichment,
				ConsumedAt: time.Now().UTC(),
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			out.Outcome = EnrichmentDuplicate
			return nil
		}
		out.Outcome = EnrichmentReserved
		return nil
	})
	if err != nil {
		return EnrichmentReservation{}, err
	}
	return out, nil
}

func (r *scanUsageLedgerRepository) CountWalletBucketUsage(userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.Model(&domain.ScanUsageEventEntity{}).
		Where("user_id = ? AND scan_kind IN ?", userID, walletBucketKinds).
		Count(&count).Error
	return count, err
}

// walletBucketKinds are the ledger kinds that draw on the wallet credit bucket.
var walletBucketKinds = []domain.ScanUsageKind{domain.ScanUsageKindWallet, domain.ScanUsageKindEnrichment}

func (r *scanUsageLedgerRepository) ListOpenScanReservations() ([]OpenScanReservation, error) {
	var rows []OpenScanReservation
	err := r.db.Raw(`
SELECT e.scan_id, e.user_id, e.scan_kind, e.consumed_at
FROM scan_usage_events e
WHERE e.scan_kind <> ?
AND NOT EXISTS (
  SELECT 1 FROM scan_results s
  WHERE s.id = e.scan_id AND s.deleted_at IS NULL AND s.status IN (?, ?, ?, ?)
)
AND NOT EXISTS (
  SELECT 1 FROM tls_scan_results t
  WHERE t.id = e.scan_id AND t.deleted_at IS NULL AND t.status IN (?, ?, ?, ?)
)`,
		domain.ScanUsageKindEnrichment,
		scan.StateSUCCESS, scan.StateFAILED, scan.StateTIMEOUT, scan.StateUNREACHABLE,
		scan.StateSUCCESS, scan.StateFAILED, scan.StateTIMEOUT, scan.StateUNREACHABLE,
	).Scan(&rows).Error
	return rows, err
}

type scanQuotaSnapshot struct {
	ledger        int64
	extraInFlight int64
	parallel      int64
}

func quotaStmt(tx *gorm.DB) *gorm.DB {
	return tx.Session(&gorm.Session{NewDB: true})
}

func loadScanQuotaSnapshot(tx *gorm.DB, userID uuid.UUID, kind domain.ScanUsageKind) (scanQuotaSnapshot, error) {
	var snap scanQuotaSnapshot
	// The wallet bucket also counts the credits of ordered enrichment families.
	ledgerKinds := []domain.ScanUsageKind{kind}
	if kind == domain.ScanUsageKindWallet {
		ledgerKinds = walletBucketKinds
	}
	if err := quotaStmt(tx).Model(&domain.ScanUsageEventEntity{}).
		Where("user_id = ? AND scan_kind IN ?", userID, ledgerKinds).
		Count(&snap.ledger).Error; err != nil {
		return snap, err
	}
	inFlight, err := countInFlight(tx, userID, kind)
	if err != nil {
		return snap, err
	}
	extra, err := countInFlightWithoutLedger(tx, userID, kind)
	if err != nil {
		return snap, err
	}
	open, err := countOpenReservations(tx, userID, kind)
	if err != nil {
		return snap, err
	}
	snap.extraInFlight = extra
	snap.parallel = inFlight + open
	return snap, nil
}

func countInFlight(tx *gorm.DB, userID uuid.UUID, kind domain.ScanUsageKind) (int64, error) {
	switch kind {
	case domain.ScanUsageKindWallet:
		var count int64
		err := quotaStmt(tx).Model(&domain.ScanResultEntity{}).
			Where("user_id = ? AND status IN ?", userID, scanUsageInFlightStatuses).
			Count(&count).Error
		return count, err
	case domain.ScanUsageKindEndpoint:
		var count int64
		err := quotaStmt(tx).Model(&domain.TLSScanResultEntity{}).
			Where("user_id = ? AND \"default\" = ? AND status IN ?", userID, false, scanUsageInFlightStatuses).
			Count(&count).Error
		return count, err
	default:
		return 0, errInvalidScanUsageKind
	}
}

func countInFlightWithoutLedger(tx *gorm.DB, userID uuid.UUID, kind domain.ScanUsageKind) (int64, error) {
	ledgerIDs := quotaStmt(tx).Model(&domain.ScanUsageEventEntity{}).
		Select("scan_id").
		Where("user_id = ? AND scan_kind = ?", userID, kind)
	switch kind {
	case domain.ScanUsageKindWallet:
		var count int64
		err := quotaStmt(tx).Model(&domain.ScanResultEntity{}).
			Where("user_id = ? AND status IN ?", userID, scanUsageInFlightStatuses).
			Where("id NOT IN (?)", ledgerIDs).
			Count(&count).Error
		return count, err
	case domain.ScanUsageKindEndpoint:
		var count int64
		err := quotaStmt(tx).Model(&domain.TLSScanResultEntity{}).
			Where("user_id = ? AND \"default\" = ? AND status IN ?", userID, false, scanUsageInFlightStatuses).
			Where("id NOT IN (?)", ledgerIDs).
			Count(&count).Error
		return count, err
	default:
		return 0, errInvalidScanUsageKind
	}
}

func countOpenReservations(tx *gorm.DB, userID uuid.UUID, kind domain.ScanUsageKind) (int64, error) {
	var presentIDs *gorm.DB
	switch kind {
	case domain.ScanUsageKindWallet:
		presentIDs = quotaStmt(tx).Unscoped().Model(&domain.ScanResultEntity{}).Select("id")
	case domain.ScanUsageKindEndpoint:
		presentIDs = quotaStmt(tx).Unscoped().Model(&domain.TLSScanResultEntity{}).Select("id")
	default:
		return 0, errInvalidScanUsageKind
	}
	var count int64
	err := quotaStmt(tx).Model(&domain.ScanUsageEventEntity{}).
		Where("user_id = ? AND scan_kind = ?", userID, kind).
		Where("scan_id NOT IN (?)", presentIDs).
		Count(&count).Error
	return count, err
}

var errInvalidScanUsageKind = errors.New("invalid scan usage kind")

func validateScanUsageKind(kind domain.ScanUsageKind) error {
	switch kind {
	case domain.ScanUsageKindWallet, domain.ScanUsageKindEndpoint:
		return nil
	default:
		return errInvalidScanUsageKind
	}
}

func lockUserKindQuota(tx *gorm.DB, userID uuid.UUID, kind domain.ScanUsageKind) error {
	switch tx.Name() {
	case "postgres":
		k1, k2 := userKindAdvisoryLockKey(userID, kind)
		return tx.Exec("SELECT pg_advisory_xact_lock(?, ?)", k1, k2).Error
	default:
		return nil
	}
}

// userKindAdvisoryLockKey returns two int4 keys for pg_advisory_xact_lock(int, int).
func userKindAdvisoryLockKey(userID uuid.UUID, kind domain.ScanUsageKind) (int32, int32) {
	k1 := uuidBytesToLockKeyInt32(userID[0:4])
	k2 := uuidBytesToLockKeyInt32(userID[4:8])
	var mix int32
	switch kind {
	case domain.ScanUsageKindWallet:
		mix = 1
	case domain.ScanUsageKindEndpoint:
		mix = 2
	default:
		mix = 3
	}
	return k1, k2 ^ mix
}

// uuidBytesToLockKeyInt32 folds four UUID bytes into a stable int32 without uint32 casts (gosec G115).
func uuidBytesToLockKeyInt32(b []byte) int32 {
	return int32(b[0])<<24 | int32(b[1])<<16 | int32(b[2])<<8 | int32(b[3])
}
