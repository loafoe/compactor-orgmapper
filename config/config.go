package config

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config holds the application configuration.
type Config struct {
	CompactorOrgmapper CompactorOrgmapperConfig `yaml:"compactor_orgmapper"`
}

// CompactorOrgmapperConfig holds the sidecar-specific configuration.
type CompactorOrgmapperConfig struct {
	// RuntimeConfigFile is the path where the overrides.yaml file will be written.
	RuntimeConfigFile string `yaml:"runtime_config_file"`
	// Mode specifies the compactor type: loki, mimir, or tempo.
	Mode string `yaml:"mode"`
	// Namespace limits watching to a specific namespace. Empty means all namespaces.
	Namespace string `yaml:"namespace"`
	// Kubeconfig is the path to kubeconfig file. Empty means in-cluster config.
	Kubeconfig string `yaml:"kubeconfig"`
	// MetricsBindAddress is the address to bind the metrics server. Use "0" to disable.
	MetricsBindAddress string `yaml:"metrics_bind_address"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		CompactorOrgmapper: CompactorOrgmapperConfig{
			RuntimeConfigFile:  "/data/overrides.yaml",
			Mode:               "loki",
			Namespace:          "",
			Kubeconfig:         "",
			MetricsBindAddress: ":9180",
		},
	}
}

// Load reads configuration from the specified file path.
// Environment variables in the format ${VAR} or $VAR are expanded.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file: %w", err)
	}

	// Expand environment variables
	expanded := os.ExpandEnv(string(data))

	cfg := DefaultConfig()
	if err := yaml.Unmarshal([]byte(expanded), cfg); err != nil {
		return nil, fmt.Errorf("parsing config file: %w", err)
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("validating config: %w", err)
	}

	return cfg, nil
}

// Validate checks that the configuration is valid.
func (c *Config) Validate() error {
	mode := strings.ToLower(c.CompactorOrgmapper.Mode)
	switch mode {
	case "loki", "mimir", "tempo":
		c.CompactorOrgmapper.Mode = mode
	default:
		return fmt.Errorf("invalid mode %q: must be one of loki, mimir, tempo", c.CompactorOrgmapper.Mode)
	}

	if c.CompactorOrgmapper.RuntimeConfigFile == "" {
		return fmt.Errorf("runtime_config_file must be specified")
	}

	return nil
}
