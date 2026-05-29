package engine

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/hrodrig/dzero/internal/config"
)

// LiveRunner executes hooks, custom scripts, and command.program for service/tier steps.
type LiveRunner struct {
	Out  io.Writer
	Exec LiveExec
}

// RunHook implements Runner.
func (r *LiveRunner) RunHook(ctx context.Context, cfg *config.Config, label, scriptPath string) error {
	if scriptPath == "" {
		return nil
	}
	return r.execScript(ctx, cfg, label, scriptPath)
}

// RunPipelineStep implements Runner.
func (r *LiveRunner) RunPipelineStep(ctx context.Context, cfg *config.Config, phase Phase, index int, step config.PipelineStep) error {
	if err := r.runPipelineStepHook(ctx, cfg, phase, index, "pre", step.PreStep, step); err != nil {
		return err
	}
	if err := r.runMainPipelineStep(ctx, cfg, phase, index, step); err != nil {
		return err
	}
	return r.runPipelineStepHook(ctx, cfg, phase, index, "post", step.PostStep, step)
}

func (r *LiveRunner) runMainPipelineStep(ctx context.Context, cfg *config.Config, phase Phase, index int, step config.PipelineStep) error {
	if step.Custom != "" {
		return r.execScript(ctx, cfg, fmt.Sprintf("pipeline-%s-%d", phase, index), step.Custom)
	}
	if step.Type == "compose" {
		return fmt.Errorf("compose step %q is not implemented in v1 MVP (use service/tier steps or custom hooks)", step.ComposeFile)
	}
	if step.Ref == "" && step.Type == "" {
		return fmt.Errorf("live: empty pipeline step at index %d", index)
	}

	switch step.Type {
	case "service":
		return r.runServiceStep(ctx, cfg, phase, step.Name)
	case "tier":
		return r.runTierStep(ctx, cfg, phase, step.Name)
	default:
		return fmt.Errorf("live: unsupported pipeline step type %q", step.Type)
	}
}

func (r *LiveRunner) runPipelineStepHook(ctx context.Context, cfg *config.Config, phase Phase, index int, hookKind string, scriptPath string, step config.PipelineStep) error {
	if strings.TrimSpace(scriptPath) == "" {
		return nil
	}
	opCtx, cancel := withOpTimeout(ctx, cfg)
	defer cancel()

	label := pipelineStepHookLabel(phase, index, hookKind)
	env := r.stepHookEnv(cfg, phase, index, hookKind, step)
	out, err := r.runProcess(opCtx, "/bin/sh", []string{scriptPath}, env, ".")
	r.writeOutput(out)
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	return nil
}

func (r *LiveRunner) execScript(ctx context.Context, cfg *config.Config, label, scriptPath string) error {
	opCtx, cancel := withOpTimeout(ctx, cfg)
	defer cancel()

	out, err := r.runProcess(opCtx, "/bin/sh", []string{scriptPath}, r.envFor(cfg), ".")
	r.writeOutput(out)
	if err != nil {
		return fmt.Errorf("%s: %w", label, err)
	}
	return nil
}
