package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSyncedMakefileHasEveryRule(t *testing.T) {
	template, err := os.ReadFile("../../Makefile")
	require.NoError(t, err)
	merged, missing := mergeMakefileTargets("run:\n\techo run\n", string(template))
	require.Empty(t, missing)
	for _, name := range makeTargets {
		require.True(t, hasTarget(merged, name), name)
	}
	for _, name := range makeVariables {
		require.NotEmpty(t, variableLine(merged, name), name)
	}
	again, _ := mergeMakefileTargets(merged, string(template))
	require.Equal(t, merged, again, "a second sync must add nothing")

	// The reason a real clone is used is because any make command must turn the hooks on there.
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Makefile"), []byte(merged), 0o644))
	run := func(name string, args ...string) string {
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(entry, "GIT_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	run("git", "init", "-q")
	run("make", "run")
	require.Equal(t, ".githooks\n", run("git", "config", "--local", "core.hooksPath"))
}
