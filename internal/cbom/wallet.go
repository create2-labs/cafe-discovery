package cbom

import (
	"time"

	"cafe-discovery/internal/domain"
)

// Wallet builds the wallet CBOM JSON envelope from a scan result entity (W6, on-demand).
// address is the display key (typically canonical lowercase); when empty, e.Address is used.
// The caller serves an eoa only; Wallet does not read e.AccountType.
func Wallet(e *domain.ScanResultEntity, address string) map[string]any {
	if e == nil {
		return nil
	}
	if address == "" {
		address = e.Address
	}

	qv := quantumVulnerable(e.Algorithm, e.NISTLevel)
	component := map[string]any{
		"type":               "cryptographic-primitive",
		"name":               e.Algorithm,
		"nist_level":         e.NISTLevel,
		"quantum_vulnerable": qv,
		"key_exposed":        e.KeyExposed,
		"assetType":          "related-crypto-material",
		"state":              "active",
	}
	if qv {
		component["customStates"] = []map[string]any{{
			"name":        "quantum-vulnerable",
			"description": "Key relies on cryptographic algorithms considered vulnerable to future cryptographic quantum attacks",
		}}
	}

	timestamp := time.Now().UTC().Format(time.RFC3339)
	scannedAt := ""
	if e.ObservedAt != nil {
		timestamp = e.ObservedAt.UTC().Format(time.RFC3339)
		scannedAt = e.ObservedAt.UTC().Format(time.RFC3339Nano)
	}

	related := e.RelatedAddresses
	if related == nil {
		related = []domain.RelatedAddress{}
	}
	return map[string]any{
		"address":             address,
		"account_type":        string(e.AccountType),
		"algorithm":           e.Algorithm,
		"nist_level":          e.NISTLevel,
		"key_exposed":         e.KeyExposed,
		"risk_score":          e.RiskScore,
		"public_key":          e.PublicKey,
		"transaction_hash":    e.TransactionHash,
		"exposed_network":     e.ExposedNetwork,
		"public_key_recovery": string(e.PublicKeyRecovery),
		"chain_ids":           e.ObservedChainIDs(),
		"related_addresses":   related,
		"scanned_at":          scannedAt,
		"cbom": map[string]any{
			"bomFormat":   "CycloneDX",
			"specVersion": "1.7",
			"version":     1,
			"metadata": map[string]any{
				"timestamp": timestamp,
			},
			"type":       "wallet",
			"components": []map[string]any{component},
		},
	}
}

// quantumVulnerable is false when the observation has no algorithm.
// NIST level 0 compares as <= 1, so the level alone must not mark an empty algorithm.
func quantumVulnerable(algorithm domain.Algorithm, level domain.NISTLevel) bool {
	return algorithm != "" && level <= domain.NISTLevel1
}
