package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/Hidayathamir/storee/internal/config"
	"github.com/Hidayathamir/storee/pkg/logkit"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func NewDatabase(cfg *config.Config) *gorm.DB {
	username := cfg.GetDatabaseUsername()
	password := cfg.GetDatabasePassword()
	host := cfg.GetDatabaseHost()
	port := cfg.GetDatabasePort()
	database := cfg.GetDatabaseName()
	idleConnection := cfg.GetDatabasePoolIdle()
	maxConnection := cfg.GetDatabasePoolMax()
	maxLifeTimeConnection := cfg.GetDatabasePoolLifetime()

	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC", host, port, username, password, database)

	const maxAttempts = 5

	var db *gorm.DB
	var err error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:         &gormLogger{},
			TranslateError: true,
		})
		if err == nil {
			break
		}
		logkit.Logger.Warnf("database connection attempt %d/%d failed: %v", attempt, maxAttempts, err)
		time.Sleep(1 * time.Second)
	}
	if err != nil {
		logkit.Logger.Panicf("failed to connect database: %v", err)
	}

	connection, err := db.DB()
	if err != nil {
		logkit.Logger.Panicf("failed to connect database: %v", err)
	}

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if pingErr := connection.Ping(); pingErr == nil {
			break
		} else if attempt == maxAttempts {
			logkit.Logger.Panicf("failed to connect database: %v", pingErr)
		} else {
			logkit.Logger.Warnf("database ping attempt %d/%d failed: %v", attempt, maxAttempts, pingErr)
			time.Sleep(1 * time.Second)
		}
	}

	connection.SetMaxIdleConns(idleConnection)
	connection.SetMaxOpenConns(maxConnection)
	connection.SetConnMaxLifetime(time.Second * time.Duration(maxLifeTimeConnection))

	return db
}

type gormLogger struct{}

func (l *gormLogger) LogMode(level logger.LogLevel) logger.Interface {
	return l
}

func (l *gormLogger) Info(ctx context.Context, msg string, data ...any) {
	logkit.Logger.WithContext(ctx).Debugf(msg, data...)
}

func (l *gormLogger) Warn(ctx context.Context, msg string, data ...any) {
	logkit.Logger.WithContext(ctx).Warnf(msg, data...)
}

func (l *gormLogger) Error(ctx context.Context, msg string, data ...any) {
	logkit.Logger.WithContext(ctx).Errorf(msg, data...)
}

func (l *gormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	sql, rows := fc()
	entry := logkit.Logger.WithContext(ctx).WithFields(logrus.Fields{
		"elapsed": time.Since(begin),
		"rows":    rows,
	})

	if err != nil {
		entry.Error(sql)
	} else {
		entry.Debug(sql)
	}
}
