package checkhooks_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const makefile = `add-func-name format:
	@sed -i 's/unformatted/formatted/' internal/a.go
lint go-test check-rules:
	@true
`

// TestPreCommitRefusesUnformattedCode commits in each way that git offers, because each way
// gives the hook another index path.
func TestPreCommitRefusesUnformattedCode(t *testing.T) {
	hook, err := os.ReadFile("../../.githooks/pre-commit")
	require.NoError(t, err)
	for name, commit := range map[string][]string{
		"staged": {"commit", "-m", "x"},
		"all":    {"commit", "-a", "-m", "x"},
		"path":   {"commit", "-m", "x", "internal/a.go"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(path, text string, mode os.FileMode) {
				full := filepath.Join(dir, path)
				require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
				require.NoError(t, os.WriteFile(full, []byte(text), mode))
			}
			git := func(args ...string) (string, error) {
				cmd := exec.Command("git", args...)
				cmd.Dir, cmd.Env = dir, cleanEnv()
				out, err := cmd.CombinedOutput()
				return string(out), err
			}
			write("Makefile", makefile, 0o644)
			write(".githooks/pre-commit", string(hook), 0o755)
			for _, path := range []string{"internal/a.go", "pkg/b.go", "cmd/c.go", "test/d.go"} {
				write(path, "package a // formatted\n", 0o644)
			}
			for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"commit", "-q", "-m", "first"}, {"config", "core.hooksPath", ".githooks"}} {
				out, err := git(args...)
				require.NoError(t, err, out)
			}

			write("internal/a.go", "package a // unformatted new\n", 0o644)
			if name == "staged" {
				_, err = git("add", "-A")
				require.NoError(t, err)
			}
			out, err := git(commit...)
			require.Error(t, err, "the hook must refuse unformatted code: %s", out)
			require.Contains(t, out, "+package a // formatted new")

			write("internal/a.go", "package a // formatted new\n", 0o644)
			if name == "staged" {
				_, err = git("add", "-A")
				require.NoError(t, err)
			}
			out, err = git(commit...)
			require.NoError(t, err, out)
		})
	}
}

// cleanEnv removes the variables that git gives to a hook, because this test also runs inside
// the hooks of the project.
func cleanEnv() []string {
	env := []string{
		"GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com",
	}
	for _, item := range os.Environ() {
		if !strings.HasPrefix(item, "GIT_") && !strings.HasPrefix(item, "MAKE") && !strings.HasPrefix(item, "MFLAGS") {
			env = append(env, item)
		}
	}
	return env
}
