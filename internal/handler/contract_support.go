package handler

import "cafe-discovery/internal/persistence/scanread"

// NewDiscoveryHandlerForContractTest wires scan list/detail deps for internal/contract Option A tests.
func NewDiscoveryHandlerForContractTest(scanRead scanread.Store) *DiscoveryHandler {
	return &DiscoveryHandler{scanRead: scanRead}
}

// NewDiscoveryHandlerForContractTestFromRepo adapts a ScanResultRepository stub for contract tests.
func NewDiscoveryHandlerForContractTestFromRepo(repo scanResultReader) *DiscoveryHandler {
	return NewDiscoveryHandlerForContractTest(NewRepoScanReadStub(repo))
}
