package cli

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/hanapedia/nixos-gitops/pkg/version"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Run: func(cmd *cobra.Command, _ []string) {
		fmt.Printf("%s (commit %s, built %s)\n", version.Version, version.Commit, version.BuildDate)
	},
}
