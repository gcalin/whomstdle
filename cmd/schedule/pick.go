package main

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

// gap is how many puzzles must pass before a person can come back.
const gap = 30

// pick chooses the people for the next `days` puzzles, at random.
// recent is the people of the puzzles before them, oldest first.
// A person is never picked when they are among the last gap people (recent plus those picked so far),
// so there are no back-to-back repeats either. pick fails when there are gap people or fewer.
func pick(people, recent []domain.PersonID, days int, rng *rand.Rand) ([]domain.PersonID, error) {
	if len(people) <= gap {
		return nil, fmt.Errorf("need more than %d people, got %d", gap, len(people))
	}
	history := slices.Clone(recent)
	for range days {
		var allowed []domain.PersonID
		for _, id := range people {
			if !slices.Contains(history[max(0, len(history)-gap):], id) {
				allowed = append(allowed, id)
			}
		}
		history = append(history, allowed[rng.IntN(len(allowed))])
	}
	return history[len(recent):], nil
}
