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
