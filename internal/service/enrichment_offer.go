package service

import (
	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
)

// EnrichmentPresenceKind returns the scanner presence kind of the worker of family:
// "enrichment." followed by the family.
func EnrichmentPresenceKind(family enrichmentrequestv1.Family) string {
	return "enrichment." + string(family)
}
