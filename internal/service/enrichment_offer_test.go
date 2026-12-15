package service

import (
	"testing"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	heartbeatv1 "github.com/create2-labs/cafe-contracts/discovery/scannerheartbeat/v1"
)

// CA5.9
func TestEnrichmentPresenceKind(t *testing.T) {
	if got := EnrichmentPresenceKind(enrichmentrequestv1.FamilyDeployer); got != heartbeatv1.KindEnrichmentDeployer {
		t.Fatalf("got %q, want %q", got, heartbeatv1.KindEnrichmentDeployer)
	}
	if got := EnrichmentPresenceKind(enrichmentrequestv1.FamilyHistory); got != "enrichment.history" {
		t.Fatalf("got %q, want enrichment.history", got)
	}
}
