package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadConfig_MinimalValid(t *testing.T) {
	t.Parallel()

	path := writeTempConfig(t, `
schema_version: "1.0"
tiers:
  app:
    services: [api]
pipelines:
  down:
    - service.api
run:
  mode: "dry-run"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}
	if cfg.SchemaVersion != "1.0" {
		t.Fatalf("expected schema_version 1.0, got %q", cfg.SchemaVersion)
	}
	if len(cfg.Pipelines.Down) != 1 {
		t.Fatalf("expected 1 down step, got %d", len(cfg.Pipelines.Down))
	}
	step := cfg.Pipelines.Down[0]
	if step.Type != "service" || step.Name != "api" {
		t.Fatalf("unexpected parsed step: %#v", step)
	}
}

func TestLoadConfig_TierStep(t *testing.T) {
	t.Parallel()

	path := writeTempConfig(t, `
schema_version: "1.0"
tiers:
  backend:
    services: [api, worker]
pipelines:
  down:
    - tier.backend
run:
  mode: "dry-run"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Pipelines.Down[0].Type != "tier" || cfg.Pipelines.Down[0].Name != "backend" {
		t.Fatalf("unexpected tier step: %#v", cfg.Pipelines.Down[0])
	}
}

func TestLoadConfig_UnknownTier(t *testing.T) {
	t.Parallel()

	path := writeTempConfig(t, `
schema_version: "1.0"
pipelines:
  down:
    - tier.missing
run:
  mode: "dry-run"
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), `tier "missing"`) {
		t.Fatalf("expected unknown tier error, got %v", err)
	}
}

func TestLoadConfig_InvalidPipelineStep(t *testing.T) {
	t.Parallel()

	path := writeTempConfig(t, `
schema_version: "1.0"
pipelines:
  down:
    - "deployment.ns/app"
run:
  mode: "dry-run"
`)

	_, err := Load(path)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestLoadConfig_LiveRequiresProgram(t *testing.T) {
	t.Parallel()

	path := writeTempConfig(t, `
schema_version: "1.0"
pipelines:
  down:
    - service.api
run:
  mode: live
`)

	_, err := Load(path)
	if err == nil || !strings.Contains(err.Error(), "command.program") {
		t.Fatalf("expected command.program error, got %v", err)
	}
}

func TestTierServices_DownReversesOrder(t *testing.T) {
	t.Parallel()

	cfg := &Config{
		Tiers: map[string]Tier{
			"app": {Services: []string{"a", "b", "c"}},
		},
	}
	down, err := TierServices(cfg, "app", "down")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(down, ",") != "c,b,a" {
		t.Fatalf("down order: %v", down)
	}
	up, err := TierServices(cfg, "app", "up")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(up, ",") != "a,b,c" {
		t.Fatalf("up order: %v", up)
	}
}

func writeTempConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "dzero.yaml")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write temp config: %v", err)
	}
	return path
}
