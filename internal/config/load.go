package config

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/viper"
)

const supportedSchemaVersion = "1.0"

var stepRefPattern = regexp.MustCompile(`^(service|tier|compose)\.([a-zA-Z][a-zA-Z0-9._-]*)$`)

var supportedStepKinds = map[string]struct{}{
	"service": {},
	"tier":    {},
	"compose": {},
}

type rawConfig struct {
	SchemaVersion string                 `mapstructure:"schema_version"`
	Lab           LabConfig              `mapstructure:"lab"`
	Client        ClientConfig           `mapstructure:"client"`
	Command       CommandConfig          `mapstructure:"command"`
	Tiers         map[string]Tier        `mapstructure:"tiers"`
	Hooks         HooksConfig            `mapstructure:"hooks"`
	Notify        NotifyConfig           `mapstructure:"notify"`
	Pipelines     map[string]interface{} `mapstructure:"pipelines"`
	Retry         RetryConfig            `mapstructure:"retry"`
	Run           RunConfig              `mapstructure:"run"`
}

// Load reads and validates dzero configuration from YAML.
func Load(path string) (*Config, error) {
	configPath := path
	if strings.TrimSpace(configPath) == "" {
		configPath = "dzero.yaml"
	}

	v := viper.New()
	v.SetConfigFile(configPath)
	v.SetConfigType("yaml")
	v.SetEnvPrefix("DZERO")
	v.AutomaticEnv()

	if err := v.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var raw rawConfig
	if err := v.Unmarshal(&raw); err != nil {
		return nil, fmt.Errorf("decode config: %w", err)
	}

	cfg := &Config{
		SchemaVersion: raw.SchemaVersion,
		Lab:           raw.Lab,
		Client:        raw.Client,
		Command:       raw.Command,
		Tiers:         raw.Tiers,
		Hooks:         raw.Hooks,
		Notify:        raw.Notify,
		Retry:         raw.Retry,
		Run:           raw.Run,
	}

	if err := parsePipelines(cfg, raw.Pipelines); err != nil {
		return nil, err
	}
	if err := validate(cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

func parsePipelines(cfg *Config, raw map[string]interface{}) error {
	if raw == nil {
		return errors.New("pipelines is required")
	}

	if down, ok := raw["down"]; ok {
		steps, err := parsePipelineList(down)
		if err != nil {
			return fmt.Errorf("parse pipelines.down: %w", err)
		}
		cfg.Pipelines.Down = steps
	}

	if up, ok := raw["up"]; ok {
		steps, err := parsePipelineList(up)
		if err != nil {
			return fmt.Errorf("parse pipelines.up: %w", err)
		}
		cfg.Pipelines.Up = steps
	}

	return nil
}

func parsePipelineList(raw interface{}) ([]PipelineStep, error) {
	items, ok := raw.([]interface{})
	if !ok {
		return nil, fmt.Errorf("must be a list")
	}

	steps := make([]PipelineStep, 0, len(items))
	for i, item := range items {
		step, err := parsePipelineStep(item)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i, err)
		}
		steps = append(steps, step)
	}

	return steps, nil
}

func parsePipelineStep(raw interface{}) (PipelineStep, error) {
	switch v := raw.(type) {
	case string:
		return parseReferenceStep(v)
	case map[string]interface{}:
		return parseMapStep(v)
	default:
		return PipelineStep{}, fmt.Errorf("unsupported step type %T", raw)
	}
}

func parseReferenceStep(ref string) (PipelineStep, error) {
	matches := stepRefPattern.FindStringSubmatch(ref)
	if len(matches) != 3 {
		return PipelineStep{}, fmt.Errorf("invalid step reference %q (expected service.<name>, tier.<name>, or compose.<name>)", ref)
	}

	kind := matches[1]
	if _, ok := supportedStepKinds[kind]; !ok {
		return PipelineStep{}, fmt.Errorf("unsupported step kind %q in %q", kind, ref)
	}

	return PipelineStep{
		Ref:  ref,
		Type: kind,
		Name: matches[2],
	}, nil
}

func parseMapStep(stepMap map[string]interface{}) (PipelineStep, error) {
	if _, ok := stepMap["custom"]; ok {
		return parseCustomMapStep(stepMap)
	}
	if composeVal, ok := stepMap["compose"]; ok {
		return parseComposeMapStep(stepMap, composeVal)
	}

	if len(stepMap) != 1 {
		return PipelineStep{}, errors.New("map step must have exactly one key")
	}

	for key, value := range stepMap {
		step, err := parseReferenceStep(key)
		if err != nil {
			return PipelineStep{}, err
		}
		if value == nil {
			return step, nil
		}

		opts, ok := value.(map[string]interface{})
		if !ok {
			return PipelineStep{}, fmt.Errorf("step options for %q must be an object", key)
		}
		if err := applyStepOptions(&step, opts); err != nil {
			return PipelineStep{}, fmt.Errorf("invalid options for %q: %w", key, err)
		}
		return step, nil
	}

	return PipelineStep{}, errors.New("unreachable map step parser state")
}

