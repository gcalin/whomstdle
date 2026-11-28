package domain

// PersonID is a person's fixed ID. Never change or reuse one.
type PersonID int

type Person struct {
	ID      PersonID
	Name    string
	Aliases []string
	Answers map[Question]string
	Hints   []string // in the order they are shown
}

// PersonName is a person without their answers: safe to send to the page.
type PersonName struct {
	ID      PersonID
	Name    string
	Aliases []string
}

func (p *Person) Answer(q Question) string {
	return p.Answers[q]
}
