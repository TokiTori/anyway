package cmd

import (
	"fmt"
	"strings"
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
