package main

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

func ids(from, to int) []domain.PersonID {
	var out []domain.PersonID
	for i := from; i <= to; i++ {
		out = append(out, domain.PersonID(i))
	}
	return out
}

func newRng(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 2)) }

func TestPickAllDifferent(t *testing.T) {
	got, err := pick(ids(1, 31), nil, 30, newRng(1))
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(got)
	if len(got) != 30 || len(slices.Compact(got)) != 30 {
		t.Fatalf("want 30 different people, got %v", got)
	}
}

func TestPickSkipsRecent(t *testing.T) {
	// Only one person is allowed each day, so the result is fixed.
	got, err := pick(ids(1, 31), ids(1, 30), 31, newRng(1))
	if err != nil {
		t.Fatal(err)
	}
	want := append([]domain.PersonID{31}, ids(1, 30)...)
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestPickKeepsGap(t *testing.T) {
	recent := ids(1, 30)
	got, err := pick(ids(1, 40), recent, 100, newRng(1))
	if err != nil {
		t.Fatal(err)
	}
	all := append(recent, got...)
	for i := range all {
		for j := i + 1; j <= i+gap && j < len(all); j++ {
			if all[i] == all[j] {
				t.Fatalf("person %d at %d and %d", all[i], i, j)
			}
		}
	}
}

func TestPickTooFewPeople(t *testing.T) {
	_, err := pick(ids(1, 30), nil, 30, newRng(1))
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("more than %d people", gap)) {
		t.Fatalf("error = %v, want it to say how many people are needed", err)
	}
}

func TestPickIsRandom(t *testing.T) {
	firsts := map[domain.PersonID]bool{}
	for seed := uint64(1); seed <= 10; seed++ {
		got, err := pick(ids(1, 40), nil, 1, newRng(seed))
		if err != nil {
			t.Fatal(err)
		}
		firsts[got[0]] = true
	}
	if len(firsts) < 2 {
		t.Fatal("always the same first person")
	}
}
