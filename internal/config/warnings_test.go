package config

import "testing"

func TestDeferredFeatureWarnings_ComposeStep(t *testing.T) {
	t.Parallel()
	cfg := &Config{
		Pipelines: PipelinesConfig{
			Down: []PipelineStep{{Type: "compose", Ref: "compose:./stack.yml", ComposeFile: "./stack.yml"}},
		},
	}
	w := DeferredFeatureWarnings(cfg)
	if len(w) != 1 || !contains(w[0], "compose") {
		t.Fatalf("expected compose warning, got %v", w)
	}
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && (s == sub || len(sub) == 0 || indexOf(s, sub) >= 0)
}

func indexOf(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
