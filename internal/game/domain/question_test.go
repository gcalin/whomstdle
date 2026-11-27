package domain

import "testing"

func TestValid(t *testing.T) {
	for _, q := range Questions {
		if !q.Valid() {
			t.Errorf("%d should be valid", q)
		}
	}
	for _, q := range []Question{-1, 10} {
		if q.Valid() {
			t.Errorf("%d should not be valid", q)
		}
	}
}

// If this fails, you renumbered a question. Stored games would then point to the
// wrong questions. Undo the change.
func TestQuestionNumbers(t *testing.T) {
	tests := []struct {
		q    Question
		want int
	}{
		{Alive, 0},
		{Gender, 1},
		{Field, 2},
		{Continent, 3},
		{BirthDecade, 4},
		{ActiveEra, 5},
		{Languages, 6},
		{PublicRole, 7},
		{Awards, 8},
		{Hint, 9},
	}
	if len(tests) != len(Questions) {
		t.Fatalf("table has %d rows, Questions has %d: add the new question to the table", len(tests), len(Questions))
	}
	for _, tt := range tests {
		if int(tt.q) != tt.want {
			t.Errorf("question %d has number %d, want %d", tt.q, int(tt.q), tt.want)
		}
	}
}
