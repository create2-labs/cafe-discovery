package domain

import "github.com/google/uuid"

// ScanEnrichment is one enrichment of a scan, as stored by cafe-persistence.
// Status is the stored value (PENDING, RUNNING, DONE, ERROR), never mapped.
type ScanEnrichment struct {
	EnrichmentID uuid.UUID
	Family       string
	Status       string
	Chains       []EnrichmentChain
	Error        string
}

// EnrichmentChain is the state of one chain of an enrichment. The JSON tags are
// the public shape of the scan detail.
type EnrichmentChain struct {
	ChainID         int64  `json:"chain_id"`
	Outcome         string `json:"outcome"` // pending | observed | not_observed | error
	Code            string `json:"code,omitempty"`
	TransactionHash string `json:"transaction_hash,omitempty"`
	Deployer        string `json:"deployer,omitempty"`
	CreationTxHash  string `json:"creation_tx_hash,omitempty"`
}
