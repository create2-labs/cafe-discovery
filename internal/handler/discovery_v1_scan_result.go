package handler

import (
	"time"

	"cafe-discovery/internal/domain"
	"cafe-discovery/internal/service"

	"github.com/gofiber/fiber/v3"
)

// walletScanResultV1 presents the address qualification and the posture of a
// wallet scan; the lists are never null. offers are the orderable families of the scan; nil for
// a caller that carries none.
func walletScanResultV1(e *domain.ScanResultEntity, offers []service.OrderableFamily) fiber.Map {
	scannedAt := e.ObservedAt
	if scannedAt == nil {
		scannedAt = &e.UpdatedAt
	}
	out := fiber.Map{
		"target_address":       e.Address,
		"chain_ids":            e.ObservedChainIDs(),
		"chains":               nonNil(e.Chains),
		"unobserved_chain_ids": nonNil(e.UnobservedChainIDs),
		"related_addresses":    nonNil(e.RelatedAddresses),
		"anomalies":            nonNil(e.Anomalies),
		"enrichments":          enrichmentsV1(e.Enrichments),
		"orderable_families":   orderableFamiliesV1(offers),
		"current_pq_posture":   nistLevelToPQPosture(e.NISTLevel),
		"observations":         []any{},
		// UI parity (legacy address-keyed hydration; PR13a)
		"algorithm":           string(e.Algorithm),
		"nist_level":          int(e.NISTLevel),
		"risk_score":          e.RiskScore,
		"key_exposed":         e.KeyExposed,
		"public_key":          e.PublicKey,
		"transaction_hash":    e.TransactionHash,
		"exposed_network":     e.ExposedNetwork,
		"public_key_recovery": string(e.PublicKeyRecovery),
		"scanned_at":          formatTimeRFC3339Nano(scannedAt),
	}
	if e.AccountType != "" {
		out["account_type"] = string(e.AccountType)
	}
	if observedAt := formatTimeRFC3339Nano(e.ObservedAt); observedAt != "" {
		out["observed_at"] = observedAt
	}
	return out
}

// enrichmentsV1 presents the enrichments in row order. The status and the chain
// outcomes are the stored values, unchanged; error appears only when non-empty.
func enrichmentsV1(in []domain.ScanEnrichment) []fiber.Map {
	out := make([]fiber.Map, 0, len(in))
	for _, e := range in {
		item := fiber.Map{
			"enrichment_id": e.EnrichmentID.String(),
			"family":        e.Family,
			"status":        e.Status,
			"chains":        nonNil(e.Chains),
		}
		if e.Error != "" {
			item["error"] = e.Error
		}
		out = append(out, item)
	}
	return out
}

// nonNil returns s, or an empty slice when s is nil, so that it encodes as [].
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func tlsScanResultBodyV1(ent *domain.TLSScanResultEntity) fiber.Map {
	dto := ent.ToTLSScanResult()
	certSummary := tlsCertificateSummaryV1(dto.Certificate)
	cipher := ""
	kex := ""
	if len(dto.CipherSuites) > 0 {
		cipher = dto.CipherSuites[0].Name
		kex = dto.CipherSuites[0].KeyExchange
	}
	cipherSuites := dto.CipherSuites
	if cipherSuites == nil {
		cipherSuites = []domain.CipherSuiteInfo{}
	}
	supportedPQCs := dto.SupportedPQCs
	if supportedPQCs == nil {
		supportedPQCs = []string{}
	}
	recommendations := dto.Recommendations
	if recommendations == nil {
		recommendations = []string{}
	}
	nistLevels := dto.NISTLevels
	if nistLevels == nil {
		nistLevels = map[string]int{}
	}
	return fiber.Map{
		"endpoint":            dto.URL,
		"tls_version":         dto.ProtocolVersion,
		"cipher_suite":        cipher,
		"key_exchange":        kex,
		"certificate_summary": certSummary,
		"current_pq_posture":  nistLevelToPQPosture(dto.NISTLevel),
		"observations":        []any{},
		// UI parity (legacy URL-keyed hydration; PR13a)
		"url":              dto.URL,
		"host":             dto.Host,
		"port":             dto.Port,
		"protocol_version": dto.ProtocolVersion,
		"nist_level":       int(dto.NISTLevel),
		"risk_score":       dto.RiskScore,
		"pqc_risk":         dto.PQCRisk,
		"pqc_mode":         dto.PQCMode,
		"supported_pqc":    supportedPQCs,
		"recommendations":  recommendations,
		"scanned_at":       formatTimeRFC3339Nano(&dto.ScannedAt),
		"default":          dto.Default,
		"certificate":      dto.Certificate,
		"cipher_suites":    cipherSuites,
		"kex_algorithm":    dto.KexAlgorithm,
		"kex_pqc_ready":    dto.KexPQCReady,
		"pfs":              dto.PFS,
		"ocsp_stapled":     dto.OCSPStapled,
		"nist_levels":      nistLevels,
		"alpn":             dto.ALPN,
		"curve":            dto.Curve,
	}
}

func tlsCertificateSummaryV1(cert domain.CertificateInfo) fiber.Map {
	return fiber.Map{
		"subject":             cert.Subject,
		"issuer":              cert.Issuer,
		"signature_algorithm": cert.SignatureAlgorithm,
		"not_after":           formatTimeRFC3339Nano(&cert.NotAfter),
	}
}

func formatTimeRFC3339Nano(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

// orderableFamiliesV1 presents the offers; the list is never null.
func orderableFamiliesV1(offers []service.OrderableFamily) []fiber.Map {
	out := make([]fiber.Map, 0, len(offers))
	for _, o := range offers {
		out = append(out, fiber.Map{"family": string(o.Family), "cost": o.Cost, "chain_ids": o.ChainIDs})
	}
	return out
}
