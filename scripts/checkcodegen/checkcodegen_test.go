// Package checkcodegen_test covers the `make check-codegen` gate.
package checkcodegen_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckCodegenSeesEveryChange(t *testing.T) {
	makefile, err := os.ReadFile("../../Makefile")
	require.NoError(t, err)
	for name, test := range map[string]struct {
		generate string
		reported string
	}{
		"identical": {"echo one > internal/mock/One.go; echo two > internal/mock/Two.go", ""},
		"added":     {"echo one > internal/mock/One.go; echo two > internal/mock/Two.go; echo new > internal/mock/New.go", "?? internal/mock/New.go"},
		"changed":   {"echo one > internal/mock/One.go; echo other > internal/mock/Two.go", " M internal/mock/Two.go"},
		"deleted":   {"echo one > internal/mock/One.go", " D internal/mock/Two.go"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			write := func(path, content string) {
				mode := os.FileMode(0o644)
				if filepath.Dir(path) == "bin" {
					mode = 0o755
				}
				path = filepath.Join(dir, path)
				require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
				require.NoError(t, os.WriteFile(path, []byte(content), mode))
			}
			write("Makefile", string(makefile))
			write("internal/mock/One.go", "one\n")
			write("internal/mock/Two.go", "two\n")
			write("api/swagger.json", "docs\n")
			// The reason fake tools are used is because only the comparison is under test, not the generators.
			write("bin/go", "#!/bin/sh\ncase \"$1 $3\" in\n'version '*swag) echo 'mod x v1.16.6';;\n'version '*moq) echo 'mod x v0.8.1';;\n*) mkdir -p internal/mock; "+test.generate+";;\nesac\n")
			write("bin/swag", "#!/bin/sh\nmkdir -p api; echo docs > api/swagger.json\n")
			write("bin/moq", "#!/bin/sh\n")
			run := func(name string, args ...string) (string, error) {
				cmd := exec.Command(name, args...)
				cmd.Dir = dir
				cmd.Env = append(withoutGit(os.Environ()), "PATH="+filepath.Join(dir, "bin")+":"+os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "MAKEFLAGS=")
				out, err := cmd.CombinedOutput()
				return string(out), err
			}
			for _, args := range [][]string{{"init", "-q"}, {"add", "internal", "api"}, {"-c", "user.name=t", "-c", "user.email=t@example.com", "commit", "-qm", "chore: fixture"}} {
				out, err := run("git", args...)
				require.NoError(t, err, out)
			}
			out, err := run("make", "check-codegen")
			if test.reported == "" {
				require.NoError(t, err, out)
				return
			}
			require.Error(t, err, out)
			require.Contains(t, out, test.reported+"\n❌ generated code is stale")
		})
	}
}

// withoutGit drops the variables that a git hook sets, because they would point
// the fixture commands at the real repository.
func withoutGit(env []string) []string {
	return slices.DeleteFunc(env, func(entry string) bool { return strings.HasPrefix(entry, "GIT_") })
}
