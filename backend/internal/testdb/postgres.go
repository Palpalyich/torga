//go:build integration

// Package testdb provides isolated PostgreSQL schemas for integration tests.
package testdb

import (
	"context"
	"errors"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"torga/backend/internal/database"
)

func Open(t *testing.T, migrations string) *pgxpool.Pool {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to a temporary local *_test PostgreSQL database")
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal("invalid TEST_DATABASE_URL")
	}
	host := net.ParseIP(cfg.ConnConfig.Host)
	if host == nil || !host.IsLoopback() || !strings.HasSuffix(cfg.ConnConfig.Database, "_test") ||
		len(cfg.ConnConfig.Fallbacks) != 0 {
		t.Fatal("TEST_DATABASE_URL must use a loopback IP and a *_test database, with sslmode explicitly set")
	}
	t.Setenv("MIGRATIONS_DIR", migrations)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	admin, err := pgx.ConnectConfig(ctx, cfg.ConnConfig)
	if err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{"test_" + strings.ReplaceAll(uuid.NewString(), "-", "")}.Sanitize()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_, dropErr := admin.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE")
		if err := errors.Join(dropErr, admin.Close(ctx)); err != nil {
			t.Error(err)
		}
	})
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(db.Close)
	if err := database.Migrate(ctx, db); err != nil {
		t.Fatal(err)
	}
	return db
}
