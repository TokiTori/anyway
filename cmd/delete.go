package cmd

import (
	"github.com/TokiTori/anyway/internal/sources"
	"github.com/spf13/cobra"
)

var deleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete file",
	RunE:  deleteCommand,
}

func init() {
	rootCmd.AddCommand(deleteCmd)
}

func deleteCommand(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	sourceName, path, err := parseSourceAndPath(args[0])

	source, err := sources.LoadSourceByName(sourceName)
	if err != nil {
		return err
	}
	err = source.Delete(cmd.Context(), path)
	if err != nil {
		return err
	}
	return nil
}
