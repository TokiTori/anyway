package cmd

import (
	"fmt"

	"github.com/TokiTori/anyway/internal/sources"
	"github.com/spf13/cobra"
)

var sourcesCmd = &cobra.Command{
	Use:   "sources",
	Short: "List sources",
	RunE:  sourceCommand,
}

func init() { rootCmd.AddCommand(sourcesCmd) }

func sourceCommand(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	sources := sources.LoadSources()
	fmt.Printf("Known sources: %d\n", len(sources))
	for _, s := range sources {
		fmt.Printf("Name: %v, type: %v\n", s.Name(), s.Type())
	}
	return nil
}
