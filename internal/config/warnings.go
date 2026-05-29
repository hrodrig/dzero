package config

import "fmt"

// DeferredFeatureWarnings reports config fields accepted by the schema but not
// yet implemented by the v1 engine.
func DeferredFeatureWarnings(cfg *Config) []string {
	if cfg == nil {
		return nil
	}
	var out []string
	if cfg.Run.WorkerConcurrency > 1 {
		out = append(out, fmt.Sprintf(
			"run.worker_concurrency=%d is set but the v1 engine runs pipeline steps sequentially",
			cfg.Run.WorkerConcurrency))
	}
	if cfg.Retry.Attempts > 1 {
		out = append(out, fmt.Sprintf(
			"retry.attempts=%d is set but step retries are not implemented yet",
			cfg.Retry.Attempts))
	}
	if cfg.Notify.Slack.Enabled {
		out = append(out, "notify.slack.enabled is true but Slack notifications are not implemented yet")
	}
	if cfg.Notify.Discord.Enabled {
		out = append(out, "notify.discord.enabled is true but Discord notifications are not implemented yet")
	}
	for _, phase := range [][]PipelineStep{cfg.Pipelines.Down, cfg.Pipelines.Up} {
		for _, step := range phase {
			if step.Type == "compose" {
				out = append(out, fmt.Sprintf(
					"pipeline step %q uses compose; docker compose execution is not implemented in v1 MVP",
					step.Ref))
				break
			}
		}
	}
	return out
}
