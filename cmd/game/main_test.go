package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/pgtest"
	"github.com/gcalin/whomstdle/internal/game/app"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// The Postgres catalog must fit the port.
var _ app.Catalog = (*postgres.Catalog)(nil)

var day = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

func dayClock() time.Time { return day }

var p1 = url.Values{"puzzle": {"1"}}

// guessForm is the form of a guess for puzzle 1.
func guessForm(person string) url.Values { return url.Values{"person": {person}, "puzzle": {"1"}} }

// testPeople are the people in the test database. Puzzle 1 is ID 1, puzzle 2 is ID 3, puzzle 3 is ID 2.
var testPeople = []domain.Person{
	{
		ID:   1,
		Name: "Taylor Swift",
		Answers: map[domain.Question]string{
			domain.Alive: "Yes", domain.Gender: "Woman", domain.Field: "Music", domain.Country: "United States",
			domain.BirthDecade: "1980s", domain.ActiveEra: "2000s, 2010s, 2020s", domain.Languages: "English",
			domain.PublicRole: "Yes", domain.Awards: "Yes",
		},
		Hints: []string{"A singer-songwriter who started in country music before switching to pop"},
	},
	{
		ID:   2,
		Name: "Lionel Messi",
		Answers: map[domain.Question]string{
			domain.Alive: "Yes", domain.Gender: "Man", domain.Field: "Sport", domain.Country: "Argentina",
			domain.BirthDecade: "1980s", domain.ActiveEra: "2000s, 2010s, 2020s", domain.Languages: "Spanish",
			domain.PublicRole: "Yes", domain.Awards: "Yes",
		},
		Hints: []string{"A footballer who won the 2022 World Cup"},
	},
	{
		ID:   3,
		Name: "Michael Jackson",
		Answers: map[domain.Question]string{
			domain.Alive: "No", domain.Gender: "Man", domain.Field: "Music", domain.Country: "United States",
			domain.BirthDecade: "1950s", domain.ActiveEra: "1970s, 1980s, 1990s", domain.Languages: "English",
			domain.PublicRole: "Yes", domain.Awards: "Yes",
		},
		Hints: []string{"Known for a famous dance move", "The king of pop"},
	},
}

// newTestHandler builds the game on a new test database that holds testPeople.
func newTestHandler(t *testing.T, now func() time.Time) http.Handler {
	t.Helper()
	pool := pgtest.New(t)
	for _, p := range testPeople {
		pgtest.AddPerson(t, pool, p)
	}
	pgtest.Schedule(t, pool, 1, 3, 2)
	return newHandler(postgres.NewCatalog(pool), now)
}

// answerPerson is the person for puzzle 1.
func answerPerson() domain.Person { return testPeople[0] }

// client returns a function that sends requests to h as one player (it keeps the cookie).
func client(h http.Handler) func(method, path string, form url.Values) *httptest.ResponseRecorder {
	var cookies []*http.Cookie
	return func(method, path string, form url.Values) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, c := range cookies {
			req.AddCookie(c)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if cs := rec.Result().Cookies(); len(cs) > 0 {
			cookies = cs
		}
		return rec
	}
}

func TestIndex(t *testing.T) {
	h := newTestHandler(t, dayClock)
	rec := client(h)("GET", "/", nil)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Why are they famous?") || !strings.Contains(rec.Body.String(), "Michael Jackson") {
		t.Fatalf("page should embed the question aliases and names: %d", rec.Code)
	}
}

func TestAsk(t *testing.T) {
	h := newTestHandler(t, dayClock)
	do := client(h)
	person := answerPerson()
	want := person.Answer(domain.Gender)
	if body := do("POST", "/ask/1", p1).Body.String(); !strings.Contains(body, want) {
		t.Fatalf("%q missing %q", body, want)
	}
	if rec := do("POST", "/ask/1", p1); rec.Code != 200 || strings.Count(rec.Body.String(), `<li data-id="1"><span>`) != 1 {
		t.Fatalf("repeat question: got %d, want 200 with the answer once: %q", rec.Code, rec.Body.String())
	}
	if rec := do("POST", "/ask/99", p1); rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", rec.Code)
	}
	if body := do("GET", "/", nil).Body.String(); !strings.Contains(body, want) {
		t.Fatalf("reload lost the answer: %q", body)
	}
}

