package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/hrodrig/dzero/internal/config"
)

func stepKey(phase Phase, index int) string {
	return fmt.Sprintf("%s:%d", phase, index)
}

func TestNew_liveModeUsesLiveRunner(t *testing.T) {
	t.Parallel()
	cfg := &config.Config{Run: config.RunConfig{Mode: "live"}}
	e := New(cfg, io.Discard)
	if _, ok := e.Runner.(*LiveRunner); !ok {
		t.Fatalf("expected LiveRunner, got %T", e.Runner)
	}
}

func TestDownOrder_PreStepsPost(t *testing.T) {
	t.Parallel()

	rec := &RecordingRunner{}
	eng := &Engine{Runner: rec}
	cfg := &config.Config{
		Run: config.RunConfig{Mode: "dry-run"},
		Hooks: config.HooksConfig{
			PreDown:  "./pre.sh",
			PostDown: "./post.sh",
		},
		Pipelines: config.PipelinesConfig{
			Down: []config.PipelineStep{
				{Ref: "service.api", Type: "service", Name: "api"},
			},
		},
	}

	if err := eng.RunDown(context.Background(), cfg); err != nil {
		t.Fatalf("RunDown: %v", err)
	}
	if len(rec.Calls) != 3 {
		t.Fatalf("expected 3 calls, got %d: %#v", len(rec.Calls), rec.Calls)
	}
}

func TestReset_FailureInDown_SkipsUp(t *testing.T) {
	t.Parallel()

	stepFail := errors.New("down failed")
	rec := &RecordingRunner{
		StepErr: map[string]error{stepKey(PhaseDown, 0): stepFail},
	}
	eng := &Engine{Runner: rec}
	cfg := &config.Config{
		Run: config.RunConfig{Mode: "dry-run"},
		Pipelines: config.PipelinesConfig{
			Down: []config.PipelineStep{{Ref: "service.a", Type: "service", Name: "a"}},
			Up:   []config.PipelineStep{{Ref: "service.a", Type: "service", Name: "a"}},
		},
	}

	err := eng.RunReset(context.Background(), cfg)
	if err == nil || !strings.Contains(err.Error(), "reset down") {
		t.Fatalf("expected reset down wrap, got %v", err)
	}
	for _, c := range rec.Calls {
		if c.Phase == PhaseUp {
			t.Fatalf("up should not run: %#v", rec.Calls)
		}
	}
}

func TestLiveRunner_ProgramDownService(t *testing.T) {
	t.Parallel()

	var got []string
	exec := func(ctx context.Context, argv0 string, args, env []string, dir string) ([]byte, error) {
		got = append(got, argv0+":"+strings.Join(args, " "))
		return nil, nil
	}
	r := &LiveRunner{Out: io.Discard, Exec: exec}
	cfg := &config.Config{
		Run:     config.RunConfig{Mode: "live"},
		Command: config.CommandConfig{Program: "/usr/bin/stackctl"},
	}

	step := config.PipelineStep{Type: "service", Name: "api", Ref: "service.api"}
	if err := r.RunPipelineStep(context.Background(), cfg, PhaseDown, 0, step); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "/usr/bin/stackctl:down api" {
		t.Fatalf("unexpected exec: %v", got)
	}
}

func TestLiveRunner_TierExpandsToMultipleProgramCalls(t *testing.T) {
	t.Parallel()

	var got []string
	exec := func(ctx context.Context, argv0 string, args, env []string, dir string) ([]byte, error) {
		got = append(got, strings.Join(args, " "))
		return nil, nil
	}
	r := &LiveRunner{Out: io.Discard, Exec: exec}
	cfg := &config.Config{
		Run:     config.RunConfig{Mode: "live"},
		Command: config.CommandConfig{Program: "/usr/bin/stackctl"},
		Tiers: map[string]config.Tier{
			"app": {Services: []string{"api", "worker"}},
		},
	}
	step := config.PipelineStep{Type: "tier", Name: "app", Ref: "tier.app"}

	if err := r.RunPipelineStep(context.Background(), cfg, PhaseUp, 0, step); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "up api" || got[1] != "up worker" {
		t.Fatalf("unexpected tier exec order: %v", got)
	}
}

func TestDryRun_TierBackendLabConfig(t *testing.T) {
	t.Parallel()

	cfg, err := config.Load("../../configs/dzero.compose-tiers.yml")
	if err != nil {
		t.Fatalf("load lab config: %v", err)
	}
	var buf strings.Builder
	dr := &DryRunner{Out: &buf}
	if err := dr.RunPipelineStep(context.Background(), cfg, PhaseDown, 0, cfg.Pipelines.Down[0]); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "down api-gateway") {
		t.Fatalf("expected backend down plan:\n%s", buf.String())
	}
	if !strings.Contains(buf.String(), "tier backend") {
		t.Fatalf("expected tier annotation:\n%s", buf.String())
	}
}
