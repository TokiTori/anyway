package cmd

import (
	"fmt"

	"github.com/TokiTori/anyway/internal/sources"
	"github.com/spf13/cobra"
)

var readCmd = &cobra.Command{
	Use:   "read [sourceName:/path]",
	Short: "Read file",
	RunE:  readCommand,
}

func init() {
	rootCmd.AddCommand(readCmd)
}

func readCommand(cmd *cobra.Command, args []string) error {
	sourceName, path, err := parseSourceAndPath(args[0])
	if err != nil {
		return err
	}

	source, err := sources.LoadSourceByName(sourceName)
	if err != nil {
		return err
	}
	data, err := source.Read(cmd.Context(), path)
	if err != nil {
		return err
	}
	fmt.Print(string(data))
	return nil
}
