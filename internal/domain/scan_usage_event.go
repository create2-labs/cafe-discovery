package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ScanUsageKind identifies which plan quota bucket a ledger event consumes.
// Values match plan limit keys (wallet / endpoint), not NATS scan KindTLS ("tls").
type ScanUsageKind string

const (
	ScanUsageKindWallet   ScanUsageKind = "wallet"
	ScanUsageKindEndpoint ScanUsageKind = "endpoint"
	// ScanUsageKindEnrichment marks the credit of an ordered enrichment family.
	// It shares the wallet bucket and is handled only by the enrichment methods.
	ScanUsageKindEnrichment ScanUsageKind = "enrichment"
)

// ScanUsageEventEntity is a ledger row for plan quota (IMM-6b P1).
// One row per accepted scan_id. Discovery inserts it when the scan is accepted.
// The row is removed when publication fails or the scan ends without a result.
type ScanUsageEventEntity struct {
	ID         uuid.UUID     `gorm:"type:char(36);primary_key" json:"id"`
	UserID     uuid.UUID     `gorm:"type:char(36);not null" json:"user_id"`
	ScanID     uuid.UUID     `gorm:"type:char(36);not null;uniqueIndex" json:"scan_id"`
	ScanKind   ScanUsageKind `gorm:"type:varchar(20);not null" json:"scan_kind"`
	ConsumedAt time.Time     `gorm:"not null" json:"consumed_at"`
}

func (ScanUsageEventEntity) TableName() string {
	return "scan_usage_events"
}

func (e *ScanUsageEventEntity) BeforeCreate(tx *gorm.DB) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	return nil
}
