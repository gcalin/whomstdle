package web

import (
	"slices"
	"strconv"
	"strings"

	"github.com/gcalin/whomstdle/internal/game/app"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// pageView is what index.html draws.
type pageView struct {
	N    domain.Puzzle
	Play playView
	Data searchData
}

// playView is what play.html draws: the whole game area.
type playView struct {
	Finished bool
	Won      bool
	Name     string
	Answers  []answerView
	Tried    []app.PersonName
	// Hints are the hints used so far (all of them when finished). HintsLeft is how many are left.
	// HintLock says how many questions are still needed before the next hint,
	// e.g. "2 more questions", or is empty when it can be used. HintLock is set only while playing.
	Hints     []string
	HintsLeft int
	HintLock  string
	// SecondsLeft is the time until the next puzzle; used only on the result card.
	SecondsLeft int
	// The score bar: questions asked (not counting hints), hints used, the points they cost, and the score.
	// ShowScore is false after giving up: giving up at once would score 0, the best score.
	Asked, HintsUsed, HintPoints, Score int
	ShowScore                           bool
	// Share is the result the player can copy, e.g. to send to friends. Set only when finished.
	Share string
}

type answerView struct {
	ID       domain.Question
	Question string // the question's text
	Answer   string
}

// searchData is sent once inside the page as JSON; the page script searches it as the player types.
type searchData struct {
	Questions []questionData `json:"questions"`
	People    []personData   `json:"people"`
}

type questionData struct {
	ID      domain.Question `json:"id"`
	Text    string          `json:"text"`
	Aliases []string        `json:"aliases"`
}

type personData struct {
	ID      domain.PersonID `json:"id"`
	Name    string          `json:"name"`
	Aliases []string        `json:"aliases"`
}

func newPlayView(b app.Board) playView {
	v := playView{Finished: b.Status != domain.Playing, Won: b.Status == domain.Solved, Name: b.Name, Tried: b.Tried, SecondsLeft: b.SecondsLeft, Hints: b.Hints, HintsLeft: b.HintsLeft,
		Asked: b.Asked, HintsUsed: b.HintsUsed, HintPoints: domain.HintCost * b.HintsUsed, Score: b.Score}
	v.ShowScore = !v.Finished || v.Won
	for _, a := range b.Answers {
		v.Answers = append(v.Answers, answerView{ID: a.Question, Question: a.Question.Text(), Answer: a.Text})
	}
	if !v.Finished {
		slices.Reverse(v.Answers) // newest first
		if left := domain.HintAfter - b.Asked; left > 0 {
			v.HintLock = count(left, "more question", "more questions")
		}
		return v
	}
	v.Share = shareText(b)
	return v
}

// shareText is the result card's copyable text, for example:
//
//	Whomstdle #12 🤷‍♂️
//	9
//
//	🟦🟦🟦🟦🟦🟨🟥🟩
//
// The second line is the score, or 🏳️ after giving up (no score then).
// One square per question (blue), hint (yellow) and miss (red); green is the right guess.
// A white square stands for nothing at all (giving up straight away).
// It never names the person, so it does not spoil the puzzle.
func shareText(b app.Board) string {
	score, last := "🏳️", ""
	if b.Status == domain.Solved {
		score, last = strconv.Itoa(b.Score), "🟩"
	}
	squares := strings.Repeat("🟦", b.Asked) + strings.Repeat("🟨", b.HintsUsed) + strings.Repeat("🟥", len(b.Tried)) + last
	if squares == "" {
		squares = "⬜" // gave up before doing anything
	}
	return "Whomstdle #" + strconv.Itoa(int(b.Puzzle)) + " 🤷‍♂️\n" + score + "\n\n" + squares
}

func newSearchData(c app.Choices) searchData {
	var d searchData
	for _, q := range c.Questions {
		if q == domain.Hint {
			continue // the hint has its own button, not a place in the question search
		}
		d.Questions = append(d.Questions, questionData{ID: q, Text: q.Text(), Aliases: q.Aliases()})
	}
	for _, p := range c.People {
		d.People = append(d.People, personData{ID: p.ID, Name: p.Name, Aliases: p.Aliases})
	}
	return d
}

// count returns, for example, "1 miss" or "2 misses".
func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

// HintID and HintCost let play.html draw the hint button.
func (playView) HintID() domain.Question { return domain.Hint }
func (playView) HintCost() int           { return domain.HintCost }
