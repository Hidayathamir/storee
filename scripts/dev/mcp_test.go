// Package dev_test covers the development helper scripts.
package dev_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAgentToolsUseDevelopmentPorts(t *testing.T) {
	compose, err := os.ReadFile("../../docker-compose.dev.yml")
	require.NoError(t, err)
	published := func(variable string) string {
		match := regexp.MustCompile(`\$\{` + variable + `:-(\d+)\}`).FindSubmatch(compose)
		require.NotNil(t, match)
		return string(match[1])
	}
	bin, temp := t.TempDir(), t.TempDir()
	// The reason npx is replaced is because the test needs only the target address that each tool would receive.
	fake := "#!/bin/sh\necho \"brokers=$KAFKA_BROKERS\"\nfor last do :; done\ncase $last in *.toml) cat \"$last\";; esac\n"
	require.NoError(t, os.WriteFile(filepath.Join(bin, "npx"), []byte(fake), 0o755))
	run := func(tool string, env ...string) string {
		cmd := exec.Command("bash", "mcp.sh", tool)
		cmd.Env = append([]string{"PATH=" + bin + ":" + os.Getenv("PATH"), "TMPDIR=" + temp}, env...)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	require.Contains(t, run("dbhub"), "@localhost:"+published("DB_HOST_PORT")+"/")
	require.Contains(t, run("dbhub", "DB_HOST_PORT=35432"), "@localhost:35432/")
	require.Contains(t, run("kafka"), "brokers=localhost:"+published("KAFKA_HOST_PORT")+"\n")
	require.Contains(t, run("kafka", "KAFKA_HOST_PORT=39093"), "brokers=localhost:39093\n")
}
