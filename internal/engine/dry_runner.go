package engine

import (
	"context"
	"fmt"
	"io"
	"strings"

	"github.com/hrodrig/dzero/internal/config"
)

// DryRunner logs planned invocations without executing scripts or command.program.
type DryRunner struct {
	Out io.Writer
}

// RunHook implements Runner.
func (r *DryRunner) RunHook(ctx context.Context, cfg *config.Config, label, scriptPath string) error {
	if scriptPath == "" {
		return nil
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("hook %s: %w", label, ctx.Err())
	default:
	}
	_, _ = fmt.Fprintf(r.Out, "[dry-run] hook %s: %s\n", label, scriptPath)
	return nil
}

// RunPipelineStep implements Runner.
func (r *DryRunner) RunPipelineStep(ctx context.Context, cfg *config.Config, phase Phase, index int, step config.PipelineStep) error {
	if err := r.RunHook(ctx, cfg, pipelineStepHookLabel(phase, index, "pre"), step.PreStep); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return fmt.Errorf("step %s[%d]: %w", phase, index, ctx.Err())
	default:
	}
	for _, line := range DescribeStepActions(cfg, phase, step) {
		if _, err := fmt.Fprintf(r.Out, "[dry-run] pipeline %s step %d: %s\n", phase, index, line); err != nil {
			return err
		}
	}
	return r.RunHook(ctx, cfg, pipelineStepHookLabel(phase, index, "post"), step.PostStep)
}

// DescribeStepActions returns human-readable planned command.program invocations for a step.
func DescribeStepActions(cfg *config.Config, phase Phase, step config.PipelineStep) []string {
	if step.Custom != "" {
		return []string{"custom " + step.Custom}
	}
	if step.Type == "compose" {
		return []string{fmt.Sprintf("compose %s (%s not implemented in v1)", step.ComposeFile, phase)}
	}
	prog := programLabel(cfg)
	sub := string(phase)
	switch step.Type {
	case "service":
		return []string{fmt.Sprintf("%s %s %s", prog, sub, step.Name)}
	case "tier":
		svcs, err := config.TierServices(cfg, step.Name, sub)
		if err != nil {
			return []string{fmt.Sprintf("tier.%s: %v", step.Name, err)}
		}
		lines := make([]string, 0, len(svcs))
		for _, svc := range svcs {
			lines = append(lines, fmt.Sprintf("%s %s %s (tier %s)", prog, sub, svc, step.Name))
		}
		return lines
	default:
		if step.Ref != "" {
			return []string{step.Ref}
		}
		return []string{step.Type + "/" + step.Name}
	}
}

func programLabel(cfg *config.Config) string {
	if p := strings.TrimSpace(cfg.Command.Program); p != "" {
		return p
	}
	return "<command.program>"
}
