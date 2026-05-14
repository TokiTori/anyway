package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/TokiTori/anyway/internal/sources"
	"github.com/TokiTori/anyway/internal/sources/source"
)

func parseSourceAndPath(arg string) (sourceName, path string, err error) {
	parts := strings.SplitN(arg, ":", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid argument format, expected sourceName:/path")
	}
	if parts[0] == "" {
		return "", "", fmt.Errorf("source name cannot be empty")
	}
	if parts[1] == "" {
		return "", "", fmt.Errorf("path cannot be empty")
	}
	return parts[0], parts[1], nil
}

func completion(ctx context.Context, toComplete string) []string {
	if index := strings.Index(toComplete, ":"); index != -1 {
		sourceName := toComplete[:index]
		path := toComplete[index+1:]
		if path == "" {
			path = "/"
		}

		dir := path
		lastEntry := ""
		if !strings.HasSuffix(path, "/") {
			dir = path[:strings.LastIndex(path, "/")+1]
			lastEntry = path[strings.LastIndex(path, "/")+1:]
		}

		src, err := sources.LoadSourceByName(sourceName)
		if err != nil {
			return nil
		}

		files, err := src.List(ctx, dir)
		if err != nil {
			return nil
		}

		// If prefix exactly matches a directory, list its children instead
		for _, file := range files {
			if file.Name == lastEntry && file.IsDir {
				return listPath(ctx, src, path+"/")
			}
		}

		completions := make([]string, 0, len(files))
		for _, file := range files {
			if strings.HasPrefix(file.Name, lastEntry) {
				completions = append(completions, sourceName+":"+dir+file.Name)
			}
		}
		return completions
	}

	// List sources - if typed text exactly matches a source, show its root contents
	sources := sources.LoadSources()
	for _, s := range sources {
		if s.Name() == toComplete {
			return listPath(ctx, s, "/")
		}
	}

	// Prepare list of sources that match the prefix
	names := make([]string, 0, len(sources))
	for _, s := range sources {
		if strings.HasPrefix(s.Name(), toComplete) {
			names = append(names, s.Name())
		}
	}
	return names
}

func listPath(ctx context.Context, s source.Source, path string) []string {
	files, err := s.List(ctx, path)
	if err != nil {
		return nil
	}
	completions := make([]string, 0, len(files))
	for _, f := range files {
		completions = append(completions, s.Name()+":"+path+f.Name)
	}
	return completions
}
