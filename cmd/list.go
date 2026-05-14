package cmd

import (
	"fmt"
	"sort"

	"github.com/TokiTori/anyway/internal/sources"
	"github.com/TokiTori/anyway/internal/sources/source"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list [sourceName:/path]",
	Short: "List entries",
	Args:  cobra.ExactArgs(1),
	RunE:  listCommand,
	ValidArgsFunction: func(cmd *cobra.Command, args []string, toComplete string) ([]string, cobra.ShellCompDirective) {
		comp := completion(cmd.Context(), toComplete)
		if comp == nil {
			return nil, cobra.ShellCompDirectiveNoFileComp
		}
		return comp, cobra.ShellCompDirectiveNoSpace
	},
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func listCommand(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true
	sourceName, path, err := parseSourceAndPath(args[0])
	if err != nil {
		return err
	}

	source, err := sources.LoadSourceByName(sourceName)
	if err != nil {
		return err
	}

	files, err := source.List(cmd.Context(), path)
	if err != nil {
		return err
	}

	sortFiles(files)
	printFiles(files)

	return nil
}

func printFiles(files []source.File) {
	for _, file := range files {
		kind := "f"
		if file.IsDir {
			kind = "d"
		}
		fmt.Printf("%s %s %d\n", kind, file.Name, file.Size)
	}
}

func sortFiles(files []source.File) {
	sort.Slice(files, func(i, j int) bool {
		if files[i].IsDir && !files[j].IsDir {
			return true
		}
		if !files[i].IsDir && files[j].IsDir {
			return false
		}
		return files[i].Name < files[j].Name
	})
}
