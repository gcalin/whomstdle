package migrations_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/migrations"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
)

const insertPerson = `INSERT INTO people (id, name, alive, gender, field, country, birth_decade, active_era, languages, public_role, awards, hints)
	VALUES ($1, $2, $3, 'f', 'f', 'f', 'f', 'f', 'f', 'f', 'f', '{"h"}')`

func TestTablesExist(t *testing.T) {
	pool := pgtest.New(t)
	for _, table := range []string{"people", "puzzles"} {
		if _, err := pool.Exec(context.Background(), "SELECT 1 FROM "+table); err != nil {
			t.Errorf("table %s: %v", table, err)
		}
	}
}

func TestDownThenUp(t *testing.T) {
	pool := pgtest.New(t)
	db := stdlib.OpenDBFromPool(pool)
	ctx := context.Background()
	if err := migrations.Down(ctx, db); err != nil {
		t.Fatal(err)
	}
	if err := migrations.Up(ctx, db); err != nil {
		t.Fatal(err)
	}
}

func TestSchemaRefuses(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, insertPerson, 1, "Ada", "yes"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO puzzles (number, person_id) VALUES (1, 1)"); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		sql  string
		args []any
		code string // the Postgres error code we expect
	}{
		{"duplicate name", insertPerson, []any{2, "Ada", "yes"}, "23505"},
		{"empty answer", insertPerson, []any{3, "Bob", ""}, "23514"},
		{"missing answer", insertPerson, []any{4, "Cy", nil}, "23502"},
		{"puzzle for unknown person", "INSERT INTO puzzles (number, person_id) VALUES (2, 99)", nil, "23503"},
		{"delete person in a puzzle", "DELETE FROM people WHERE id = 1", nil, "23503"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := pool.Exec(ctx, tt.sql, tt.args...)
			var pgErr *pgconn.PgError
			if !errors.As(err, &pgErr) || pgErr.Code != tt.code {
				t.Errorf("want error code %s, got %v", tt.code, err)
			}
		})
	}
}
