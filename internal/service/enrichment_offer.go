package service

import (
	"slices"
	"strings"

	"cafe-discovery/internal/domain"
	"cafe-discovery/pkg/scan"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
)

// enrichmentFamilyCost is the credits one ordered family costs, whatever the number of chains.
const enrichmentFamilyCost = 1

// FamilySources tells whether a chain declares a source for an ordered family.
// *config.ChainConfig implements it.
type FamilySources interface {
	DeclaresFamily(chainID int64, family enrichmentrequestv1.Family) bool
}

// OrderableFamily is one family the user can order on a scan.
type OrderableFamily struct {
	Family   enrichmentrequestv1.Family
	Cost     int
	ChainIDs []int64
}

// EnrichmentPresenceKind returns the scanner presence kind of the worker of family:
// "enrichment." followed by the family.
func EnrichmentPresenceKind(family enrichmentrequestv1.Family) string {
	return "enrichment." + string(family)
}

// orderedFamilyRule is the rule of one ordered family: the account type it applies to, which is
// also the qualification of the chains it reads.
type orderedFamilyRule struct {
	family      enrichmentrequestv1.Family
	accountType addressv1.AccountType
	chain       addressv1.Qualification
}

// orderedFamilies holds one rule per ordered family, in offer order.
var orderedFamilies = []orderedFamilyRule{
	{enrichmentrequestv1.FamilyDeployer, addressv1.AccountTypeContract, addressv1.QualificationContract},
}

// FamilyChainIDs returns the chains of e.Chains whose qualification is the family's, in
// e.Chains order. They are the chains an order requests and records.
func FamilyChainIDs(e *domain.ScanResultEntity, family enrichmentrequestv1.Family) []int64 {
	for _, r := range orderedFamilies {
		if r.family == family {
			return familyChainIDs(e, r)
		}
	}
	return nil
}

func familyChainIDs(e *domain.ScanResultEntity, r orderedFamilyRule) []int64 {
	var ids []int64
	for _, c := range e.Chains {
		if c.Qualification == r.chain {
			ids = append(ids, c.ChainID)
		}
	}
	return ids
}

// OrderableFamilies returns the families offered on e, a non-nil list that is empty unless
// e completed with a result and is the latest scan of its address. A family is offered when
// the account type matches, a chain it reads is declared by sources, and e holds no
// enrichment of that family, whatever its status.
func OrderableFamilies(e *domain.ScanResultEntity, latest bool, sources FamilySources) []OrderableFamily {
	out := []OrderableFamily{}
	if e == nil || sources == nil || !latest || !strings.EqualFold(strings.TrimSpace(e.Status), scan.StateSUCCESS) {
		return out
	}
	for _, r := range orderedFamilies {
		if e.AccountType != r.accountType || hasEnrichmentOfFamily(e, r.family) {
			continue
		}
		ids := familyChainIDs(e, r)
		if !slices.ContainsFunc(ids, func(id int64) bool { return sources.DeclaresFamily(id, r.family) }) {
			continue
		}
		out = append(out, OrderableFamily{Family: r.family, Cost: enrichmentFamilyCost, ChainIDs: ids})
	}
	return out
}

func hasEnrichmentOfFamily(e *domain.ScanResultEntity, family enrichmentrequestv1.Family) bool {
	return slices.ContainsFunc(e.Enrichments, func(en domain.ScanEnrichment) bool {
		return en.Family == string(family)
	})
}
