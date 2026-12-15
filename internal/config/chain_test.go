package config

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
)

func TestChainConfig_Validate_ok(t *testing.T) {
	t.Parallel()
	c := &ChainConfig{
		Blockchains: []Blockchain{
			{Name: "ethereum-mainnet", ChainID: 1},
			{Name: "base", ChainID: 8453},
		},
	}
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestChainConfig_Validate_empty(t *testing.T) {
	t.Parallel()
	const want = "blockchains: at least one chain is required"
	tests := []struct {
		name string
		cfg  *ChainConfig
	}{
		{"absent", &ChainConfig{}},
		{"empty", &ChainConfig{Blockchains: []Blockchain{}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.cfg.Validate()
			if err == nil || err.Error() != want {
				t.Fatalf("got %v, want %q", err, want)
			}
		})
	}
}

// CA2.5: the chain set is the configured set, in configuration order.
func TestChainConfig_ChainIDs(t *testing.T) {
	t.Parallel()
	c := &ChainConfig{
		Blockchains: []Blockchain{
			{Name: "a", ChainID: 10},
			{Name: "b", ChainID: 1},
			{Name: "c", ChainID: 137},
		},
	}
	got := c.ChainIDs()
	want := []int64{10, 1, 137}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
}

func TestChainConfig_Validate_duplicateName(t *testing.T) {
	t.Parallel()
	c := &ChainConfig{
		Blockchains: []Blockchain{
			{Name: "base", ChainID: 1},
			{Name: "base", ChainID: 2},
		},
	}
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), `duplicate name`) {
		t.Fatalf("got %v", err)
	}
}

func TestChainConfig_Validate_duplicateChainID(t *testing.T) {
	t.Parallel()
	c := &ChainConfig{
		Blockchains: []Blockchain{
			{Name: "net-a", ChainID: 1},
			{Name: "net-b", ChainID: 1},
		},
	}
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), `duplicate chain_id`) {
		t.Fatalf("got %v", err)
	}
}

func TestChainConfig_Validate_badChainID(t *testing.T) {
	t.Parallel()
	c := &ChainConfig{
		Blockchains: []Blockchain{
			{Name: "x", ChainID: 0},
		},
	}
	err := c.Validate()
	if err == nil || !strings.Contains(err.Error(), `chain_id`) {
		t.Fatalf("got %v", err)
	}
}

func TestLoadChainConfig_repoConfigYAML(t *testing.T) {
	t.Parallel()
	_, thisFile, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("unable to resolve test file path")
	}
	repoRoot := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", ".."))
	cfgPath := filepath.Join(repoRoot, "config.yaml")
	if _, err := os.Stat(cfgPath); err != nil {
		cfgPath = filepath.Join(repoRoot, "config.local-example.yaml")
	}

	cfg, err := LoadChainConfig(cfgPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Blockchains) < 1 {
		t.Fatal("expected blockchains in config.yaml")
	}
	if !slices.Contains(cfg.ChainIDs(), 1) {
		t.Fatalf("unexpected chain ids: %#v", cfg.ChainIDs())
	}
}

func TestLoadChainConfigIgnoresUnreadKeys(t *testing.T) {
	t.Parallel()
	const doc = `blockchains:
  - name: base
    rpc: "https://base-rpc.example"
    moralis_chain_name: "base"
    supports_eip7702: true
    chain_id: 8453
`
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadChainConfig(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.Blockchains) != 1 {
		t.Fatalf("got %d blockchains, want 1", len(cfg.Blockchains))
	}
	got := cfg.Blockchains[0]
	want := Blockchain{Name: "base", RPC: "https://base-rpc.example", ChainID: 8453}
	if got.Name != want.Name || got.RPC != want.RPC || got.ChainID != want.ChainID || len(got.EnrichmentFamilies) != 0 {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func loadChainDoc(t *testing.T, doc string) (*ChainConfig, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte(doc), 0o600); err != nil {
		t.Fatal(err)
	}
	return LoadChainConfig(path)
}

// CA5.9
func TestChainConfig_EnrichmentFamilies(t *testing.T) {
	t.Parallel()
	const head = "blockchains:\n  - name: eth\n    rpc: \"https://eth-rpc.example\"\n    chain_id: 1\n  - name: base\n    rpc: \"https://base-rpc.example\"\n    chain_id: 8453\n"
	tests := []struct {
		name    string
		field   string
		wantErr string
	}{
		{name: "absent is valid", field: ""},
		{name: "null is valid", field: "    enrichment_families: null\n"},
		{name: "empty list is valid", field: "    enrichment_families: []\n"},
		{name: "deployer is valid", field: "    enrichment_families: [deployer]\n"},
		{
			name:    "history is refused",
			field:   "    enrichment_families: [history]\n",
			wantErr: `blockchains[1] (base): enrichment_families: history is included in the scan, not ordered`,
		},
		{
			name:    "unknown family is refused",
			field:   "    enrichment_families: [foo]\n",
			wantErr: `blockchains[1] (base): enrichment_families: unknown family "foo"`,
		},
		{
			name:    "duplicate family is refused",
			field:   "    enrichment_families: [deployer, deployer]\n",
			wantErr: `blockchains[1] (base): enrichment_families: duplicate family "deployer"`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg, err := loadChainDoc(t, head+tc.field)
			if tc.wantErr == "" {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if cfg.Blockchains[0].EnrichmentFamilies != nil {
					t.Fatalf("first chain declares %v, want none", cfg.Blockchains[0].EnrichmentFamilies)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("got %v, want an error containing %q", err, tc.wantErr)
			}
		})
	}
}

// CA5.9
func TestChainConfig_DeclaresFamily(t *testing.T) {
	t.Parallel()
	cfg, err := loadChainDoc(t, "blockchains:\n  - name: eth\n    rpc: \"https://eth-rpc.example\"\n    chain_id: 1\n    enrichment_families: [deployer]\n  - name: op\n    rpc: \"https://op-rpc.example\"\n    chain_id: 10\n")
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.DeclaresFamily(1, enrichmentrequestv1.FamilyDeployer) {
		t.Error("chain 1 lists deployer: want true")
	}
	if cfg.DeclaresFamily(10, enrichmentrequestv1.FamilyDeployer) {
		t.Error("chain 10 declares none: want false")
	}
	if cfg.DeclaresFamily(999, enrichmentrequestv1.FamilyDeployer) {
		t.Error("unknown chain: want false")
	}
}
