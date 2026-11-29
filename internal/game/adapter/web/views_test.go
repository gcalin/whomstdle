package web

import (
	"slices"
	"strings"
	"testing"

	"github.com/gcalin/whomstdle/internal/game/app"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

func TestNewPlayView(t *testing.T) {
	playing := app.Board{Answers: []app.Answer{{Question: 0, Text: "Yes"}, {Question: 1, Text: "Man"}}}
	if v := newPlayView(playing); v.Answers[0].ID != 1 || v.Answers[1].ID != 0 {
		t.Errorf("playing: answers %v, want question 1 then 0", v.Answers)
	}
	if v := newPlayView(app.Board{Asked: 3}); v.HintLock != "2 more questions" {
		t.Errorf("3 asked: hint lock %q, want \"2 more questions\"", v.HintLock)
	}
	if v := newPlayView(app.Board{Asked: 5}); v.HintLock != "" {
		t.Errorf("5 asked: hint lock %q, want none", v.HintLock)
	}
	hintAsked := app.Board{Asked: 5, HintsUsed: 1, Hints: []string{"The king of pop"}, Answers: []app.Answer{{Question: 0, Text: "Yes"}}}
	if v := newPlayView(hintAsked); len(v.Hints) != 1 || v.Hints[0] != "The king of pop" || len(v.Answers) != 1 {
		t.Errorf("hint used: hints %q and %d answers, want the hint text and 1 answer", v.Hints, len(v.Answers))
	}
	live := newPlayView(app.Board{Asked: 6, HintsUsed: 2, Tried: []app.PersonName{{ID: 3}}, Score: 13})
	if live.Asked != 6 || live.HintsUsed != 2 || live.HintPoints != 6 || live.Score != 13 || !live.ShowScore || live.Share != "" {
		t.Errorf("playing: score bar %+v, want 6 asked, 2 hints +6, score 13 shown, no share text", live)
	}
	solved := app.Board{Puzzle: 12, Status: domain.Solved, Asked: 4, Tried: []app.PersonName{{ID: 3, Name: "Michael Jackson"}}, Score: 5}
	if got, want := newPlayView(solved).Share, "Whomstdle #12 🤷‍♂️\n5\n\n🟦🟦🟦🟦🟥🟩"; got != want {
		t.Errorf("solved: share %q, want %q", got, want)
	}
	hinted := app.Board{Puzzle: 12, Status: domain.Solved, Asked: 5, HintsUsed: 1, Score: 8}
	if got, want := newPlayView(hinted).Share, "Whomstdle #12 🤷‍♂️\n8\n\n🟦🟦🟦🟦🟦🟨🟩"; got != want {
		t.Errorf("hinted: share %q, want %q", got, want)
	}
	gaveUp := newPlayView(app.Board{Puzzle: 12, Status: domain.GaveUp, Asked: 2, Score: 2, Name: "Michael Jackson"})
	if want := "Whomstdle #12 🤷‍♂️\n🏳️\n\n🟦🟦"; gaveUp.Share != want || gaveUp.ShowScore {
		t.Errorf("gave up: share %q (want %q), score shown %v (want false)", gaveUp.Share, want, gaveUp.ShowScore)
	}
	if strings.Contains(newPlayView(solved).Share, "Michael") || strings.Contains(gaveUp.Share, "Michael") {
		t.Error("share text must not name the person")
	}
}

func TestNewSearchDataLeavesOutHint(t *testing.T) {
	d := newSearchData(app.Choices{Questions: domain.Questions})
	if len(d.Questions) != len(domain.Questions)-1 || slices.ContainsFunc(d.Questions, func(q questionData) bool { return q.ID == domain.Hint }) {
		t.Errorf("questions %v, want all but the hint", d.Questions)
	}
}
