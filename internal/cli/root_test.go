package cli

import (
	"strings"
	"testing"
)

func TestRootCommand_HasExpectedSubcommands(t *testing.T) {
	t.Parallel()
	root := newRootCmd()
	names := make(map[string]bool)
	for _, c := range root.Commands() {
		names[c.Name()] = true
	}
	for _, want := range []string{"analyze", "down", "up", "reset", "version"} {
		if !names[want] {
			t.Fatalf("missing subcommand %q; have %v", want, names)
		}
	}
}

func TestAnalyze_LabConfigFromRepo(t *testing.T) {
	t.Parallel()
	root := newRootCmd()
	cfgFile = "../../configs/dzero.compose-tiers.yml"
	cmd, _, err := root.Find([]string{"analyze"})
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	cmd.SetOut(&out)
	cmd.SetErr(ioDiscard{})
	if err := cmd.RunE(cmd, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "compose-tiers") {
		t.Fatalf("expected lab name in output:\n%s", out.String())
	}
}

type ioDiscard struct{}

func (ioDiscard) Write(p []byte) (int, error) { return len(p), nil }
