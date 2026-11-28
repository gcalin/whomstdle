package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

const testFile = "testdata/people.csv"

var now = domain.Start(1).Add(12 * time.Hour)

func TestRunImportsTwice(t *testing.T) {
	pool := pgtest.New(t)
	dbURL := pgtest.URL(t, pool)
	for range 2 {
		var out bytes.Buffer
		if err := run(context.Background(), dbURL, []string{testFile}, now, &out); err != nil {
			t.Fatal(err)
		}
		if out.String() != "imported 3 people\n" {
			t.Errorf("output = %q", out.String())
		}
	}
}

func TestRunBadFileChangesNothing(t *testing.T) {
	pool := pgtest.New(t)
	bad := filepath.Join(t.TempDir(), "bad.csv")
	if err := os.WriteFile(bad, []byte(head+line(3, "Nobody")), 0o600); err != nil {
		t.Fatal(err)
	}
	err := run(context.Background(), pgtest.URL(t, pool), []string{bad}, now, &bytes.Buffer{})
	if err == nil {
		t.Fatal("want an error")
	}
	names, err := postgres.NewCatalog(pool).AllNames(context.Background())
	if err != nil || len(names) != 0 {
		t.Errorf("names = %v (err %v), want none", names, err)
	}
}

func TestRunNeedsFileName(t *testing.T) {
	err := run(context.Background(), "", nil, now, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "usage") {
		t.Errorf("err = %v, want a usage error", err)
	}
}

func TestRunChangedAnswerNeedsUpdate(t *testing.T) {
	pool := pgtest.New(t)
	dbURL := pgtest.URL(t, pool)
	ctx := context.Background()
	if err := run(ctx, dbURL, []string{testFile}, now, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(testFile)
	if err != nil {
		t.Fatal(err)
	}
	changed := filepath.Join(t.TempDir(), "changed.csv")
	text := strings.Replace(string(original), "Poland", "France", 1)
	if err := os.WriteFile(changed, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}

	err = run(ctx, dbURL, []string{changed}, now, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "run with --update to change them") {
		t.Fatalf("err = %v, want a refusal that mentions --update", err)
	}
	if got := country(t, pool); got != "Poland" {
		t.Errorf("country = %q after refusal, want Poland", got)
	}

	if err := run(ctx, dbURL, []string{"--update", changed}, now, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	if got := country(t, pool); got != "France" {
		t.Errorf("country = %q after update, want France", got)
	}
}

func country(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var c string
	if err := pool.QueryRow(context.Background(), "SELECT country FROM people WHERE id = 2").Scan(&c); err != nil {
		t.Fatal(err)
	}
	return c
}
