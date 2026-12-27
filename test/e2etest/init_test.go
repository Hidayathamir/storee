package e2etest

import (
	"context"
	"os"
	"testing"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
	"gorm.io/gorm"
)

var db *gorm.DB

var cfg *config.Config

// TestMain admits only the isolated stack provisioned by the e2e runner.
func TestMain(m *testing.M) {
	cfg = config.DisposableTestConfig(false)
	if cfg == nil {
		return
	}
	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)
	client := provider.NewRedisClient(cfg)
	owner, err := client.Get(context.Background(), "e2e:owner").Result()
	if err != nil || owner != cfg.GetDatabaseName() {
		panic("BLOCKED: Redis does not belong to this test run")
	}
	_ = client.Close()
	db = provider.NewDatabase(cfg)
	var name string
	if err := db.Raw("SELECT current_database()").Row().Scan(&name); err != nil || name != owner {
		panic("BLOCKED: database does not belong to this test run")
	}
	code := m.Run()

	os.Exit(code)
}
