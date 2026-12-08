// Package testdb gives integration tests their own fresh, seeded database.
//
// TEST_DATABASE_URL points to any database on the test server (e.g. the one
// from docker compose). Setup uses it only as an admin connection to create a
// separate database per test package, so packages can run in parallel and
// never touch development data.
package testdb

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoDatabase means TEST_DATABASE_URL is not set: integration tests skip.
var ErrNoDatabase = errors.New("TEST_DATABASE_URL is not set")

// Setup creates the database "residences_test_<name>" (dropping any previous
// one), applies the real schema and the test seed, and returns a pool on it.
// The returned cleanup closes the pool and drops the database.
func Setup(name string) (*pgxpool.Pool, func(), error) {
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		return nil, nil, ErrNoDatabase
	}
	ctx := context.Background()
	dbName := pgx.Identifier{"residences_test_" + name}.Sanitize()

	admin, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to test server: %w", err)
	}
	// CREATE/DROP DATABASE cannot take $1 parameters; the name is built
	// from a constant in the test code and quoted with Sanitize.
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+dbName+" WITH (FORCE)"); err != nil {
		admin.Close(ctx)
		return nil, nil, fmt.Errorf("drop test database: %w", err)
	}
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+dbName); err != nil {
		admin.Close(ctx)
		return nil, nil, fmt.Errorf("create test database: %w", err)
	}

	cfg, err := pgxpool.ParseConfig(adminURL)
	if err != nil {
		admin.Close(ctx)
		return nil, nil, err
	}
	cfg.ConnConfig.Database = "residences_test_" + name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		admin.Close(ctx)
		return nil, nil, err
	}

	cleanup := func() {
		pool.Close()
		_, _ = admin.Exec(context.Background(), "DROP DATABASE IF EXISTS "+dbName+" WITH (FORCE)")
		admin.Close(context.Background())
	}

	// The same schema file as production, so tests check the real constraints and indexes.
	for _, file := range []string{schemaPath(), seedPath()} {
		sql, err := os.ReadFile(file)
		if err != nil {
			cleanup()
			return nil, nil, err
		}
		if _, err := pool.Exec(ctx, string(sql)); err != nil {
			cleanup()
			return nil, nil, fmt.Errorf("load %s: %w", filepath.Base(file), err)
		}
	}

	return pool, cleanup, nil
}

// dir is the folder of this file, so paths work from any test package.
func dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(file)
}

func schemaPath() string { return filepath.Join(dir(), "..", "..", "db", "init", "001_schema.sql") }
func seedPath() string   { return filepath.Join(dir(), "seed.sql") }
