package scanread

import (
	"errors"
	"strings"
	"time"

	"cafe-discovery/internal/domain"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
	"github.com/google/uuid"
)

// WalletScanRowWire mirrors cafe-persistence internal scan v1 wallet row JSON.
type WalletScanRowWire struct {
	ID                 string               `json:"id"`
	UserID             string               `json:"user_id"`
	Address            string               `json:"address"`
	AccountType        string               `json:"account_type"`
	ObservedAt         string               `json:"observed_at"`
	Chains             []addressv1.Chain    `json:"chains"`
	UnobservedChainIDs []int64              `json:"unobserved_chain_ids"`
	Anomalies          []addressv1.Anomaly  `json:"anomalies"`
	RelatedAddresses   []RelatedAddressWire `json:"related_addresses"`
	Enrichments        []EnrichmentWire     `json:"enrichments"`
	Algorithm          string               `json:"algorithm"`
	NISTLevel          int                  `json:"nist_level"`
	KeyExposed         bool                 `json:"key_exposed"`
	PublicKey          string               `json:"public_key"`
	TransactionHash    string               `json:"transaction_hash"`
	ExposedNetwork     string               `json:"exposed_network"`
	PublicKeyRecovery  string               `json:"public_key_recovery"`
	RiskScore          float64              `json:"risk_score"`
	Status             string               `json:"status"`
	Error              string               `json:"error"`
	CreatedAt          string               `json:"created_at"`
	UpdatedAt          string               `json:"updated_at"`
}

// RelatedAddressWire is one item of related_addresses in a wallet row.
type RelatedAddressWire struct {
	ChainID        int64  `json:"chain_id"`
	Role           string `json:"role"`
	Address        string `json:"address"`
	CreationTxHash string `json:"creation_tx_hash"`
}

// EnrichmentWire is one item of enrichments in a wallet row (by-id route only).
type EnrichmentWire struct {
	EnrichmentID string                `json:"enrichment_id"`
	Family       string                `json:"family"`
	Status       string                `json:"status"`
	Chains       []EnrichmentChainWire `json:"chains"`
	Error        string                `json:"error"`
}

// EnrichmentChainWire is one chain of an enrichment in a wallet row.
type EnrichmentChainWire struct {
	ChainID         int64  `json:"chain_id"`
	Outcome         string `json:"outcome"`
	Code            string `json:"code"`
	TransactionHash string `json:"transaction_hash"`
	Deployer        string `json:"deployer"`
	CreationTxHash  string `json:"creation_tx_hash"`
}

// TLSScanRowWire mirrors cafe-persistence internal scan v1 TLS row JSON.
type TLSScanRowWire struct {
	ID              string  `json:"id"`
	UserID          string  `json:"user_id"`
	URL             string  `json:"url"`
	Host            string  `json:"host"`
	Port            int     `json:"port"`
	ProtocolVersion string  `json:"protocol_version"`
	NISTLevel       int     `json:"nist_level"`
	RiskScore       float64 `json:"risk_score"`
	PQCRisk         string  `json:"pqc_risk"`
	KexAlgorithm    string  `json:"kex_algorithm"`
	KexPQCReady     bool    `json:"kex_pqc_ready"`
	PQCMode         string  `json:"pqc_mode"`
	PFS             bool    `json:"pfs"`
	ALPN            string  `json:"alpn"`
	OCSPStapled     bool    `json:"ocsp_stapled"`
	Curve           string  `json:"curve"`
	Certificate     string  `json:"certificate"`
	CipherSuites    string  `json:"cipher_suites"`
	SupportedPQCs   string  `json:"supported_pqcs"`
	Recommendations string  `json:"recommendations"`
	NISTLevels      string  `json:"nist_levels"`
	Default         bool    `json:"default"`
	Status          string  `json:"status"`
	Error           string  `json:"error"`
	CreatedAt       string  `json:"created_at"`
	UpdatedAt       string  `json:"updated_at"`
}

// ListWalletScansWire is the list envelope from GET /internal/scan/v1/wallets/scans.
type ListWalletScansWire struct {
	Items  []WalletScanRowWire `json:"items"`
	Total  int64               `json:"total"`
	Limit  int                 `json:"limit"`
	Offset int                 `json:"offset"`
}

