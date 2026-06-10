package database

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/KoAt-DEV/eshopr/internal/config"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Database struct {
	*sqlx.DB
	logger *slog.Logger
}

func NewDatabase(cfg *config.Config, logger *slog.Logger) (*Database, error) {
	db, err := sqlx.Open("postgres", cfg.Postgres.URL)
	if err != nil {
		return nil, fmt.Errorf("NewDatabase: open: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(time.Minute)
	db.SetConnMaxIdleTime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("NewDatabase: ping : %w", err)
	}

	logger.Info("database connected successfully",
		"host", cfg.Postgres.Host,
		"port", cfg.Postgres.Port,
		"name", cfg.Postgres.DBName,
		"max_open_conns", 25,
	)

	return &Database{DB: db, logger: logger}, nil
}

func (d *Database) Shutdown(ctx context.Context) error {
	if err := d.Close(); err != nil {
		return fmt.Errorf("Database.Shutdown: %w", err)
	}

	d.logger.Info("database connection closed gracefully")
	return nil
}
