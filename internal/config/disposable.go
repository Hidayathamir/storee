package config

import (
	"os"
	"strings"
)

// DisposableTestConfig pins live tests to the unique stores created by the isolated runner.
func DisposableTestConfig(probe bool) *Config {
	if os.Getenv("E2E_DISPOSABLE") != "1" || (probe && os.Getenv("PROBE_PG") != "1") {
		return nil
	}
	id := os.Getenv("E2E_RUN_ID")
	if len(id) != 16 || strings.Trim(id, "0123456789abcdef") != "" || os.Getenv("COMPOSE_PROJECT_NAME") != "e2e_"+id {
		panic("BLOCKED: no isolated test project")
	}
	cfg := NewConfig()
	cfg.SetDatabaseHost("127.0.0.1")
	cfg.SetDatabasePort(35432)
	cfg.Set(DatabaseName, "e2e_"+id)
	cfg.Set(DatabaseUsername, "postgres")
	cfg.Set(DatabasePassword, id)
	cfg.SetRedisHost("127.0.0.1")
	cfg.SetRedisPort(36379)
	cfg.Set(RedisUsername, "")
	cfg.Set(RedisPassword, id)
	cfg.Set(RedisDB, 0)
	return cfg
}

// StorageProbeEnabled reports whether tests may use the disposable MinIO.
func StorageProbeEnabled() bool {
	return os.Getenv("PROBE_S3") == "1"
}

// SearchProbeEnabled reports whether tests may use the disposable
// Elasticsearch on its fixed loopback port.
func SearchProbeEnabled() bool {
	return os.Getenv("PROBE_ES") == "1"
}
