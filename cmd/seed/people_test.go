package main

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

const head = "id,name,aliases,alive,gender,field,country,birth_decade,active_era,languages,public_role,awards,hints\n"

// goodRow is a good row. Its fields are in the same order as the header.
var goodRow = []string{"3", "Michael Jackson", "MJ|King of Pop", "No", "Man", "Music", "United States", "1950s", "1970s, 1980s", "English", "Yes", "No", "Vague|Clear"}

// line writes goodRow as a CSV line, with the field at index i replaced by value.
// Use i = -1 to change nothing.
func line(i int, value string) string {
	row := slices.Clone(goodRow)
	if i >= 0 {
		row[i] = value
	}
	for j, f := range row {
		if strings.Contains(f, ",") {
			row[j] = `"` + f + `"`
		}
	}
	return strings.Join(row, ",") + "\n"
}

func TestReadPeopleGood(t *testing.T) {
	second := strings.Replace(line(-1, ""), "3,Michael Jackson", "4,Prince", 1)
	got, err := readPeople(strings.NewReader(head + line(-1, "") + second))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d people, want 2", len(got))
	}
	p := got[0]
	if p.ID != 3 || p.Name != "Michael Jackson" {
		t.Errorf("wrong person: %+v", p)
	}
	if !slices.Equal(p.Aliases, []string{"MJ", "King of Pop"}) {
		t.Errorf("aliases = %v", p.Aliases)
	}
	if !slices.Equal(p.Hints, []string{"Vague", "Clear"}) {
		t.Errorf("hints = %v", p.Hints)
	}
	want := map[domain.Question]string{
		domain.Alive: "No", domain.Gender: "Man", domain.Field: "Music", domain.Country: "United States",
		domain.BirthDecade: "1950s", domain.ActiveEra: "1970s, 1980s", domain.Languages: "English",
		domain.PublicRole: "Yes", domain.Awards: "No", // different, so swapped columns are noticed
	}
	if !maps.Equal(p.Answers, want) {
		t.Errorf("answers = %v, want %v", p.Answers, want)
	}
}

func TestReadPeopleNotesAndOldDates(t *testing.T) {
	row := strings.Replace(line(5, "Literature & art (though it was never a career)"), "1950s", "Around 470 BC", 1)
	row = strings.Replace(row, `"1970s, 1980s"`, `"350s BC, Around 30 AD (some say 33 AD), 1870s"`, 1)
	if _, err := readPeople(strings.NewReader(head + row)); err != nil {
		t.Error(err)
	}
}

func TestReadPeopleBOM(t *testing.T) {
	if _, err := readPeople(strings.NewReader("\xef\xbb\xbf" + head + line(-1, ""))); err != nil {
		t.Error(err)
	}
}

func TestReadPeopleProblems(t *testing.T) {
	tests := []struct {
		name string
		body string
		want string
	}{
		{"wrong header", "id,name\n", "line 1: the header must be id,name,aliases"},
		{"bad id", head + line(0, "x"), `line 2: id "x" must be a whole number of at least 1`},
		{"id below 1", head + line(0, "0"), `line 2: id "0" must be a whole number of at least 1`},
		{"same id", head + line(-1, "") + line(1, "Prince"), "line 3: id 3 appears twice"},
		{"empty name", head + line(1, ""), "line 2: name is empty"},
		{"name of spaces", head + line(1, "  "), "line 2: name is empty"},
		{"spaces around name", head + line(1, "Prince "), `line 2: name "Prince " has spaces at the start or end`},
		{"same name", head + line(-1, "") + line(0, "4"), `line 3: name "Michael Jackson" appears twice`},
		{"empty alias", head + line(2, "MJ||King"), "line 2: alias is empty"},
		{"empty answer", head + line(6, ""), "line 2: country is empty"},
		{"bad value", head + line(3, "Maybe"), `line 2: alive has the value "Maybe", which is not allowed`},
		{"bad decade in a list", head + line(8, "1970s, 1985s"), `line 2: active_era has the value "1985s", which is not allowed`},
		{"note does not hide a bad value", head + line(4, "Robot (x)"), `line 2: gender has the value "Robot", which is not allowed`},
		{"bad approximate year", head + line(7, "About 470 BC"), `line 2: birth_decade has the value "About 470 BC", which is not allowed`},
		{"no hint", head + line(12, ""), "line 2: hint is empty"},
		{"empty hint", head + line(12, "a||b"), "line 2: hint is empty"},
		{"missing fields", head + "3,Name\n", "line 2: expected 13 fields, found 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readPeople(strings.NewReader(tt.body))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %v, want it to contain %q", err, tt.want)
			}
		})
	}
}

func TestReadPeopleReportsEveryProblem(t *testing.T) {
	body := head + line(3, "Maybe") + line(4, "Robot")
	_, err := readPeople(strings.NewReader(body))
	if err == nil || !strings.Contains(err.Error(), "line 2: alive") || !strings.Contains(err.Error(), "line 3: gender") {
		t.Errorf("error = %v, want problems on line 2 and line 3", err)
	}
}

func TestColumnsCoverEveryQuestion(t *testing.T) {
	var got []domain.Question
	for _, c := range columns {
		got = append(got, c.question)
	}
	var want []domain.Question
	for _, q := range domain.Questions {
		if q != domain.Hint {
			want = append(want, q)
		}
	}
	if !slices.Equal(got, want) {
		t.Errorf("columns have questions %v, want %v", got, want)
	}
}