// ListTLSScansWire is the list envelope from GET /internal/scan/v1/tls/scans.
type ListTLSScansWire struct {
	Items  []TLSScanRowWire `json:"items"`
	Total  int64            `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

// ListTLSDefaultsWire is the list envelope from GET /internal/scan/v1/tls/scans/defaults.
type ListTLSDefaultsWire struct {
	Items  []TLSScanRowWire `json:"items"`
	Total  int64            `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

// WalletRowToEntity maps a persistence wallet row to a Discovery domain entity.
// A row it cannot map is a Persistence defect; the error names the field only.
func WalletRowToEntity(w WalletScanRowWire) (*domain.ScanResultEntity, error) {
	id, err := uuid.Parse(strings.TrimSpace(w.ID))
	if err != nil {
		return nil, err
	}
	userID, err := uuid.Parse(strings.TrimSpace(w.UserID))
	if err != nil {
		return nil, err
	}
	createdAt, err := parseTime(w.CreatedAt)
	if err != nil {
		return nil, err
	}
	updatedAt, err := parseTime(w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	accountType := addressv1.AccountType(w.AccountType)
	if accountType != "" && !accountType.IsValid() {
		return nil, errors.New("wallet scan row: account_type")
	}
	observedAt, err := optionalTime(w.ObservedAt)
	if err != nil {
		return nil, errors.New("wallet scan row: observed_at")
	}
	related := make([]domain.RelatedAddress, 0, len(w.RelatedAddresses))
	for _, r := range w.RelatedAddresses {
		related = append(related, domain.RelatedAddress{
			ChainID:        r.ChainID,
			Role:           addressv1.RelatedRole(r.Role),
			Address:        r.Address,
			CreationTxHash: r.CreationTxHash,
		})
	}
	enrichments, err := enrichmentsToDomain(w.Enrichments)
	if err != nil {
		return nil, err
	}
	return &domain.ScanResultEntity{
		ID:                 id,
		UserID:             userID,
		Address:            w.Address,
		Algorithm:          domain.Algorithm(w.Algorithm),
		NISTLevel:          domain.NISTLevel(w.NISTLevel),
		KeyExposed:         w.KeyExposed,
		PublicKey:          w.PublicKey,
		TransactionHash:    w.TransactionHash,
		ExposedNetwork:     w.ExposedNetwork,
		PublicKeyRecovery:  domain.PublicKeyRecovery(w.PublicKeyRecovery),
		RiskScore:          w.RiskScore,
		Status:             w.Status,
		Error:              w.Error,
		CreatedAt:          createdAt,
		UpdatedAt:          updatedAt,
		AccountType:        accountType,
		ObservedAt:         observedAt,
		Chains:             nonNil(w.Chains),
		UnobservedChainIDs: nonNil(w.UnobservedChainIDs),
		Anomalies:          nonNil(w.Anomalies),
		RelatedAddresses:   related,
		Enrichments:        enrichments,
	}, nil
}

var errEnrichments = errors.New("wallet scan row: enrichments")

// enrichmentsToDomain maps the enrichments of a row in row order. A value
// outside the stored vocabulary is a Persistence defect.
func enrichmentsToDomain(in []EnrichmentWire) ([]domain.ScanEnrichment, error) {
	out := make([]domain.ScanEnrichment, 0, len(in))
	for _, e := range in {
		id, err := uuid.Parse(strings.TrimSpace(e.EnrichmentID))
		if err != nil || !enrichmentrequestv1.Family(e.Family).IsValid() || !validEnrichmentStatus(e.Status) {
			return nil, errEnrichments
		}
		chains := make([]domain.EnrichmentChain, 0, len(e.Chains))
		for _, c := range e.Chains {
			if !validChainOutcome(c.Outcome) {
				return nil, errEnrichments
			}
			chains = append(chains, domain.EnrichmentChain(c))
		}
		out = append(out, domain.ScanEnrichment{
			EnrichmentID: id,
			Family:       e.Family,
			Status:       e.Status,
			Chains:       chains,
			Error:        e.Error,
		})
	}
	return out, nil
}

func validEnrichmentStatus(s string) bool {
	switch s {
	case "PENDING", "RUNNING", "DONE", "ERROR":
		return true
	}
	return false
}

func validChainOutcome(s string) bool {
	switch s {
	case "pending", "observed", "not_observed", "error":
		return true
	}
	return false
}

// nonNil returns an empty non-nil slice for a nil one, so that every encoder writes [].
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// TLSRowToEntity maps a persistence TLS row to a Discovery domain entity.
func TLSRowToEntity(w TLSScanRowWire) (*domain.TLSScanResultEntity, error) {
	id, err := uuid.Parse(strings.TrimSpace(w.ID))
	if err != nil {
		return nil, err
	}
	createdAt, err := parseTime(w.CreatedAt)
	if err != nil {
		return nil, err
	}
	updatedAt, err := parseTime(w.UpdatedAt)
	if err != nil {
		return nil, err
	}
	ent := &domain.TLSScanResultEntity{
		ID:              id,
		URL:             w.URL,
		Host:            w.Host,
		Port:            w.Port,
		ProtocolVersion: w.ProtocolVersion,
		NISTLevel:       domain.NISTLevel(w.NISTLevel),
		RiskScore:       w.RiskScore,
		PQCRisk:         w.PQCRisk,
		KexAlgorithm:    w.KexAlgorithm,
		KexPQCReady:     w.KexPQCReady,
		PQCMode:         w.PQCMode,
		PFS:             w.PFS,
		ALPN:            w.ALPN,
		OCSPStapled:     w.OCSPStapled,
		Curve:           w.Curve,
		Certificate:     w.Certificate,
		CipherSuites:    w.CipherSuites,
		SupportedPQCs:   w.SupportedPQCs,
		Recommendations: w.Recommendations,
		NISTLevels:      w.NISTLevels,
		Default:         w.Default,
		Status:          w.Status,
		Error:           w.Error,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
	if uid := strings.TrimSpace(w.UserID); uid != "" {
		parsed, perr := uuid.Parse(uid)
		if perr != nil {
			return nil, perr
		}
		ent.UserID = &parsed
	}
	return ent, nil
}

// optionalTime maps an empty value to nil and parses any other.
func optionalTime(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	t, err := parseTime(value)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func parseTime(value string) (time.Time, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339Nano, value); err == nil {
		return t.UTC(), nil
	}
	t, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, err
	}
	return t.UTC(), nil
}