func TestGuess(t *testing.T) {
	h := newTestHandler(t, dayClock)
	do := client(h)
	target := strconv.Itoa(int(answerPerson().ID)) // puzzle 1: Taylor Swift, ID 1
	tried := `<li data-id="3">Michael Jackson</li>`
	if body := do("POST", "/guess", url.Values{"person": {"3"}, "puzzle": {"1"}}).Body.String(); strings.Contains(body, `class="ok"`) || !strings.Contains(body, tried) {
		t.Fatalf("wrong guess: %q", body)
	}
	if body := do("POST", "/ask/2", p1).Body.String(); !strings.Contains(body, tried) {
		t.Fatalf("ask reply lost the tried names: %q", body)
	}
	if body := do("GET", "/", nil).Body.String(); !strings.Contains(body, tried) {
		t.Fatalf("tried guess lost on reload: %q", body)
	}
	if body := do("POST", "/guess", url.Values{"person": {target}, "puzzle": {"1"}}).Body.String(); !strings.Contains(body, `class="ok"`) {
		t.Fatalf("correct guess should win: %q", body)
	}
	for _, bad := range []string{"abc", "999"} {
		if rec := do("POST", "/guess", url.Values{"person": {bad}, "puzzle": {"1"}}); rec.Code != http.StatusBadRequest {
			t.Fatalf("person=%s: got %d, want 400", bad, rec.Code)
		}
	}
}

