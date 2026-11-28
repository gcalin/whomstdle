package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

// column is one answer column of the CSV file. If allowed is nil, any text is fine.
// If list is true, the answer is a list separated by ", " and each item must be allowed.
// An answer (or list item) may end with a note in brackets, like "Music (classical)": only the part before it is checked.
type column struct {
	name     string
	question domain.Question
	allowed  func(string) bool
	list     bool
}

// oneOf allows only the given values.
func oneOf(values ...string) func(string) bool {
	return func(s string) bool { return slices.Contains(values, s) }
}

var yesNo = oneOf("Yes", "No")

// decade allows a decade ("1950s", "350s BC") or an approximate year ("Around 470 BC", "Around 1162").
var decade = regexp.MustCompile(`^(\d+0s|Around \d+)( BC| AD)?$`).MatchString

// columns are the answer columns, in the order of the CSV file.
var columns = []column{
	{"alive", domain.Alive, yesNo, false},
	{"gender", domain.Gender, oneOf("Man", "Woman", "Other"), false},
	{"field", domain.Field, nil, false},
	{"country", domain.Country, nil, false},
	{"birth_decade", domain.BirthDecade, decade, false},
	{"active_era", domain.ActiveEra, decade, true},
	{"languages", domain.Languages, nil, false},
	{"public_role", domain.PublicRole, yesNo, false},
	{"awards", domain.Awards, yesNo, false},
}

// header is the first line of the CSV file.
var header = func() []string {
	h := []string{"id", "name", "aliases"}
	for _, c := range columns {
		h = append(h, c.name)
	}
	return append(h, "hints")
}()

// readPeople reads and checks the whole file. It reports every problem, with its line number.
func readPeople(r io.Reader) ([]domain.Person, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	first, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("line 1: cannot read the header: %w", err)
	}
	first[0] = strings.TrimPrefix(first[0], "\ufeff") // some editors add a BOM
	if !slices.Equal(first, header) {
		return nil, fmt.Errorf("line 1: the header must be %s", strings.Join(header, ","))
	}

	var people []domain.Person
	var problems []error
	ids := map[domain.PersonID]bool{}
	names := map[string]bool{}
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			// A broken CSV file (for example a bad quote): we cannot go on reading.
			problems = append(problems, err)
			break
		}
		line, _ := cr.FieldPos(0)
		if len(row) != len(header) {
			problems = append(problems, fmt.Errorf("line %d: expected %d fields, found %d", line, len(header), len(row)))
			continue
		}
		p, errs := readPerson(row)
		for _, e := range errs {
			problems = append(problems, fmt.Errorf("line %d: %w", line, e))
		}
		if p.ID >= 1 && ids[p.ID] {
			problems = append(problems, fmt.Errorf("line %d: id %d appears twice", line, p.ID))
		}
		if p.Name != "" && names[p.Name] {
			problems = append(problems, fmt.Errorf("line %d: name %q appears twice", line, p.Name))
		}
		ids[p.ID] = true
		names[p.Name] = true
		people = append(people, p)
	}
	if len(problems) > 0 {
		return nil, errors.Join(problems...)
	}
	return people, nil
}

// readPerson turns one row into a person and lists the problems in it.
func readPerson(row []string) (domain.Person, []error) {
	var p domain.Person
	var errs []error

	id, err := strconv.Atoi(row[0])
	if err != nil || id < 1 {
		errs = append(errs, fmt.Errorf("id %q must be a whole number of at least 1", row[0]))
	}
	p.ID = domain.PersonID(id)

	p.Name = row[1]
	if err := checkText("name", p.Name); err != nil {
		errs = append(errs, err)
	}
	if row[2] != "" {
		p.Aliases = strings.Split(row[2], "|")
	}
	for _, a := range p.Aliases {
		if err := checkText("alias", a); err != nil {
			errs = append(errs, err)
		}
	}

	p.Answers = map[domain.Question]string{}
	for i, c := range columns {
		answer := row[3+i]
		if err := checkAnswer(c, answer); err != nil {
			errs = append(errs, err)
		}
		p.Answers[c.question] = answer
	}

	p.Hints = strings.Split(row[len(row)-1], "|")
	for _, h := range p.Hints {
		if err := checkText("hint", h); err != nil {
			errs = append(errs, err)
		}
	}
	return p, errs
}

// checkText reports text that is empty (or only spaces), or has spaces around it.
func checkText(name, text string) error {
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("%s is empty", name)
	}
	if text != strings.TrimSpace(text) {
		return fmt.Errorf("%s %q has spaces at the start or end", name, text)
	}
	return nil
}

func checkAnswer(c column, answer string) error {
	if err := checkText(c.name, answer); err != nil {
		return err
	}
	if c.allowed == nil {
		return nil
	}
	items := []string{answer}
	if c.list {
		items = strings.Split(answer, ", ")
	}
	for _, item := range items {
		if base, note, ok := strings.Cut(item, " ("); ok && strings.HasSuffix(note, ")") {
			item = base
		}
		if !c.allowed(item) {
			return fmt.Errorf("%s has the value %q, which is not allowed", c.name, item)
		}
	}
	return nil
}
