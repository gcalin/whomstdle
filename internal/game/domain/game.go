package domain

import "slices"

// Status says whether a game is still being played, and how it ended.
type Status int

const (
	Playing Status = iota // the zero value, so a new game is being played
	Solved
	GaveUp
)

// Game is one player's game for one puzzle.
type Game struct {
	Asked  []Question // in the order asked, no repeats, except Hint: once per hint used
	Tried  []PersonID // person IDs of wrong guesses, no repeats
	Status Status
}

// HintAfter is how many questions must be asked before the hint can be asked.
const HintAfter = 5

// HintCost is the points the hint costs.
const HintCost = 3

// HintsUsed is how many hints were asked.
func (g Game) HintsUsed() int {
	n := 0
	for _, q := range g.Asked {
		if q == Hint {
			n++
		}
	}
	return n
}

// Score: 1 point per question and per wrong guess. The hint costs HintCost, not 1.
func (g Game) Score() int {
	return len(g.Asked) + len(g.Tried) + (HintCost-1)*g.HintsUsed()
}

// Finished reports whether the game has ended.
func (g Game) Finished() bool { return g.Status != Playing }

// Ask records question q. It does nothing when the game is finished, q was already asked,
// or q is the hint and fewer than HintAfter other questions were asked, or no hints are left.
// hints is how many hints the person has.
func (g *Game) Ask(q Question, hints int) {
	if g.Finished() {
		return
	}
	if q == Hint {
		used := g.HintsUsed()
		if len(g.Asked)-used < HintAfter || used >= hints {
			return
		}
	} else if slices.Contains(g.Asked, q) {
		return
	}
	g.Asked = append(g.Asked, q)
}

// Guess records a guess of person guess, when the answer is person answer.
// Right: the game is Solved. Wrong: guess is added to Tried once. Finished: nothing changes.
func (g *Game) Guess(guess, answer PersonID) {
	switch {
	case g.Finished():
	case guess == answer:
		g.Status = Solved
	case !slices.Contains(g.Tried, guess):
		g.Tried = append(g.Tried, guess)
	}
}

// GiveUp ends the game as GaveUp. It does nothing when the game is finished.
func (g *Game) GiveUp() {
	if !g.Finished() {
		g.Status = GaveUp
	}
}
