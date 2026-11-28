package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// Puzzle 1 is open at this time: it is the launch day.
var launchDay = domain.Start(1).Add(12 * time.Hour)

func allNames(t *testing.T, pool *pgxpool.Pool) int {
	t.Helper()
	names, err := postgres.NewCatalog(pool).AllNames(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return len(names)
}

func TestImportStoresPeopleAndRepeats(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	people := []domain.Person{person(1, "First", []string{"A"}), person(2, "Second", nil)}
	for _, update := range []bool{false, false, true} {
		if err := postgres.Import(ctx, pool, people, launchDay, update); err != nil {
			t.Fatalf("Import(update=%v): %v", update, err)
		}
	}
	pgtest.Schedule(t, pool, 1, 2)
	people[1].Aliases = []string{}
	for i, want := range people {
		got, _, err := postgres.NewCatalog(pool).PersonFor(ctx, domain.Puzzle(i+1))
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("person %d = %+v (err %v), want %+v", i+1, got, err, want)
		}
	}
}

func TestImportWithoutUpdateRefusesChange(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	first, second := person(1, "First", nil), person(2, "Second", nil)
	pgtest.AddPerson(t, pool, first)
	pgtest.AddPerson(t, pool, second)

	changed := person(2, "Second", nil)
	changed.Answers[domain.Field] = "other"
	third := person(3, "Third", nil)
	err := postgres.Import(ctx, pool, []domain.Person{first, changed, third}, launchDay, false)
	if err == nil || !strings.Contains(err.Error(), "2 Second") {
		t.Fatalf("err = %v, want a refusal naming person 2", err)
	}
	if n := allNames(t, pool); n != 2 {
		t.Errorf("%d people stored, want 2 (nothing new)", n)
	}
	pgtest.Schedule(t, pool, 2)
	if got, _, _ := postgres.NewCatalog(pool).PersonFor(ctx, 1); got.Answers[domain.Field] != domain.Field.Text() {
		t.Errorf("person 2 changed to %q", got.Answers[domain.Field])
	}
	if !errors.Is(err, postgres.ErrChanged) || !errors.Is(err, postgres.ErrRefused) {
		t.Errorf("err = %v, want ErrRefused and ErrChanged", err)
	}
	// Adding a third person next to unchanged ones works.
	if err := postgres.Import(ctx, pool, []domain.Person{first, second, third}, launchDay, false); err != nil {
		t.Fatal(err)
	}
	if n := allNames(t, pool); n != 3 {
		t.Errorf("%d people stored, want 3", n)
	}
}

func TestImportUpdate(t *testing.T) {
	pool := pgtest.New(t)
	ctx := context.Background()
	today, other := person(1, "Today", nil), person(2, "Other", nil)
	pgtest.AddPerson(t, pool, today)
	pgtest.AddPerson(t, pool, other)
	pgtest.Schedule(t, pool, 1, 2)

	other.Answers[domain.Field] = "new"
	if err := postgres.Import(ctx, pool, []domain.Person{other}, launchDay, true); err != nil {
		t.Fatal(err)
	}
	if got, _, _ := postgres.NewCatalog(pool).PersonFor(ctx, 2); got.Answers[domain.Field] != "new" {
		t.Errorf("other's field = %q, want new", got.Answers[domain.Field])
	}

	today.Answers[domain.Field] = "new"
	err := postgres.Import(ctx, pool, []domain.Person{today}, launchDay, true)
	if err == nil || !strings.Contains(err.Error(), "1 Today") {
		t.Fatalf("err = %v, want a refusal naming person 1", err)
	}
	got, _, _ := postgres.NewCatalog(pool).PersonFor(ctx, 1)
	if got.Answers[domain.Field] != domain.Field.Text() {
		t.Errorf("today's person changed to %q", got.Answers[domain.Field])
	}
}

func TestImportRefusesYesterdayInGraceHour(t *testing.T) {
	pool := pgtest.New(t)
	yesterday := person(1, "Yesterday", nil)
	pgtest.AddPerson(t, pool, yesterday)
	pgtest.AddPerson(t, pool, person(2, "Today", nil))
	pgtest.Schedule(t, pool, 1, 2)

	yesterday.Answers[domain.Field] = "new"
	graceTime := domain.Start(2).Add(10 * time.Minute)
	if err := postgres.Import(context.Background(), pool, []domain.Person{yesterday}, graceTime, true); err == nil || !strings.Contains(err.Error(), "1 Yesterday") {
		t.Fatalf("err = %v, want a refusal naming person 1", err)
	}
	got, _, _ := postgres.NewCatalog(pool).PersonFor(context.Background(), 1)
	if got.Answers[domain.Field] != domain.Field.Text() {
		t.Errorf("yesterday's person changed to %q", got.Answers[domain.Field])
	}
}

func TestImportMissingAnswerRollsBack(t *testing.T) {
	pool := pgtest.New(t)
	bad := person(2, "Bad", nil)
	delete(bad.Answers, domain.Awards)
	err := postgres.Import(context.Background(), pool, []domain.Person{person(1, "Good", nil), bad}, launchDay, false)
	if err == nil {
		t.Fatal("want an error")
	}
	if n := allNames(t, pool); n != 0 {
		t.Errorf("%d people stored, want 0", n)
	}
}

func TestImportRefusesBadIDs(t *testing.T) {
	pool := pgtest.New(t)
	pgtest.AddPerson(t, pool, person(1, "First", nil))
	wrapped := person(1<<32+1, "Wrapped", nil) // would wrap to ID 1 in an int32
	err := postgres.Import(context.Background(), pool, []domain.Person{wrapped, person(2, "Two", nil), person(2, "Again", nil)}, launchDay, true)
	if !errors.Is(err, postgres.ErrRefused) || !strings.Contains(err.Error(), "Wrapped") || !strings.Contains(err.Error(), "2 Again") {
		t.Fatalf("err = %v, want a refusal naming Wrapped and 2 Again", err)
	}
	if n := allNames(t, pool); n != 1 {
		t.Errorf("%d people stored, want 1", n)
	}
}
