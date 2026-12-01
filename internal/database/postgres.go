package database

import (
	"fmt"
	stdlog "log"
	"os"
	"time"

	"github.com/pressly/goose/v3"
	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/internal/config"
	"github.com/yerbolatkerimbayevvv-debug/lms-main-service/migrations"
)

const (
	connectAttempts = 10
	connectDelay    = 2 * time.Second
)

// Connect opens gorm connection. Postgres in docker can start a bit later
// than the app, so we try several times.
func Connect(cfg *config.Config, log *logrus.Logger) (*gorm.DB, error) {
	gormLog := gormlogger.New(
		stdlog.New(os.Stdout, "", stdlog.LstdFlags),
		gormlogger.Config{
			SlowThreshold:             time.Second,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
		},
	)

	var (
		db  *gorm.DB
		err error
	)
	for i := 1; i <= connectAttempts; i++ {
		db, err = gorm.Open(postgres.Open(cfg.DSN()), &gorm.Config{Logger: gormLog})
		if err == nil {
			log.Info("Connected to PostgreSQL")
			return db, nil
		}
		log.Warnf("database is not ready (attempt %d/%d): %v", i, connectAttempts, err)
		time.Sleep(connectDelay)
	}

	return nil, fmt.Errorf("connect to postgres: %w", err)
}

// Migrate applies all goose migrations embedded into the binary.
func Migrate(db *gorm.DB) error {
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}

	return goose.Up(sqlDB, ".")
}
