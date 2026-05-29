package cli

import (
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var cfgFile string

// Execute runs the root command tree.
func Execute() error {
	return newRootCmd().Execute()
}

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "dzero",
		Short: "Declarative Docker Compose workload shutdown and startup",
		Long: `dzero runs ordered down/up pipelines from configuration (YAML),
so operators can stop and start Compose stack services and tiers via an external CLI (command.program) in a safe, repeatable way.`,
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file path (default: ./dzero.yaml)")
	cobra.OnInitialize(initConfig)

	rootCmd.Version = Version
	rootCmd.SetVersionTemplate("{{.Version}}\n")

	rootCmd.AddCommand(
		newAnalyzeCmd(),
		newDownCmd(),
		newUpCmd(),
		newResetCmd(),
		newVersionCmd(),
	)

	return rootCmd
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		viper.AddConfigPath(".")
		viper.SetConfigName("dzero")
		viper.SetConfigType("yaml")
	}

	viper.SetEnvPrefix("DZERO")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if errors.As(err, &notFound) {
			return
		}
		_, _ = fmt.Fprintln(os.Stderr, "config:", err)
	}
}