func TestMidnight(t *testing.T) {
	at := time.Date(2026, 11, 25, 23, 58, 0, 0, time.UTC) // puzzle 1
	h := newTestHandler(t, func() time.Time { return at })
	do := client(h)
	alive := `<li data-id="0"><span>Are they alive?</span><strong>Yes</strong></li>` // puzzle 2's answer is "No"
	do("POST", "/ask/0", p1)

	at = at.Add(5 * time.Minute) // 00:03, puzzle 2
	if body := do("POST", "/ask/1", p1).Body.String(); !strings.Contains(body, alive) {
		t.Fatalf("the game lost its person or answers after midnight: %q", body)
	}
	if body := do("POST", "/guess", url.Values{"person": {"1"}, "puzzle": {"1"}}).Body.String(); !strings.Contains(body, `class="ok"`) {
		t.Fatalf("puzzle 1's person should still win after midnight: %q", body)
	}

	if body := client(h)("POST", "/giveup", p1).Body.String(); !strings.Contains(body, "Taylor Swift") {
		t.Fatalf("giving up yesterday's puzzle should show yesterday's person: %q", body)
	}

	at = at.Add(58 * time.Minute) // 01:01, the grace hour is over
	rec := do("POST", "/ask/2", p1)
	if body := rec.Body.String(); rec.Code != 200 || !strings.Contains(body, "This puzzle has ended") || strings.Contains(body, "Taylor Swift") {
		t.Fatalf("after the grace hour: got %d %q", rec.Code, body)
	}
	if rec := do("POST", "/ask/0", url.Values{"puzzle": {"abc"}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("puzzle=abc: got %d, want 400", rec.Code)
	}
}

func TestSolve(t *testing.T) {
	h := newTestHandler(t, dayClock)
	do := client(h)
	for _, q := range []string{"0", "1", "2", "3"} {
		do("POST", "/ask/"+q, p1)
	}
	do("POST", "/guess", guessForm("3"))
	card := do("POST", "/guess", guessForm("1")).Body.String()
	for _, want := range []string{"You got it!", "Taylor Swift", "Score 5: 4 questions, 1 miss"} {
		if !strings.Contains(card, want) {
			t.Errorf("card is missing %q", want)
		}
	}
	if n := strings.Count(card, "<li data-id="); n != len(domain.Questions)-1 {
		t.Errorf("card shows %d answers, want all but the hint (%d)", n, len(domain.Questions)-1)
	}
	for _, gone := range []string{`id="q"`, `id="g"`, "/giveup"} {
		if strings.Contains(card, gone) {
			t.Errorf("card should not contain %q", gone)
		}
	}
	for _, a := range []struct {
		path string
		form url.Values
	}{{"/ask/5", p1}, {"/guess", guessForm("2")}, {"/guess", guessForm("1")}, {"/giveup", p1}} {
		if body := do("POST", a.path, a.form).Body.String(); body != card {
			t.Errorf("POST %s after the win changed the reply: %q", a.path, body)
		}
	}
	if body := do("GET", "/", nil).Body.String(); !strings.Contains(body, card) {
		t.Errorf("reload does not show the card: %q", body)
	}
	h = newTestHandler(t, dayClock)
	if body := client(h)("POST", "/guess", guessForm("1")).Body.String(); !strings.Contains(body, "Score 0: 0 questions, 0 misses") {
		t.Errorf("a right first guess should score 0: %q", body)
	}
}

func TestHint(t *testing.T) {
	h := newTestHandler(t, dayClock)
	do := client(h)
	person := answerPerson()
	hint := person.Hints[0]
	if body := do("POST", "/ask/9", p1).Body.String(); strings.Contains(body, hint) {
		t.Fatalf("the hint asked first should be ignored: %q", body)
	}
	for _, q := range []string{"0", "1", "2", "3", "4"} {
		do("POST", "/ask/"+q, p1)
	}
	if body := do("POST", "/ask/9", p1).Body.String(); !strings.Contains(body, hint) {
		t.Fatalf("the hint after 5 questions is missing: %q", body)
	}
	if body := do("POST", "/guess", guessForm("1")).Body.String(); !strings.Contains(body, "Score 8: 5 questions, 1 hint &#43;3, 0 misses") {
		t.Errorf("a right guess after the hint: %q", body)
	}
}

func TestTwoHints(t *testing.T) {
	h := newTestHandler(t, func() time.Time { return day.Add(24 * time.Hour) }) // puzzle 2: Michael Jackson
	do := client(h)
	p2 := url.Values{"puzzle": {"2"}}
	person := testPeople[2]
	for _, q := range []string{"0", "1", "2", "3", "4"} {
		do("POST", "/ask/"+q, p2)
	}
	body := do("POST", "/ask/9", p2).Body.String()
	if !strings.Contains(body, person.Hints[0]) || strings.Contains(body, person.Hints[1]) || !strings.Contains(body, "Use another hint") {
		t.Fatalf("after the first hint: %q", body)
	}
	body = do("POST", "/ask/9", p2).Body.String()
	if !strings.Contains(body, person.Hints[1]) || strings.Contains(body, `hx-post="/ask/9"`) {
		t.Fatalf("after the second hint: %q", body)
	}
	if body := do("POST", "/guess", url.Values{"person": {"3"}, "puzzle": {"2"}}).Body.String(); !strings.Contains(body, "Score 11: 5 questions, 2 hints &#43;6, 0 misses") {
		t.Errorf("a right guess after two hints: %q", body)
	}
}

func TestGiveUp(t *testing.T) {
	h := newTestHandler(t, dayClock)
	if body := client(h)("POST", "/giveup", p1).Body.String(); !strings.Contains(body, "You gave up.") || !strings.Contains(body, "0 questions, 0 misses") {
		t.Errorf("give up as the first action: %q", body)
	}
	do := client(h)
	do("POST", "/ask/1", p1)
	card := do("POST", "/giveup", p1).Body.String()
	for _, want := range []string{"You gave up.", "Taylor Swift", "1 question, 0 misses"} {
		if !strings.Contains(card, want) {
			t.Errorf("card is missing %q", want)
		}
	}
	if strings.Contains(card, "Score") || strings.Contains(card, "You got it!") {
		t.Errorf("a give up has no score and is not a win: %q", card)
	}
	if body := do("POST", "/guess", guessForm("1")).Body.String(); body != card {
		t.Errorf("a right guess after giving up changed the reply: %q", body)
	}
	if body := do("GET", "/", nil).Body.String(); !strings.Contains(body, card) {
		t.Errorf("reload does not show the card: %q", body)
	}
}

func TestNoNameWhilePlaying(t *testing.T) {
	h := newTestHandler(t, dayClock)
	do := client(h)
	name := answerPerson().Name
	replies := []string{do("POST", "/guess", guessForm("2")).Body.String(), do("POST", "/guess", guessForm("3")).Body.String()}
	for id := range domain.Questions { // every question, the hint too
		replies = append(replies, do("POST", "/ask/"+strconv.Itoa(id), p1).Body.String())
	}
	for _, body := range replies {
		if strings.Contains(body, name) {
			t.Fatalf("reply for a game still being played gives away %s: %q", name, body)
		}
	}
}

// Right guesses and give ups at the same moment: the first one ends the game and every reply shows that same ending.
func TestFinishAtTheSameTime(t *testing.T) {
	h := newTestHandler(t, dayClock)
	cookie := client(h)("POST", "/ask/0", p1).Result().Cookies()[0]
	bodies := make([]string, 20)
	var wg sync.WaitGroup
	for i := range bodies {
		wg.Go(func() {
			path, form := "/guess", guessForm("1")
			if i%2 == 1 {
				path, form = "/giveup", p1
			}
			req := httptest.NewRequest("POST", path, strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			req.AddCookie(cookie)
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			bodies[i] = rec.Body.String()
		})
	}
	wg.Wait()
	if !strings.Contains(bodies[0], "Taylor Swift") {
		t.Fatalf("expected a result card: %q", bodies[0])
	}
	for _, body := range bodies {
		if body != bodies[0] {
			t.Fatalf("replies disagree on how the game ended:\n%q\n%q", bodies[0], body)
		}
	}
}
