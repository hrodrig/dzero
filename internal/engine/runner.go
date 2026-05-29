package engine

import (
	"context"

	"github.com/hrodrig/dzero/internal/config"
)

// Runner performs hooks and pipeline steps.
type Runner interface {
	RunHook(ctx context.Context, cfg *config.Config, label string, scriptPath string) error
	RunPipelineStep(ctx context.Context, cfg *config.Config, phase Phase, index int, step config.PipelineStep) error
}
