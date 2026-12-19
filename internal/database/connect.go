// Package database provides PostgreSQL connection and migration utilities.
package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/it-mentor-community-platform/api-tests-runner/internal/config"
	"github.com/it-mentor-community-platform/api-tests-runner/internal/logger"
)

func ConnectionPool() (*pgxpool.Pool, error) {
	logger.Info("Acquiring database connection pool")

	dbPool, err := pgxpool.New(context.Background(), dbURL())

	if err != nil {
		return nil, fmt.Errorf("failed to acquire database connection pool: %w", err)
	}

	logger.Info("Database connection pool acquired successfully")

	return dbPool, nil
}

func dbURL() string {
	cfg := config.Get()

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable&search_path=%s",
		cfg.PostgresUsername,
		cfg.PostgresPassword,
		cfg.PostgresHost,
		cfg.PostgresPort,
		cfg.PostgresDB,
		cfg.PostgresSchema,
	)
}
