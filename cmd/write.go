package cmd

import (
	"fmt"

	"github.com/TokiTori/anyway/internal/sources"
	"github.com/spf13/cobra"
)

var writeCmd = &cobra.Command{
	Use:   "write [sourceName:/path]",
	Short: "Write file",
	RunE:  writeCommand,
}

func init() {
	rootCmd.AddCommand(writeCmd)
}

func writeCommand(cmd *cobra.Command, args []string) error {
	sourceName, path, err := parseSourceAndPath(args[0])
	if err != nil {
		return err
	}

	source, err := sources.LoadSourceByName(sourceName)
	if err != nil {
		return err
	}

	dataToWrite := args[1]
	bytesWrote, err := source.Write(cmd.Context(), path, []byte(dataToWrite))
	if err != nil {
		return err
	}
	fmt.Printf("Wrote %d bytes\n", bytesWrote)
	return nil
}
