package main

import (
	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/internal/provider"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/Hidayathamir/storee/pkg/migrate"
	"github.com/Hidayathamir/storee/pkg/validatorkit"
)

func main() {
	cfg := config.NewConfig()
	logkit.SetupLogger(cfg)
	validatorkit.SetupValidator(cfg)

	db := provider.NewDatabase(cfg)

	migrate.Migrate(cfg, db)
}
