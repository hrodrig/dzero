package engine

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/hrodrig/dzero/internal/config"
)

// LiveExec runs argv0 with args; used by tests to stub process execution.
type LiveExec func(ctx context.Context, argv0 string, args, env []string, dir string) ([]byte, error)

func programPath(cfg *config.Config) (string, error) {
	p := strings.TrimSpace(cfg.Command.Program)
	if p == "" {
		return "", fmt.Errorf("command.program is empty (required for service/tier steps in live mode)")
	}
	return p, nil
}

func (r *LiveRunner) envFor(cfg *config.Config) []string {
	return os.Environ()
}

func (r *LiveRunner) runProcess(ctx context.Context, argv0 string, args, env []string, dir string) ([]byte, error) {
	if r.Exec != nil {
		return r.Exec(ctx, argv0, args, env, dir)
	}
	return defaultExecCombined(ctx, argv0, args, env, dir)
}

func (r *LiveRunner) writeOutput(out []byte) {
	if len(out) > 0 && r.Out != nil {
		_, _ = r.Out.Write(out)
	}
}

func withOpTimeout(ctx context.Context, cfg *config.Config) (context.Context, context.CancelFunc) {
	if cfg.Run.OperationTimeout > 0 {
		return context.WithTimeout(ctx, cfg.Run.OperationTimeout)
	}
	return ctx, func() {}
}

// runProgramAction invokes: <command.program> <phase> <service>
// where phase is "down" or "up". The program path comes entirely from config.
func (r *LiveRunner) runProgramAction(ctx context.Context, cfg *config.Config, phase Phase, service string) error {
	bin, err := programPath(cfg)
	if err != nil {
		return err
	}

	opCtx, cancel := withOpTimeout(ctx, cfg)
	defer cancel()

	args := []string{string(phase), service}
	out, err := r.runProcess(opCtx, bin, args, r.envFor(cfg), ".")
	r.writeOutput(out)
	if err != nil {
		return fmt.Errorf("%s %s %s: %w", bin, phase, service, err)
	}
	return nil
}

func (r *LiveRunner) runServiceStep(ctx context.Context, cfg *config.Config, phase Phase, service string) error {
	return r.runProgramAction(ctx, cfg, phase, service)
}

func (r *LiveRunner) runTierStep(ctx context.Context, cfg *config.Config, phase Phase, tierName string) error {
	svcs, err := config.TierServices(cfg, tierName, string(phase))
	if err != nil {
		return err
	}
	for _, svc := range svcs {
		if err := r.runProgramAction(ctx, cfg, phase, svc); err != nil {
			return fmt.Errorf("tier %s service %s: %w", tierName, svc, err)
		}
	}
	return nil
}

func (r *LiveRunner) stepHookEnv(cfg *config.Config, phase Phase, index int, hookKind string, step config.PipelineStep) []string {
	env := r.envFor(cfg)
	env = append(env,
		"DZERO_PHASE="+string(phase),
		"DZERO_PIPELINE_STEP_INDEX="+strconv.Itoa(index),
		"DZERO_STEP_HOOK="+hookKind,
	)
	if step.Ref != "" {
		env = append(env, "DZERO_STEP_REF="+step.Ref)
	}
	if step.Custom != "" {
		env = append(env, "DZERO_STEP_CUSTOM="+step.Custom)
	}
	switch step.Type {
	case "service", "tier", "compose":
		env = append(env, "DZERO_STEP_TYPE="+step.Type)
		env = append(env, "DZERO_STEP_NAME="+step.Name)
	}
	if p := strings.TrimSpace(cfg.Command.Program); p != "" {
		env = append(env, "DZERO_COMMAND_PROGRAM="+p)
	}
	return env
}