func parseComposeMapStep(stepMap map[string]interface{}, composeVal interface{}) (PipelineStep, error) {
	path, ok := composeVal.(string)
	if !ok || strings.TrimSpace(path) == "" {
		return PipelineStep{}, errors.New("compose step requires non-empty string path")
	}
	step := PipelineStep{
		Type:        "compose",
		Ref:         "compose:" + strings.TrimSpace(path),
		ComposeFile: strings.TrimSpace(path),
	}
	for k, v := range stepMap {
		if k == "compose" {
			continue
		}
		switch k {
		case "pre", "post":
			s, ok := v.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return PipelineStep{}, fmt.Errorf("compose step field %q must be a non-empty string", k)
			}
			if k == "pre" {
				step.PreStep = strings.TrimSpace(s)
			} else {
				step.PostStep = strings.TrimSpace(s)
			}
		default:
			return PipelineStep{}, fmt.Errorf("unsupported key %q in compose step (allowed: compose, pre, post)", k)
		}
	}
	return step, nil
}

func parseCustomMapStep(stepMap map[string]interface{}) (PipelineStep, error) {
	customVal, ok := stepMap["custom"]
	if !ok {
		return PipelineStep{}, errors.New("custom step requires custom key")
	}
	path, ok := customVal.(string)
	if !ok || strings.TrimSpace(path) == "" {
		return PipelineStep{}, errors.New("custom step requires non-empty string path")
	}
	step := PipelineStep{Custom: strings.TrimSpace(path)}
	for k, v := range stepMap {
		if k == "custom" {
			continue
		}
		switch k {
		case "pre", "post":
			s, ok := v.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return PipelineStep{}, fmt.Errorf("custom step field %q must be a non-empty string", k)
			}
			if k == "pre" {
				step.PreStep = strings.TrimSpace(s)
			} else {
				step.PostStep = strings.TrimSpace(s)
			}
		default:
			return PipelineStep{}, fmt.Errorf("unsupported key %q in custom step (allowed: custom, pre, post)", k)
		}
	}
	return step, nil
}

func applyStepOptions(step *PipelineStep, opts map[string]interface{}) error {
	for k, v := range opts {
		switch k {
		case "pre", "post":
			s, ok := v.(string)
			if !ok || strings.TrimSpace(s) == "" {
				return fmt.Errorf("%s must be a non-empty string", k)
			}
			if k == "pre" {
				step.PreStep = strings.TrimSpace(s)
			} else {
				step.PostStep = strings.TrimSpace(s)
			}
		default:
			return fmt.Errorf("unsupported option %q", k)
		}
	}
	return nil
}

func validate(cfg *Config) error {
	if strings.TrimSpace(cfg.SchemaVersion) == "" {
		return errors.New("schema_version is required")
	}
	if cfg.SchemaVersion != supportedSchemaVersion {
		return fmt.Errorf("unsupported schema_version %q", cfg.SchemaVersion)
	}
	if cfg.Run.Mode == "" {
		return errors.New("run.mode is required")
	}
	if cfg.Run.Mode != "dry-run" && cfg.Run.Mode != "live" {
		return fmt.Errorf("run.mode must be one of: dry-run, live")
	}
	if cfg.Pipelines.Down == nil && cfg.Pipelines.Up == nil {
		return errors.New("pipelines.down or pipelines.up is required")
	}
	if err := validateTierReferences(cfg); err != nil {
		return err
	}
	return validateCommandProgram(cfg)
}

func pipelinesNeedProgram(steps []PipelineStep) bool {
	for _, step := range steps {
		switch step.Type {
		case "service", "tier":
			return true
		}
	}
	return false
}

func validateCommandProgram(cfg *Config) error {
	if cfg.Run.Mode != "live" {
		return nil
	}
	if !pipelinesNeedProgram(cfg.Pipelines.Down) && !pipelinesNeedProgram(cfg.Pipelines.Up) {
		return nil
	}
	if strings.TrimSpace(cfg.Command.Program) == "" {
		return errors.New("command.program is required in live mode when pipelines include service or tier steps")
	}
	return nil
}

func validateTierReferences(cfg *Config) error {
	if cfg.Tiers == nil {
		cfg.Tiers = map[string]Tier{}
	}
	for _, steps := range [][]PipelineStep{cfg.Pipelines.Down, cfg.Pipelines.Up} {
		for _, step := range steps {
			if step.Type != "tier" {
				continue
			}
			if _, ok := cfg.Tiers[step.Name]; !ok {
				return fmt.Errorf("tier %q is referenced in pipelines but not defined under tiers", step.Name)
			}
			if len(cfg.Tiers[step.Name].Services) == 0 {
				return fmt.Errorf("tier %q has no services", step.Name)
			}
		}
	}
	return nil
}

// TierServices returns services for a tier in execution order for the given phase.
func TierServices(cfg *Config, tierName string, phase string) ([]string, error) {
	tier, ok := cfg.Tiers[tierName]
	if !ok {
		return nil, fmt.Errorf("unknown tier %q", tierName)
	}
	svcs := append([]string(nil), tier.Services...)
	if phase == "down" {
		for i, j := 0, len(svcs)-1; i < j; i, j = i+1, j-1 {
			svcs[i], svcs[j] = svcs[j], svcs[i]
		}
	}
	return svcs, nil
}
