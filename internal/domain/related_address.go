package domain

import addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"

// RelatedAddress is an address related to the scanned address on one chain.
// The JSON tags are the public shape of the scan detail.
type RelatedAddress struct {
	ChainID        int64                 `json:"chain_id"`
	Role           addressv1.RelatedRole `json:"role"`
	Address        string                `json:"address"`
	CreationTxHash string                `json:"creation_tx_hash,omitempty"`
}
