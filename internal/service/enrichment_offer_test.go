package service

import (
	"reflect"
	"testing"

	"cafe-discovery/internal/domain"
	"cafe-discovery/pkg/scan"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	heartbeatv1 "github.com/create2-labs/cafe-contracts/discovery/scannerheartbeat/v1"
	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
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

type declaredChains map[int64]bool

func (d declaredChains) DeclaresFamily(chainID int64, _ enrichmentrequestv1.Family) bool {
	return d[chainID]
}

func offerScan(status string, accountType addressv1.AccountType, chains ...addressv1.Chain) *domain.ScanResultEntity {
	return &domain.ScanResultEntity{Status: status, AccountType: accountType, Chains: chains}
}

func contractChain(id int64) addressv1.Chain {
	return addressv1.Chain{ChainID: id, Qualification: addressv1.QualificationContract}
}

// CA5.1, CA3.7, CA5.4, CA5.5, CA5.9
func TestOrderableFamilies(t *testing.T) {
	t.Parallel()
	notDeployed := addressv1.Chain{ChainID: 10, Qualification: addressv1.QualificationNotDeployed}
	withDeployer := offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1))
	withDeployer.Enrichments = []domain.ScanEnrichment{{Family: "deployer", Status: "ERROR"}}
	deployer := func(chains ...int64) []OrderableFamily {
		return []OrderableFamily{{Family: enrichmentrequestv1.FamilyDeployer, Cost: 1, ChainIDs: chains}}
	}
	tests := []struct {
		name    string
		e       *domain.ScanResultEntity
		latest  bool
		sources FamilySources
		want    []OrderableFamily
	}{
		{"latest contract offers deployer on its contract chains", offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1), notDeployed), true, declaredChains{1: true}, deployer(1)},
		{"every contract chain is requested when only one is declared", offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1), contractChain(137)), true, declaredChains{137: true}, deployer(1, 137)},
		{"eoa offers nothing", offerScan(scan.StateSUCCESS, addressv1.AccountTypeEOA, addressv1.Chain{ChainID: 1, Qualification: addressv1.QualificationEOA}), true, declaredChains{1: true}, []OrderableFamily{}},
		{"blank offers nothing", offerScan(scan.StateSUCCESS, addressv1.AccountTypeBlank, addressv1.Chain{ChainID: 1, Qualification: addressv1.QualificationBlank}), true, declaredChains{1: true}, []OrderableFamily{}},
		{"not latest offers nothing", offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1)), false, declaredChains{1: true}, []OrderableFamily{}},
		{"failed scan offers nothing", offerScan(scan.StateFAILED, addressv1.AccountTypeContract, contractChain(1)), true, declaredChains{1: true}, []OrderableFamily{}},
		{"no declared chain offers nothing", offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1)), true, declaredChains{}, []OrderableFamily{}},
		{"already ordered family, error included, is not offered again", withDeployer, true, declaredChains{1: true}, []OrderableFamily{}},
		{"nil sources offers nothing", offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract, contractChain(1)), true, nil, []OrderableFamily{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := OrderableFamilies(tc.e, tc.latest, tc.sources)
			if got == nil {
				t.Fatal("offers = nil, want a non-nil list")
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("offers = %#v, want %#v", got, tc.want)
			}
		})
	}
}

// CA5.1: the chains of an order are the chains qualified with the family's account type, in e.Chains order.
func TestFamilyChainIDs(t *testing.T) {
	t.Parallel()
	e := offerScan(scan.StateSUCCESS, addressv1.AccountTypeContract,
		contractChain(137), addressv1.Chain{ChainID: 10, Qualification: addressv1.QualificationNotDeployed}, contractChain(1))
	if got, want := FamilyChainIDs(e, enrichmentrequestv1.FamilyDeployer), []int64{137, 1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("chains = %v, want %v", got, want)
	}
}
