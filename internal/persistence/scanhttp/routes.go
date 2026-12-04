// Package scanhttp implements the Discovery HTTP client for cafe-persistence internal/scan/v1 (PERS-D6a-read / D6a-delete / D6a-pending).
package scanhttp

// Route constants mirror cafe-persistence/internal/scanroutes (openapi/internal/scan/v1.yaml).
const (
	V1Base           = "/internal/scan/v1"
	PendingWallet    = "/pending/wallet"
	PendingTLS       = "/pending/tls"
	PendingByScanID  = "/pending/{scan_id}"
	WalletScans      = "/wallets/scans"
	WalletScanByID   = "/wallets/scans/{scan_id}"
	TLSScans         = "/tls/scans"
	TLSScansDefaults = "/tls/scans/defaults"
	TLSScanByID      = "/tls/scans/{scan_id}"

	// WalletScanTransition is POST /internal/scan/v1/wallets/scans/{scan_id}/transition.
	WalletScanTransition = "/wallets/scans/{scan_id}/transition"

	// WalletScanEnrichmentTransition is POST /internal/scan/v1/wallets/scans/{scan_id}/enrichments/{enrichment_id}/transition.
	WalletScanEnrichmentTransition = "/wallets/scans/{scan_id}/enrichments/{enrichment_id}/transition"

	// Enrichments is GET /internal/scan/v1/enrichments, the open-enrichment list.
	Enrichments = "/enrichments"
)

const (
	headerAuthorization = "Authorization"
	headerUserID        = "X-User-Id"
	headerTenantID      = "X-Tenant-Id"
)
