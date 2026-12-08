package overrides

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	tenantv1alpha1 "github.com/loafoe/provider-orgmapper/apis/tenant/v1alpha1"
	"gopkg.in/yaml.v3"
)

var durationRegex = regexp.MustCompile(`^(\d+)([hdwmy])$`)

// TenantConfig represents the per-tenant override configuration.
// Fields are mode-specific.
type TenantConfig struct {
	// Loki: retention_period
	RetentionPeriod string `yaml:"retention_period,omitempty"`
	// Mimir: compactor_blocks_retention_period
	CompactorBlocksRetentionPeriod string `yaml:"compactor_blocks_retention_period,omitempty"`
	// Tempo: compaction.block_retention
	Compaction *Compaction `yaml:"compaction,omitempty"`
}

// Compaction holds Tempo-specific compaction settings.
type Compaction struct {
	BlockRetention string `yaml:"block_retention,omitempty"`
}

// Config represents the root overrides configuration file structure.
type Config struct {
	Overrides map[string]TenantConfig `yaml:"overrides"`
}

// RenderConfig generates the overrides YAML content for the specified mode.
// mode must be one of: loki, mimir, tempo
func RenderConfig(tenants []tenantv1alpha1.Tenant, mode string) (string, error) {
	// Validate mode upfront
	switch mode {
	case "loki", "mimir", "tempo":
		// valid
	default:
		return "", fmt.Errorf("unknown mode: %s", mode)
	}

	overrides := make(map[string]TenantConfig)

	for _, tenant := range tenants {
		tenantID := tenant.Spec.ForProvider.TenantID
		if tenantID == "" {
			continue
		}

		retention := getRetentionForMode(tenant.Spec.ForProvider.Retention, mode)
		if retention == "" {
			continue
		}

		switch mode {
		case "loki":
			overrides[tenantID] = TenantConfig{
				RetentionPeriod: retention,
			}
		case "mimir":
			overrides[tenantID] = TenantConfig{
				CompactorBlocksRetentionPeriod: retention,
			}
		case "tempo":
			overrides[tenantID] = TenantConfig{
				Compaction: &Compaction{BlockRetention: retention},
			}
		}
	}

	cfg := Config{Overrides: overrides}
	return encodeYAML(cfg)
}

// getRetentionForMode extracts the appropriate retention value based on mode.
func getRetentionForMode(r tenantv1alpha1.RetentionPolicy, mode string) string {
	var value string
	switch mode {
	case "loki":
		value = r.Logs
	case "mimir":
		value = r.Metrics
	case "tempo":
		value = r.Traces
	default:
		return ""
	}
	return toHours(value)
}

// toHours converts a duration string to hours.
// Supported formats: 1h, 1d, 1w, 1m, 1y
// Returns the original value if parsing fails.
func toHours(duration string) string {
	if duration == "" {
		return ""
	}

	matches := durationRegex.FindStringSubmatch(duration)
	if matches == nil {
		return duration // Return as-is if not matching expected format
	}

	value, _ := strconv.Atoi(matches[1])
	unit := matches[2]

	var hours int
	switch unit {
	case "h":
		hours = value
	case "d":
		hours = value * 24
	case "w":
		hours = value * 24 * 7
	case "m":
		hours = value * 24 * 30
	case "y":
		hours = value * 24 * 365
	default:
		return duration
	}

	return fmt.Sprintf("%dh", hours)
}

// encodeYAML marshals the config to YAML with sorted keys for deterministic output.
func encodeYAML(cfg Config) (string, error) {
	// Sort tenant IDs for deterministic output
	keys := make([]string, 0, len(cfg.Overrides))
	for k := range cfg.Overrides {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	// Build ordered map
	orderedOverrides := yaml.Node{
		Kind: yaml.MappingNode,
	}
	for _, k := range keys {
		v := cfg.Overrides[k]
		keyNode := &yaml.Node{Kind: yaml.ScalarNode, Value: k}
		valueNode := &yaml.Node{}
		if err := valueNode.Encode(v); err != nil {
			return "", fmt.Errorf("encoding tenant config: %w", err)
		}
		orderedOverrides.Content = append(orderedOverrides.Content, keyNode, valueNode)
	}

	root := yaml.Node{
		Kind: yaml.MappingNode,
		Content: []*yaml.Node{
			{Kind: yaml.ScalarNode, Value: "overrides"},
			&orderedOverrides,
		},
	}

	var buf bytes.Buffer
	encoder := yaml.NewEncoder(&buf)
	encoder.SetIndent(2)
	if err := encoder.Encode(&root); err != nil {
		return "", fmt.Errorf("encoding yaml: %w", err)
	}

	return buf.String(), nil
}

// WriteFile atomically writes the content to the specified file path.
// It writes to a temporary file first, then renames it to ensure atomicity.
func WriteFile(path, content string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	// Write to temp file in same directory for atomic rename
	tmp, err := os.CreateTemp(dir, ".overrides-*.yaml.tmp")
	if err != nil {
		return fmt.Errorf("creating temp file: %w", err)
	}
	tmpName := tmp.Name()

	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName) // Clean up temp file on error; already renamed away on success
	}()

	if _, err := tmp.WriteString(content); err != nil {
		return fmt.Errorf("writing temp file: %w", err)
	}

	if err := tmp.Close(); err != nil {
		return fmt.Errorf("closing temp file: %w", err)
	}

	// Atomic rename
	if err := os.Rename(tmpName, path); err != nil {
		return fmt.Errorf("renaming temp file: %w", err)
	}

	return nil
}
