package overrides

import (
	"strings"
	"testing"

	tenantv1alpha1 "github.com/loafoe/provider-orgmapper/apis/tenant/v1alpha1"
)

func TestRenderConfig_Loki(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("tenant-a", "30d", "90d", "14d"),
		makeTenant("tenant-b", "90d", "180d", "30d"),
	}

	result, err := RenderConfig(tenants, "loki")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 30d = 720h, 90d = 2160h
	expected := `overrides:
  tenant-a:
    retention_period: 720h
  tenant-b:
    retention_period: 2160h
`
	if result != expected {
		t.Errorf("unexpected output:\ngot:\n%s\nwant:\n%s", result, expected)
	}
}

func TestRenderConfig_Mimir(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("tenant-a", "30d", "90d", "14d"),
		makeTenant("tenant-b", "90d", "180d", "30d"),
	}

	result, err := RenderConfig(tenants, "mimir")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 90d = 2160h, 180d = 4320h
	expected := `overrides:
  tenant-a:
    compactor_blocks_retention_period: 2160h
  tenant-b:
    compactor_blocks_retention_period: 4320h
`
	if result != expected {
		t.Errorf("unexpected output:\ngot:\n%s\nwant:\n%s", result, expected)
	}
}

func TestRenderConfig_Tempo(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("tenant-a", "30d", "90d", "14d"),
		makeTenant("tenant-b", "90d", "180d", "30d"),
	}

	result, err := RenderConfig(tenants, "tempo")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// 14d = 336h, 30d = 720h
	expected := `overrides:
  tenant-a:
    compaction:
      block_retention: 336h
  tenant-b:
    compaction:
      block_retention: 720h
`
	if result != expected {
		t.Errorf("unexpected output:\ngot:\n%s\nwant:\n%s", result, expected)
	}
}

func TestRenderConfig_EmptyTenants(t *testing.T) {
	result, err := RenderConfig(nil, "loki")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `overrides: {}
`
	if result != expected {
		t.Errorf("unexpected output:\ngot:\n%s\nwant:\n%s", result, expected)
	}
}

func TestRenderConfig_InvalidMode(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("tenant-a", "30d", "90d", "14d"),
	}

	_, err := RenderConfig(tenants, "invalid")
	if err == nil {
		t.Error("expected error for invalid mode")
	}
	if !strings.Contains(err.Error(), "unknown mode") {
		t.Errorf("expected 'unknown mode' error, got: %v", err)
	}
}

func TestRenderConfig_SkipsEmptyTenantID(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("", "30d", "90d", "14d"),
		makeTenant("tenant-b", "90d", "180d", "30d"),
	}

	result, err := RenderConfig(tenants, "loki")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(result, "tenant-a") {
		t.Error("should not include empty tenant ID")
	}
	if !strings.Contains(result, "tenant-b") {
		t.Error("should include tenant-b")
	}
}

func TestRenderConfig_SkipsEmptyRetention(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("tenant-a", "", "90d", "14d"),
		makeTenant("tenant-b", "90d", "180d", "30d"),
	}

	result, err := RenderConfig(tenants, "loki")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if strings.Contains(result, "tenant-a") {
		t.Error("should not include tenant with empty logs retention")
	}
	if !strings.Contains(result, "tenant-b") {
		t.Error("should include tenant-b")
	}
}

func TestRenderConfig_SortedOutput(t *testing.T) {
	tenants := []tenantv1alpha1.Tenant{
		makeTenant("tenant-z", "30d", "90d", "14d"),
		makeTenant("tenant-a", "30d", "90d", "14d"),
		makeTenant("tenant-m", "30d", "90d", "14d"),
	}

	result, err := RenderConfig(tenants, "loki")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	aIdx := strings.Index(result, "tenant-a")
	mIdx := strings.Index(result, "tenant-m")
	zIdx := strings.Index(result, "tenant-z")

	if aIdx > mIdx || mIdx > zIdx {
		t.Errorf("output not sorted: a=%d, m=%d, z=%d\n%s", aIdx, mIdx, zIdx, result)
	}
}

func TestToHours(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"1h", "1h"},
		{"24h", "24h"},
		{"1d", "24h"},
		{"7d", "168h"},
		{"30d", "720h"},
		{"1w", "168h"},
		{"2w", "336h"},
		{"1m", "720h"},
		{"12m", "8640h"},
		{"1y", "8760h"},
		{"", ""},
		{"invalid", "invalid"},
		{"10x", "10x"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toHours(tt.input)
			if result != tt.expected {
				t.Errorf("toHours(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func makeTenant(tenantID, logs, metrics, traces string) tenantv1alpha1.Tenant {
	return tenantv1alpha1.Tenant{
		Spec: tenantv1alpha1.TenantSpec{
			ForProvider: tenantv1alpha1.TenantParameters{
				TenantID: tenantID,
				Retention: tenantv1alpha1.RetentionPolicy{
					Logs:    logs,
					Metrics: metrics,
					Traces:  traces,
				},
			},
		},
	}
}
