package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v6/plumbing/format/gitignore"
	"github.com/scornet256/go-logger"
)

// patterns of the user's global gitignore; go-git only reads the ignore files of the repository
var globalExcludes []gitignore.Pattern

// path of the global gitignore: core.excludesFile, else git's default location
func globalIgnorePath(ctx context.Context) string {
	cmd := exec.CommandContext(ctx, "git", "config", "--type=path", "--get", "core.excludesFile")
	cmd.Dir = os.TempDir() // outside any repository
	if out, err := cmd.Output(); err == nil {
		return strings.TrimSpace(string(out))
	}

	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		configHome = filepath.Join(homeDir, ".config")
	}
	return filepath.Join(configHome, "git", "ignore")
}

// load the global gitignore patterns; a missing file means there are none
func loadGlobalExcludes(ctx context.Context) []gitignore.Pattern {
	path := globalIgnorePath(ctx)
	if path == "" {
		return nil
	}

	data, err := os.ReadFile(path) //nolint:gosec // the user's own git config names this file
	if err != nil {
		if !os.IsNotExist(err) {
			logger.Print("WARNING: failed to read the global gitignore", err)
		}
		return nil
	}

	var patterns []gitignore.Pattern
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSuffix(line, "\r")
		if strings.TrimSpace(line) != "" && !strings.HasPrefix(line, "#") {
			patterns = append(patterns, gitignore.ParsePattern(line, nil))
		}
	}
	return patterns
}
