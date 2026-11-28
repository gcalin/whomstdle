package postgres_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// person has a different answer for every question, so a missing line in answers.go fails a test.
func person(id domain.PersonID, name string, aliases []string) domain.Person {
	p := domain.Person{ID: id, Name: name, Aliases: aliases, Answers: map[domain.Question]string{}, Hints: []string{"vague", "clear"}}
	for _, q := range domain.Questions {
		if q != domain.Hint {
			p.Answers[q] = q.Text()
		}
	}
	return p
}

func TestPersonFor(t *testing.T) {
	pool := pgtest.New(t)
	first := person(1, "First", []string{"A", "B"})
	second := person(2, "Second", nil) // no aliases: must come back as an empty list
	pgtest.AddPerson(t, pool, first)
	pgtest.AddPerson(t, pool, second)
	pgtest.Schedule(t, pool, 1, 2)
	c := postgres.NewCatalog(pool)

	second.Aliases = []string{}
	tests := []struct {
		puzzle domain.Puzzle
		want   domain.Person
	}{{1, first}, {2, second}}
	for _, tt := range tests {
		got, ok, err := c.PersonFor(context.Background(), tt.puzzle)
		if err != nil || !ok {
			t.Fatalf("PersonFor(%d): ok=%v err=%v", tt.puzzle, ok, err)
		}
		if !reflect.DeepEqual(got, tt.want) {
			t.Errorf("PersonFor(%d) = %+v, want %+v", tt.puzzle, got, tt.want)
		}
	}
}

func TestPersonForNoPuzzle(t *testing.T) {
	c := postgres.NewCatalog(pgtest.New(t))
	_, ok, err := c.PersonFor(context.Background(), 3)
	if ok || err != nil {
		t.Errorf("PersonFor(3): ok=%v err=%v, want false and no error", ok, err)
	}
}

func TestNames(t *testing.T) {
	pool := pgtest.New(t)
	pgtest.AddPerson(t, pool, person(1, "First", []string{"A"}))
	pgtest.AddPerson(t, pool, person(2, "Second", []string{"B"}))
	c := postgres.NewCatalog(pool)

	got, err := c.Names(context.Background(), []domain.PersonID{1, 2, 99})
	if err != nil || len(got) != 2 {
		t.Fatalf("Names = %v, %v, want 2 people", got, err)
	}
	byID := map[domain.PersonID]domain.PersonName{got[0].ID: got[0], got[1].ID: got[1]}
	if byID[1].Name != "First" || byID[2].Name != "Second" || !reflect.DeepEqual(byID[2].Aliases, []string{"B"}) {
		t.Errorf("Names = %+v, want people 1 and 2", got)
	}
	// 1<<32 + 1 must not wrap around to person 1.
	got, err = c.Names(context.Background(), []domain.PersonID{1<<32 + 1})
	if err != nil || len(got) != 0 {
		t.Errorf("Names(too big) = %v, %v, want nothing", got, err)
	}
	got, err = c.Names(context.Background(), nil)
	if err != nil || len(got) != 0 {
		t.Errorf("Names(nil) = %v, %v, want nothing", got, err)
	}
}

func TestAllNames(t *testing.T) {
	pool := pgtest.New(t)
	pgtest.AddPerson(t, pool, person(1, "First", []string{"A", "B"}))
	pgtest.AddPerson(t, pool, person(2, "Second", nil))
	got, err := postgres.NewCatalog(pool).AllNames(context.Background())
	if err != nil || len(got) != 2 {
		t.Fatalf("AllNames = %v, %v, want 2 people", got, err)
	}
	byID := map[domain.PersonID]domain.PersonName{got[0].ID: got[0], got[1].ID: got[1]}
	if !reflect.DeepEqual(byID[1].Aliases, []string{"A", "B"}) || byID[2].Name != "Second" {
		t.Errorf("AllNames = %+v", got)
	}
}

func TestLastPuzzle(t *testing.T) {
	pool := pgtest.New(t)
	c := postgres.NewCatalog(pool)
	if n, err := c.LastPuzzle(context.Background()); err != nil || n != 0 {
		t.Fatalf("LastPuzzle = %d, %v, want 0", n, err)
	}
	pgtest.AddPerson(t, pool, person(1, "First", nil))
	pgtest.AddPerson(t, pool, person(2, "Second", nil))
	pgtest.Schedule(t, pool, 1, 2)
	if n, err := c.LastPuzzle(context.Background()); err != nil || n != 2 {
		t.Errorf("LastPuzzle = %d, %v, want 2", n, err)
	}
}
