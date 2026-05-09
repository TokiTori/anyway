package cmd

import (
	"context"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use: "anyway",
	PersistentPreRun: func(cmd *cobra.Command, args []string) {
		cmd.SetContext(context.Background())
	},
}

func Execute(version string) {
	rootCmd.Version = version
	rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().String("config", "config.yaml", "path to config file")
}
