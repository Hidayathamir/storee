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

func TestMergeAgentsKeepsOneRuleBlock(t *testing.T) {
	block := func(rules string) string { return agentsStart + "\n" + rules + "\n" + agentsEnd }
	template := "# Template\n" + block("new rule") + "\ntemplate prose\n"
	for name, target := range map[string]string{
		"one block":               "# Mine\n\n" + block("old rule") + "\n\nmy prose\n",
		"many blocks":             "# Mine\n\n" + block("old rule") + "\n\nmy prose\n\n" + block("old rule") + "\n\n" + block("old rule") + "\n",
		"single end before block": "# Mine\n\nmy prose\n" + agentsEnd + "\n\n" + block("old rule") + "\n\n" + block("old rule") + "\n",
		"single start at the end": "# Mine\n\n" + block("old rule") + "\n\nmy prose\n" + agentsStart + "\n",
		"no block":                "# Mine\n\nmy prose\n",
		"only a single end":       "# Mine\n\nmy prose\n" + agentsEnd + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			merged, _ := mergeAgents(target, template)
			require.Equal(t, 1, strings.Count(merged, agentsStart), merged)
			require.Equal(t, 1, strings.Count(merged, agentsEnd), merged)
			require.Contains(t, merged, block("new rule"))
			require.Contains(t, merged, "my prose")
			require.NotContains(t, merged, "old rule")
			require.NotContains(t, merged, "template prose")
			again, _ := mergeAgents(merged, template)
			require.Equal(t, merged, again, "a second sync must change nothing")
		})
	}
}
