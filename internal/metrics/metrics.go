package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

// ScanMetrics holds all Prometheus metrics for scan operations
type ScanMetrics struct {
	// Wallet scan metrics
	WalletScansTotal       *prometheus.CounterVec
	WalletScanDuration     *prometheus.HistogramVec
	WalletScanSuccessTotal *prometheus.CounterVec
	WalletScanErrorTotal   *prometheus.CounterVec

	// TLS scan metrics
	TLSScansTotal       *prometheus.CounterVec
	TLSScanDuration     *prometheus.HistogramVec
	TLSScanSuccessTotal *prometheus.CounterVec
	TLSScanErrorTotal   *prometheus.CounterVec

	// Scan authorization metrics (AUTH-05)
	// Low-cardinality counter for the internal scan-authorization endpoint.
	// Labels are intentionally restricted to outcome, reason_code, and route
	// pattern; user_id, tenant_id, scan_id, and request_id MUST NOT be added.
	ScanAuthzDecisionsTotal *prometheus.CounterVec

	// WalletLifecycleTotal counts wallet lifecycle signals that terminate or defer a delivery.
	// The only label is reason: metadata, invalid, rejected, retryable, transport, or projection.
	// scan_id, user_id, and address MUST NOT be added.
	WalletLifecycleTotal *prometheus.CounterVec

	// EnrichmentTransitionsTotal counts enrichment transitions posted by Discovery.
	// Labels are source (trigger, lifecycle, abandon, order) and outcome; no identifier label.
	EnrichmentTransitionsTotal *prometheus.CounterVec

	// EnrichmentOrdersTotal counts enrichment family orders by family and outcome.
	// No identifier label.
	EnrichmentOrdersTotal *prometheus.CounterVec
}

var (
	// Default instance - initialized on first use
	defaultMetrics *ScanMetrics
)

// Init initializes the default metrics instance
// This should be called once during application startup
func Init() *ScanMetrics {
	if defaultMetrics != nil {
		return defaultMetrics
	}

	defaultMetrics = &ScanMetrics{
		// Wallet scan metrics
		WalletScansTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_wallet_scans_total",
				Help: "Total number of wallet scans performed",
			},
			[]string{"scan_type"}, // scan_type: wallet
		),
		WalletScanDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cafe_discovery_wallet_scan_duration_seconds",
				Help:    "Duration of wallet scans in seconds",
				Buckets: prometheus.DefBuckets, // Default buckets: .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
			},
			[]string{"scan_type"}, // scan_type: wallet
		),
		WalletScanSuccessTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_wallet_scan_success_total",
				Help: "Total number of successful wallet scans",
			},
			[]string{"scan_type", "result"}, // scan_type: wallet, result: success
		),
		WalletScanErrorTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_wallet_scan_error_total",
				Help: "Total number of failed wallet scans",
			},
			[]string{"scan_type", "result"}, // scan_type: wallet, result: failure
		),

		// TLS scan metrics
		TLSScansTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_tls_scans_total",
				Help: "Total number of TLS scans performed",
			},
			[]string{"scan_type"}, // scan_type: tls
		),
		TLSScanDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "cafe_discovery_tls_scan_duration_seconds",
				Help:    "Duration of TLS scans in seconds",
				Buckets: prometheus.DefBuckets, // Default buckets: .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
			},
			[]string{"scan_type"}, // scan_type: tls
		),
		TLSScanSuccessTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_tls_scan_success_total",
				Help: "Total number of successful TLS scans",
			},
			[]string{"scan_type", "result"}, // scan_type: tls, result: success
		),
		TLSScanErrorTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_tls_scan_error_total",
				Help: "Total number of failed TLS scans",
			},
			[]string{"scan_type", "result"}, // scan_type: tls, result: failure
		),

		ScanAuthzDecisionsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "discovery_scan_authz_decisions_total",
				Help: "Total number of scan authorization decisions evaluated by the AUTH-05 internal endpoint",
			},
			[]string{"outcome", "reason_code", "route"},
		),
		WalletLifecycleTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_wallet_lifecycle_total",
				Help: "Wallet lifecycle deliveries terminated or deferred, by reason",
			},
			[]string{"reason"},
		),
		EnrichmentTransitionsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_enrichment_transitions_total",
				Help: "Enrichment transitions posted by Discovery, by source and outcome",
			},
			[]string{"source", "outcome"},
		),
		EnrichmentOrdersTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "cafe_discovery_enrichment_orders_total",
				Help: "Enrichment family orders by family and outcome",
			},
			[]string{"family", "outcome"},
		),
	}

	registerCollectors(
		defaultMetrics.WalletScansTotal,
		defaultMetrics.WalletScanDuration,
		defaultMetrics.WalletScanSuccessTotal,
		defaultMetrics.WalletScanErrorTotal,
		defaultMetrics.TLSScansTotal,
		defaultMetrics.TLSScanDuration,
		defaultMetrics.TLSScanSuccessTotal,
		defaultMetrics.TLSScanErrorTotal,
		defaultMetrics.ScanAuthzDecisionsTotal,
		defaultMetrics.WalletLifecycleTotal,
		defaultMetrics.EnrichmentTransitionsTotal,
		defaultMetrics.EnrichmentOrdersTotal,
	)

	initHTTPMetrics()
	return defaultMetrics
}

// RecordWalletLifecycle counts one wallet lifecycle signal.
// reason is a low-cardinality label: metadata, invalid, rejected, retryable, transport, or projection.
func (m *ScanMetrics) RecordWalletLifecycle(reason string) {
	if m == nil || m.WalletLifecycleTotal == nil {
		return
	}
	m.WalletLifecycleTotal.WithLabelValues(reason).Inc()
}

// RecordEnrichmentTransition counts one enrichment transition posted by Discovery.
// source is trigger, lifecycle, or abandon; outcome is a Persistence outcome, or
// transport, invalid, metadata, or publish_failed.
func (m *ScanMetrics) RecordEnrichmentTransition(source, outcome string) {
	if m == nil || m.EnrichmentTransitionsTotal == nil {
		return
	}
	m.EnrichmentTransitionsTotal.WithLabelValues(source, outcome).Inc()
}

// RecordEnrichmentOrder counts one enrichment family order. outcome is ordered,
// already_ordered, not_orderable, not_offered, worker_unavailable, limit_reached,
// record_failed, or publish_failed.
func (m *ScanMetrics) RecordEnrichmentOrder(family, outcome string) {
	if m == nil || m.EnrichmentOrdersTotal == nil {
		return
	}
	m.EnrichmentOrdersTotal.WithLabelValues(family, outcome).Inc()
}

// RecordScanAuthzDecision records a single scan-authorization decision.
// outcome must be one of "allowed", "denied", "malformed", or "unavailable".
// route is the static route pattern (e.g. "/internal/authz/scans/:scanId/can-read").
func (m *ScanMetrics) RecordScanAuthzDecision(outcome, reasonCode, route string) {
	if m == nil || m.ScanAuthzDecisionsTotal == nil {
		return
	}
	m.ScanAuthzDecisionsTotal.WithLabelValues(outcome, reasonCode, route).Inc()
}

// Get returns the default metrics instance, initializing it if necessary
func Get() *ScanMetrics {
	if defaultMetrics == nil {
		return Init()
	}
	return defaultMetrics
}
