package app

import (
	"context"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

// GameStore keeps every player's games.
type GameStore interface {
	// Get returns the player's game for puzzle p; ok is false when there is none yet.
	Get(ctx context.Context, player domain.PlayerID, p domain.Puzzle) (g domain.Game, ok bool, err error)
	// Update runs change on the player's game for puzzle p (a new, empty game when there is none yet),
	// as one atomic step. If change returns nil, the result is stored and a copy of it is returned.
	// If change returns an error, nothing is stored (not even a new game) and that error is returned.
	Update(ctx context.Context, player domain.PlayerID, p domain.Puzzle, change func(*domain.Game) error) (domain.Game, error)
}

// Catalog knows the people and which person each puzzle uses.
type Catalog interface {
	// Names returns the people with these IDs, without their answers, in any order.
	// Unknown IDs are left out.
	Names(ctx context.Context, ids []domain.PersonID) ([]domain.PersonName, error)
	// AllNames returns every person without their answers, in any order.
	AllNames(ctx context.Context) ([]domain.PersonName, error)
	// PersonFor returns the person for puzzle p. ok is false when p has no person scheduled.
	PersonFor(ctx context.Context, p domain.Puzzle) (person domain.Person, ok bool, err error)
}
