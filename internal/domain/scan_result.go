package domain

import (
	"slices"
	"time"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ScanResultEntity represents a scan result stored in the database
type ScanResultEntity struct {
	ID                uuid.UUID         `gorm:"type:char(36);primary_key" json:"id"`
	UserID            uuid.UUID         `gorm:"type:char(36);not null;index" json:"user_id"`
	Address           string            `gorm:"not null;index" json:"address"`
	Algorithm         Algorithm         `gorm:"type:varchar(50);not null" json:"algorithm"`
	NISTLevel         NISTLevel         `gorm:"not null" json:"nist_level"`
	KeyExposed        bool              `gorm:"not null" json:"key_exposed"`
	PublicKey         string            `gorm:"type:text" json:"public_key,omitempty"`              // Recovered public key
	TransactionHash   string            `gorm:"type:varchar(66)" json:"transaction_hash,omitempty"` // Hash of transaction that exposed the key
	ExposedNetwork    string            `gorm:"type:varchar(50)" json:"exposed_network,omitempty"`  // Network where key was exposed
	PublicKeyRecovery PublicKeyRecovery `gorm:"type:varchar(20);not null;default:''" json:"public_key_recovery"`
	RiskScore         float64           `gorm:"not null" json:"risk_score"`
	Status            string            `gorm:"type:varchar(20);index" json:"status"` // empty/PENDING until scan.started (RUNNING); then SUCCESS, FAILED, TIMEOUT, UNREACHABLE
	Error             string            `gorm:"type:text" json:"error,omitempty"`     // Error message when status is FAILED
	CreatedAt         time.Time         `json:"created_at"`
	UpdatedAt         time.Time         `json:"updated_at"`
	DeletedAt         gorm.DeletedAt    `gorm:"index" json:"-"`

	// Qualification read from cafe-persistence (internal scan v1 row); not local columns.
	AccountType        addressv1.AccountType `gorm:"-" json:"-"`
	ObservedAt         *time.Time            `gorm:"-" json:"-"`
	Chains             []addressv1.Chain     `gorm:"-" json:"-"`
	UnobservedChainIDs []int64               `gorm:"-" json:"-"`
	Anomalies          []addressv1.Anomaly   `gorm:"-" json:"-"`
	RelatedAddresses   []RelatedAddress      `gorm:"-" json:"-"`
	Enrichments        []ScanEnrichment      `gorm:"-" json:"-"`
}

// TableName specifies the table name for GORM
func (ScanResultEntity) TableName() string {
	return "scan_results"
}

// BeforeCreate hook to generate UUID before creating a scan result
func (s *ScanResultEntity) BeforeCreate(tx *gorm.DB) error {
	if s.ID == uuid.Nil {
		s.ID = uuid.New()
	}
	return nil
}

// ObservedChainIDs returns the chain_id of every entry of Chains, unique and
// ascending, in a new non-nil slice. It is the set published by wallet.observed.
func (s *ScanResultEntity) ObservedChainIDs() []int64 {
	ids := make([]int64, 0, len(s.Chains))
	for _, c := range s.Chains {
		ids = append(ids, c.ChainID)
	}
	slices.Sort(ids)
	return slices.Compact(ids)
}
