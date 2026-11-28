// Package pgtest gives tests their own Postgres database.
package pgtest

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/migrations"
)

const prefix = "whomstdle_test_"

var dropOldOnce sync.Once

// New creates a new database next to DATABASE_URL, runs the migrations and returns a pool for it.
// The database is dropped when the test ends. New fails the test when DATABASE_URL is not set
// or the server cannot be reached.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		t.Fatal(unreachable(errors.New("DATABASE_URL is not set")))
	}
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(unreachable(err))
	}
	defer func() { _ = admin.Close(ctx) }()

	dropOldOnce.Do(func() { dropOldDatabases(ctx, t, admin) })

	name := fmt.Sprintf("%s%d_%d", prefix, time.Now().Unix(), rand.Int64())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("pgtest: create database: %v", err)
	}
	t.Cleanup(func() { dropDatabase(t, name, url) })

	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatalf("pgtest: parse DATABASE_URL: %v", err)
	}
	config.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatalf("pgtest: open pool: %v", err)
	}
	// Registered after the drop above, so it runs first: the pool closes before the database is dropped.
	t.Cleanup(pool.Close)

	if err := migrations.Up(ctx, stdlib.OpenDBFromPool(pool)); err != nil {
		t.Fatalf("pgtest: migrate: %v", err)
	}
	return pool
}

func unreachable(err error) string {
	return fmt.Sprintf("pgtest: cannot reach Postgres at DATABASE_URL (%v). Start Postgres (brew services start postgresql@19) and see README → Database.", err)
}

func dropDatabase(t *testing.T, name, url string) {
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Errorf("pgtest: %s was not dropped: %v", name, err)
		return
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
		t.Errorf("pgtest: %s was not dropped: %v", name, err)
	}
}

// dropOldDatabases removes test databases left by killed test runs.
// Only databases older than one hour go: other packages may be using the newer ones.
func dropOldDatabases(ctx context.Context, t *testing.T, admin *pgx.Conn) {
	rows, err := admin.Query(ctx, `SELECT datname FROM pg_database WHERE datname LIKE 'whomstdle\_test\_%'`)
	if err != nil {
		t.Fatalf("pgtest: list old databases: %v", err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("pgtest: list old databases: %v", err)
	}
	oneHourAgo := time.Now().Add(-time.Hour).Unix()
	for _, name := range names {
		unix, _, _ := strings.Cut(strings.TrimPrefix(name, prefix), "_")
		seconds, err := strconv.ParseInt(unix, 10, 64)
		if err == nil && seconds < oneHourAgo {
			_, _ = admin.Exec(ctx, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)")
		}
	}
}
