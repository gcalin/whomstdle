package memory

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

func TestIDs(t *testing.T) {
	seen := map[domain.PersonID]bool{}
	for _, p := range people {
		if p.ID < 1 || seen[p.ID] {
			t.Errorf("%s: ID %d is below 1 or used twice", p.Name, p.ID)
		}
		seen[p.ID] = true
	}
}

func TestSchedule(t *testing.T) {
	if schedule[0] != 1 {
		t.Errorf("puzzle 1 has started and must stay ID 1, got %d", schedule[0])
	}
	c := NewCatalog()
	for i, id := range schedule {
		if names, _ := c.Names(context.Background(), []domain.PersonID{id}); len(names) == 0 {
			t.Errorf("puzzle %d: no person with ID %d", i+1, id)
		}
		if i > 0 && schedule[i-1] == id {
			t.Errorf("puzzles %d and %d have the same person", i, i+1)
		}
	}
	// Uses the real clock on purpose: fails a week before the schedule runs out.
	if left := len(schedule) - int(domain.Current(time.Now())); left < 7 {
		t.Errorf("only %d puzzles left: the schedule runs out after %s, add entries to schedule",
			left, domain.Start(domain.Puzzle(len(schedule))).Format("2006-01-02"))
	}
}

// A missing answer would show the player an empty reply, so every person must answer every question.
func TestEveryPersonAnswersEveryQuestion(t *testing.T) {
	for _, p := range people {
		if len(p.Hints) == 0 || slices.Contains(p.Hints, "") {
			t.Errorf("%s has no hint, or an empty one", p.Name)
		}
		for _, q := range domain.Questions {
			if q != domain.Hint && p.Answer(q) == "" {
				t.Errorf("%s has no answer to %q", p.Name, q.Text())
			}
		}
	}
}

func TestPersonForIgnoresOrder(t *testing.T) {
	ctx := context.Background()
	before, _, _ := NewCatalog().PersonFor(ctx, 1)
	c := &Catalog{people: append([]domain.Person{{ID: 99, Name: "New"}}, people...), schedule: schedule}
	if got, _, _ := c.PersonFor(ctx, 1); got.Name != before.Name {
		t.Errorf("adding a person changed puzzle 1 from %s to %s", before.Name, got.Name)
	}
}

func TestAllNames(t *testing.T) {
	names, err := NewCatalog().AllNames(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(names) != len(people) {
		t.Fatalf("got %d names, want %d", len(names), len(people))
	}
	for i, p := range people {
		if names[i].ID != p.ID || names[i].Name != p.Name {
			t.Errorf("name %d is %d %q, want %d %q", i, names[i].ID, names[i].Name, p.ID, p.Name)
		}
	}
}

func TestNamesLeavesOutUnknownIDs(t *testing.T) {
	names, err := NewCatalog().Names(context.Background(), []domain.PersonID{people[0].ID, 9999})
	if err != nil || len(names) != 1 || names[0].ID != people[0].ID {
		t.Fatalf("Names = %v, err = %v, want only person %d", names, err, people[0].ID)
	}
}
