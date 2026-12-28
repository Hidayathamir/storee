package testkit

import (
	"fmt"
	"testing"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// DisposableSchema creates a private schema for an opt-in PostgreSQL test.
func DisposableSchema(t *testing.T) (*config.Config, *gorm.DB) {
	t.Helper()
	cfg := config.DisposableTestConfig(true)
	if cfg == nil {
		t.Skip("requires the disposable PostgreSQL runner")
	}
	schema := fmt.Sprintf("probe_%d", time.Now().UnixNano())
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable search_path=%s",
		cfg.GetDatabaseHost(), cfg.GetDatabasePort(), cfg.GetDatabaseUsername(), cfg.GetDatabasePassword(), cfg.GetDatabaseName(), schema)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, pool.Close()) })
	var name string
	require.NoError(t, db.Raw("SELECT current_database()").Row().Scan(&name))
	require.Equal(t, cfg.GetDatabaseName(), name)
	require.NoError(t, db.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() { require.NoError(t, db.Exec("DROP SCHEMA "+schema+" CASCADE").Error) })
	return cfg, db
}
