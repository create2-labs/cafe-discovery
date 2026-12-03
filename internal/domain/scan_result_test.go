package domain

import (
	"reflect"
	"testing"

	addressv1 "github.com/create2-labs/cafe-contracts/observation/address/v1"
)

func TestObservedChainIDs(t *testing.T) {
	t.Parallel()
	e := &ScanResultEntity{Chains: []addressv1.Chain{{ChainID: 137}, {ChainID: 1}, {ChainID: 10}}}
	if got, want := e.ObservedChainIDs(), []int64{1, 10, 137}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ObservedChainIDs = %v, want %v", got, want)
	}
	got := (&ScanResultEntity{}).ObservedChainIDs()
	if got == nil || len(got) != 0 {
		t.Fatalf("nil chains = %#v, want non-nil empty slice", got)
	}
}
