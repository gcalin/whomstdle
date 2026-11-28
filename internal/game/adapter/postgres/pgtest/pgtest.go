// Package pgtest gives tests their own Postgres database.
package pgtest

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/url"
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
	"github.com/gcalin/whomstdle/internal/game/domain"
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

// URL is the address of the test database behind pool, for code that opens its own connection.
// It needs DATABASE_URL in the form postgres://..., not the form host=... dbname=...
func URL(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	u, err := url.Parse(pool.Config().ConnString()) // this still names the original database
	if err != nil {
		t.Fatalf("pgtest: parse DATABASE_URL: %v", err)
	}
	u.Path = "/" + pool.Config().ConnConfig.Database
	return u.String()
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

// AddPerson inserts p with all its answer columns and its hints.
func AddPerson(t *testing.T, pool *pgxpool.Pool, p domain.Person) {
	t.Helper()
	a := p.Answers
	if p.Aliases == nil {
		p.Aliases = []string{} // nil would be stored as NULL, which the table refuses
	}
	_, err := pool.Exec(context.Background(), `INSERT INTO people
		(id, name, aliases, alive, gender, field, country, birth_decade, active_era, languages, public_role, awards, hints)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`,
		p.ID, p.Name, p.Aliases,
		a[domain.Alive], a[domain.Gender], a[domain.Field], a[domain.Country], a[domain.BirthDecade],
		a[domain.ActiveEra], a[domain.Languages], a[domain.PublicRole], a[domain.Awards], p.Hints)
	if err != nil {
		t.Fatalf("pgtest: add person: %v", err)
	}
}

// Schedule makes ids[0] the person for puzzle 1, ids[1] for puzzle 2, and so on.
func Schedule(t *testing.T, pool *pgxpool.Pool, ids ...domain.PersonID) {
	t.Helper()
	for i, id := range ids {
		_, err := pool.Exec(context.Background(), "INSERT INTO puzzles (number, person_id) VALUES ($1, $2)", i+1, id)
		if err != nil {
			t.Fatalf("pgtest: schedule: %v", err)
		}
	}
}
