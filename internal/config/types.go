package config

import "time"

// Config is the root configuration contract for dzero v1.
type Config struct {
	SchemaVersion string          `mapstructure:"schema_version"`
	Lab           LabConfig       `mapstructure:"lab"`
	Client        ClientConfig    `mapstructure:"client"`
	Command       CommandConfig   `mapstructure:"command"`
	Tiers         map[string]Tier `mapstructure:"tiers"`
	Hooks         HooksConfig     `mapstructure:"hooks"`
	Notify        NotifyConfig    `mapstructure:"notify"`
	Pipelines     PipelinesConfig `mapstructure:"pipelines"`
	Retry         RetryConfig     `mapstructure:"retry"`
	Run           RunConfig       `mapstructure:"run"`
}

type LabConfig struct {
	Name        string `mapstructure:"name"`
	Environment string `mapstructure:"environment"`
	Description string `mapstructure:"description"`
}

type Tier struct {
	Services []string `mapstructure:"services"`
}

type ClientConfig struct {
	ID string `mapstructure:"id"`
}

type CommandConfig struct {
	// Program is the external CLI invoked as: <program> <down|up> <service-name>
	Program string `mapstructure:"program"`
}

type HooksConfig struct {
	PreDown  string `mapstructure:"pre-down"`
	PostDown string `mapstructure:"post-down"`
	PreUp    string `mapstructure:"pre-up"`
	PostUp   string `mapstructure:"post-up"`
	OnError  string `mapstructure:"on-error"`
}

type NotifyConfig struct {
	Slack   ChannelConfig `mapstructure:"slack"`
	Discord ChannelConfig `mapstructure:"discord"`
}

type ChannelConfig struct {
	Enabled    bool   `mapstructure:"enabled"`
	WebhookURL string `mapstructure:"webhook_url"`
}

type PipelinesConfig struct {
	Down []PipelineStep `mapstructure:"down"`
	Up   []PipelineStep `mapstructure:"up"`
}

// PipelineStep is one entry in pipelines.down or pipelines.up.
type PipelineStep struct {
	Ref      string
	Type     string // service, tier, compose, custom
	Name     string
	Custom   string
	PreStep  string `mapstructure:"pre"`
	PostStep string `mapstructure:"post"`
	// ComposeFile is set for compose map steps (compose: path).
	ComposeFile string
}

type RetryConfig struct {
	Attempts int           `mapstructure:"attempts"`
	Delay    time.Duration `mapstructure:"delay"`
}

type RunConfig struct {
	Mode              string        `mapstructure:"mode"`
	Timeout           time.Duration `mapstructure:"timeout"`
	WorkerConcurrency int           `mapstructure:"worker_concurrency"`
	OperationTimeout  time.Duration `mapstructure:"operation_timeout"`
}
