package config

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	enrichmentrequestv1 "github.com/create2-labs/cafe-contracts/discovery/enrichmentrequest/v1"
	"gopkg.in/yaml.v3"
)

// Blockchain represents a blockchain network configuration
type Blockchain struct {
	Name    string `yaml:"name"`
	RPC     string `yaml:"rpc"`
	ChainID int64  `yaml:"chain_id"`
	// EnrichmentFamilies lists the ordered enrichment families that have a source on this chain.
	// Absent, null, and empty declare none.
	EnrichmentFamilies []enrichmentrequestv1.Family `yaml:"enrichment_families"`
}

// ChainConfig holds the blockchains section loaded from the Discovery config file.
type ChainConfig struct {
	Blockchains []Blockchain `yaml:"blockchains"`
}

// Validate checks blockchains: at least one entry, non-empty names, positive chain_id, no duplicate names or chain IDs.
func (c *ChainConfig) Validate() error {
	if len(c.Blockchains) == 0 {
		return errors.New("blockchains: at least one chain is required")
	}
	seenName := make(map[string]struct{})
	seenChain := make(map[int64]string)
	for i, b := range c.Blockchains {
		name := strings.TrimSpace(b.Name)
		if name == "" {
			return fmt.Errorf("blockchains[%d]: name is required", i)
		}
		if _, dup := seenName[name]; dup {
			return fmt.Errorf("blockchains: duplicate name %q", name)
		}
		seenName[name] = struct{}{}

		if b.ChainID <= 0 {
			return fmt.Errorf("blockchains[%d] (%s): chain_id must be a positive EIP-155 id", i, name)
		}
		if prev, dup := seenChain[b.ChainID]; dup {
			return fmt.Errorf("blockchains: duplicate chain_id %d for %q and %q", b.ChainID, prev, name)
		}
		seenChain[b.ChainID] = name

		if err := validateEnrichmentFamilies(i, name, b.EnrichmentFamilies); err != nil {
			return err
		}
	}
	return nil
}

// validateEnrichmentFamilies refuses an unknown, history, or repeated family of one entry.
func validateEnrichmentFamilies(i int, name string, families []enrichmentrequestv1.Family) error {
	seen := make(map[enrichmentrequestv1.Family]struct{}, len(families))
	for _, f := range families {
		switch {
		case f == enrichmentrequestv1.FamilyHistory:
			return fmt.Errorf("blockchains[%d] (%s): enrichment_families: history is included in the scan, not ordered", i, name)
		case !f.IsValid():
			return fmt.Errorf("blockchains[%d] (%s): enrichment_families: unknown family %q", i, name, string(f))
		}
		if _, dup := seen[f]; dup {
			return fmt.Errorf("blockchains[%d] (%s): enrichment_families: duplicate family %q", i, name, string(f))
		}
		seen[f] = struct{}{}
	}
	return nil
}

// ChainIDs returns the chain_id of each blockchains[] entry, in configuration order,
// in a new slice on each call. It neither filters nor sorts: Validate guarantees at
// least one entry and positive, unique identifiers.
func (c *ChainConfig) ChainIDs() []int64 {
	ids := make([]int64, 0, len(c.Blockchains))
	for _, b := range c.Blockchains {
		ids = append(ids, b.ChainID)
	}
	return ids
}

// DeclaresFamily reports whether the entry of chainID lists family.
// An unknown chain gives false.
func (c *ChainConfig) DeclaresFamily(chainID int64, family enrichmentrequestv1.Family) bool {
	for _, b := range c.Blockchains {
		if b.ChainID == chainID {
			return slices.Contains(b.EnrichmentFamilies, family)
		}
	}
	return false
}

// LoadChainConfig reads and parses the configuration file and validates blockchains.
func LoadChainConfig(configPath string) (*ChainConfig, error) {
	// #nosec G304 -- configPath is validated and comes from trusted source (env var or default)
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg ChainConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}
