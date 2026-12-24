package docs

import (
	"testing"

	"github.com/goccy/go-yaml"
)

func TestOpenAPISpecValidYAML(t *testing.T) {
	var doc map[string]any
	if err := yaml.Unmarshal(openapiSpec, &doc); err != nil {
		t.Fatalf("openapi.yaml is not valid YAML: %v", err)
	}

	if v, ok := doc["openapi"].(string); !ok || v != "3.1.0" {
		t.Fatalf("openapi version = %v, want 3.1.0", doc["openapi"])
	}

	paths, ok := doc["paths"].(map[string]any)
	if !ok || len(paths) == 0 {
		t.Fatalf("openapi.yaml must define paths")
	}

	requiredPaths := []string{
		"/",
		"/health",
		"/api/v1/auth/login",
		"/api/v1/organizations",
		"/api/v1/warehouses",
		"/api/v1/purchase-orders",
		"/api/v1/productions",
		"/api/v1/equipments",
		"/api/v1/expenses",
		"/api/v1/approvals",
		"/api/v1/audit-logs",
	}
	for _, p := range requiredPaths {
		if _, exists := paths[p]; !exists {
			t.Errorf("expected path %q in openapi.yaml", p)
		}
	}
}
