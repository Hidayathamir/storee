package migrate

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/errkit"
	"github.com/Hidayathamir/storee/pkg/logkit"
	migrate "github.com/rubenv/sql-migrate"
	"gorm.io/gorm"
)

func Migrate(cfg *config.Config, db *gorm.DB) {
	sqlDB, err := db.DB()
	errkit.PanicIfErr(err)

	migrations := &migrate.FileMigrationSource{
		Dir: cfg.GetDatabaseMigrations(),
	}

	n, err := migrate.Exec(sqlDB, "postgres", migrations, migrate.Up)
	errkit.PanicIfErr(err)

	logkit.Logger.Infof("Applied %d migrations", n)
}
