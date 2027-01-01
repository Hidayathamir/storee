package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCheckHostPorts(t *testing.T) {
	for _, test := range []struct {
		mapping string
		wrong   bool
	}{
		{`ports: ["127.0.0.1:13001:3000"]`, false},
		{`- "${APP_PORT:-23001}:3000"`, false},
		{`- "32767:3000"`, false},
		{`- "3000:60000"`, false},
		{`- "32768:3000"`, true},
		{`- "127.0.0.1:${DB_HOST_PORT:-35432}:5432"`, true},
		{`ports: !override ["127.0.0.1:13001:3000", "127.0.0.1:39100:9000/tcp"]`, true},
	} {
		dir := t.TempDir()
		require.NoError(t, os.WriteFile(filepath.Join(dir, "docker-compose.e2e.yml"), []byte(test.mapping+"\n"), 0o600))
		if test.wrong {
			require.Len(t, checkHostPorts(dir), 1, test.mapping)
		} else {
			require.Empty(t, checkHostPorts(dir), test.mapping)
		}
	}
}
