package cli

import (
	"log/slog"

	"github.com/hanapedia/nixos-gitops/internal/agent"
	"github.com/hanapedia/nixos-gitops/pkg/config"
	"github.com/spf13/cobra"
)

var (
	cfgPath  string
	logLevel string
)

var rootCmd = &cobra.Command{
	Use:   "nixgitopsd",
	Short: "NixOS GitOps agent",
}

func Execute() {
	_ = rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgPath, "config", "/etc/nixgitops/config.yaml", "path to config file")
	rootCmd.PersistentFlags().StringVar(&logLevel, "log-level", "info", "log level")

	rootCmd.AddCommand(daemonCmd, versionCmd)
}

func loadAgent() (*agent.Agent, error) {
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return nil, err
	}
	logger := slog.Default()
	return agent.New(cfg, logger), nil
}
