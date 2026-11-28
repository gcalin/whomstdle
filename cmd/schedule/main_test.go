package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// today is puzzle 5.
var today = domain.Start(5).Add(12 * time.Hour)

func newDatabase(t *testing.T) *pgxpool.Pool {
	pool := pgtest.New(t)
	for id := domain.PersonID(1); id <= 40; id++ {
		p := domain.Person{ID: id, Name: fmt.Sprintf("Person %d", id), Answers: map[domain.Question]string{}, Hints: []string{"hint"}}
		for _, q := range domain.Questions {
			if q != domain.Hint {
				p.Answers[q] = "x"
			}
		}
		pgtest.AddPerson(t, pool, p)
	}
	return pool
}

func lastPuzzle(t *testing.T, pool *pgxpool.Pool) domain.Puzzle {
	t.Helper()
	last, err := postgres.NewCatalog(pool).LastPuzzle(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return last
}

func TestRunPreviewStoresNothing(t *testing.T) {
	pool := newDatabase(t)
	dbURL := pgtest.URL(t, pool)
	var out bytes.Buffer
	if err := run(context.Background(), dbURL, nil, today, &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 31 || !strings.HasPrefix(lines[0], "puzzle 5 (2026-11-29): ") || !strings.Contains(lines[30], "preview only") {
		t.Errorf("output = %q", out.String())
	}
	if last := lastPuzzle(t, pool); last != 0 {
		t.Errorf("last puzzle = %d, want 0", last)
	}
}

func TestRunWriteTwice(t *testing.T) {
	pool := newDatabase(t)
	dbURL := pgtest.URL(t, pool)
	var names []string
	for i, want := range []domain.Puzzle{34, 64} {
		var out bytes.Buffer
		if err := run(context.Background(), dbURL, []string{"--write"}, today, &out); err != nil {
			t.Fatal(err)
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if lines[len(lines)-1] != "scheduled 30 puzzles" {
			t.Errorf("output = %q", out.String())
		}
		for _, line := range lines[:len(lines)-1] {
			_, name, _ := strings.Cut(line, "): ")
			names = append(names, name)
		}
		if last := lastPuzzle(t, pool); last != want {
			t.Errorf("run %d: last puzzle = %d, want %d", i+1, last, want)
		}
	}
	for i, name := range names {
		for j := max(0, i-gap); j < i; j++ {
			if names[j] == name {
				t.Fatalf("%s is at puzzles %d and %d", name, j, i)
			}
		}
	}
}

func TestRunRefusesExtraArguments(t *testing.T) {
	if err := run(context.Background(), "unused", []string{"write"}, today, &bytes.Buffer{}); err == nil {
		t.Error("want a usage error")
	}
}
