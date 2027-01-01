package testkit

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/stretchr/testify/require"
)

// DisposableStorage returns a config that points at the MinIO of the local
// disposable project. It skips the test unless PROBE_S3=1. The root argument
// is the relative path from the test package to the repository root.
func DisposableStorage(t *testing.T, root string) *config.Config {
	t.Helper()
	if !config.StorageProbeEnabled() {
		t.Skip("requires the disposable MinIO probe")
	}
	cfg := config.DisposableTestConfig(false)
	if cfg == nil {
		t.Skip("requires a disposable test project")
	}
	port, err := exec.Command("docker", "--context", "default", "compose", "-p", cfg.GetDatabaseName(),
		"-f", filepath.Join(root, "docker-compose.yml"), "-f", filepath.Join(root, "docker-compose.e2e.yml"), "port", "minio", "9000").Output()
	require.NoError(t, err)
	require.Equal(t, "127.0.0.1:19100", strings.TrimSpace(string(port)))
	cfg.Set(config.AWSBaseEndpoint, "http://127.0.0.1:19100")
	cfg.Set(config.AWSExternalEndpoint, "")
	return cfg
}
