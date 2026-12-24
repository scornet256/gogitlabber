package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v6"
)

func TestGlobalExcludes(t *testing.T) {
	tests := map[string]string{
		"core.excludesFile": "custom-ignore",
		"default location":  filepath.Join(".config", "git", "ignore"),
	}

	for name, ignoreFile := range tests {
		t.Run(name, func(t *testing.T) {
			_, clone := gitFixture(t)
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("XDG_CONFIG_HOME", "")
			gitConfig := filepath.Join(home, ".gitconfig")
			t.Setenv("GIT_CONFIG_GLOBAL", gitConfig)

			content := ""
			if name == "core.excludesFile" {
				content = "[core]\n\texcludesFile = ~/custom-ignore\n"
			}
			writeFile(t, gitConfig, content)
			writeFile(t, filepath.Join(home, ignoreFile), "# editors\n*.swp\n")
			writeFile(t, filepath.Join(clone, "notes.swp"), "x")

			globalExcludes = loadGlobalExcludes(context.Background())
			t.Cleanup(func() { globalExcludes = nil })
			if !isClean(t, clone) {
				t.Error("globally ignored file makes the repository dirty")
			}

			writeFile(t, filepath.Join(clone, "notes.txt"), "x")
			if isClean(t, clone) {
				t.Error("untracked file is not reported")
			}
		})
	}
}

func TestGlobalExcludesMissingFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	if got := loadGlobalExcludes(context.Background()); len(got) != 0 {
		t.Errorf("got %d patterns, want none", len(got))
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func isClean(t *testing.T, dir string) bool {
	t.Helper()
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = repo.Close() }()
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	worktree.Excludes = globalExcludes
	status, err := worktree.Status()
	if err != nil {
		t.Fatal(err)
	}
	return status.IsClean()
}
