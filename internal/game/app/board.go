package app

import (
	"context"
	"slices"
	"time"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

// Board is one player's game for one puzzle, as the player may see it.
type Board struct {
	Puzzle    domain.Puzzle
	Status    domain.Status
	Asked     int // how many questions the player asked, not counting the hints
	HintsUsed int
	HintsLeft int
	Hints     []string     // the hints used so far, in order; all of them once finished
	Answers   []Answer     // playing: only the questions asked, in the order asked. Finished: all but the hint, in question order.
	Tried     []PersonName // wrong guesses, in the order made
	Score     int
	Name      string // the person's name; empty while playing (game rule 6)
	// SecondsLeft is the time until the next puzzle starts, set only when finished.
	// It is 0 or less for a game finished in the grace hour: the next puzzle has already started.
	SecondsLeft int
}

// Answer is one question and the person's answer to it.
type Answer struct {
	Question domain.Question
	Text     string
}

// PersonName is a person without their answers: safe to send to the page.
type PersonName = domain.PersonName

// Choices is what the page's search boxes offer.
type Choices struct {
	Questions []domain.Question
	People    []PersonName // sorted by name: the order must not hint at the answer
}

// board builds what the player may see of game g for puzzle p. person is the answer to p.
func (s *Service) board(ctx context.Context, p domain.Puzzle, person domain.Person, g domain.Game) (Board, error) {
	used := min(g.HintsUsed(), len(person.Hints)) // a stored game may have more hints than the person has now
	b := Board{Puzzle: p, Status: g.Status, Asked: len(g.Asked) - g.HintsUsed(), HintsUsed: used, HintsLeft: len(person.Hints) - used, Score: g.Score()}
	b.Hints = person.Hints[:used]
	if len(g.Tried) > 0 {
		names, err := s.catalog.Names(ctx, g.Tried)
		if err != nil {
			return Board{}, err
		}
		// Names returns them in any order: put them in the order the guesses were made.
		for _, id := range g.Tried {
			if i := slices.IndexFunc(names, func(n PersonName) bool { return n.ID == id }); i >= 0 {
				b.Tried = append(b.Tried, names[i])
			}
		}
	}

	shown := g.Asked
	if g.Finished() {
		shown = domain.Questions
		b.Hints = person.Hints
		b.Name = person.Name
		b.SecondsLeft = int(domain.Start(p+1).Sub(s.now()) / time.Second)
	}
	for _, q := range shown {
		if q == domain.Hint {
			continue // the hints are in b.Hints
		}
		b.Answers = append(b.Answers, Answer{Question: q, Text: person.Answer(q)})
	}
	return b, nil
}
