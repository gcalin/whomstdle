package postgres_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

func TestAddPuzzlesAndRecent(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	for id := domain.PersonID(1); id <= 4; id++ {
		pgtest.AddPerson(t, pool, person(id, string(rune('A'+id)), nil))
	}
	if err := postgres.AddPuzzles(ctx, pool, 1, []domain.PersonID{3, 1}); err != nil {
		t.Fatal(err)
	}
	if err := postgres.AddPuzzles(ctx, pool, 3, []domain.PersonID{4}); err != nil {
		t.Fatal(err)
	}

	last, ids, err := postgres.Recent(ctx, pool, 2)
	if err != nil || last != 3 || !reflect.DeepEqual(ids, []domain.PersonID{1, 4}) {
		t.Errorf("Recent = %d, %v (err %v), want 3, [1 4]", last, ids, err)
	}
}

func TestAddPuzzlesRefusesExistingPuzzle(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	pgtest.AddPerson(t, pool, person(1, "First", nil))
	pgtest.AddPerson(t, pool, person(2, "Second", nil))
	pgtest.Schedule(t, pool, 1, 1)

	if err := postgres.AddPuzzles(ctx, pool, 2, []domain.PersonID{2, 2}); err == nil {
		t.Fatal("want an error")
	}
	got, _, err := postgres.NewCatalog(pool).PersonFor(ctx, 2)
	if err != nil || got.ID != 1 {
		t.Errorf("puzzle 2 person = %d (err %v), want 1", got.ID, err)
	}
}
