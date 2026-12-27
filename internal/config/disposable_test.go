package config_test

import (
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/stretchr/testify/require"
)

func TestDisposableTestConfig(t *testing.T) {
	t.Setenv("E2E_DISPOSABLE", "")
	require.Nil(t, config.DisposableTestConfig(false))
	t.Setenv("E2E_DISPOSABLE", "1")
	t.Setenv("PROBE_PG", "0")
	require.Nil(t, config.DisposableTestConfig(true))
	t.Setenv("E2E_RUN_ID", "0123456789abcdef")
	t.Setenv("COMPOSE_PROJECT_NAME", "shared")
	require.Panics(t, func() { config.DisposableTestConfig(false) })
	t.Setenv("COMPOSE_PROJECT_NAME", "e2e_0123456789abcdef")
	t.Setenv("DATABASE_NAME", "shared")
	t.Setenv("REDIS_HOST", "shared")
	cfg := config.DisposableTestConfig(false)
	require.Equal(t, "e2e_0123456789abcdef", cfg.GetDatabaseName())
	require.Equal(t, "127.0.0.1:36379", cfg.GetRedisAddr())
}
