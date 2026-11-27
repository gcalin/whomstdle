package memory

import (
	"context"
	"slices"

	"github.com/gcalin/whomstdle/internal/game/domain"
)

// Catalog looks up people and the person for each puzzle.
type Catalog struct {
	people   []domain.Person
	schedule []domain.PersonID // schedule[n-1] is the person for puzzle n
}

// NewCatalog returns the built-in people and schedule.
func NewCatalog() *Catalog { return &Catalog{people: people, schedule: schedule} }

// Names returns the people with these IDs, without their answers. Unknown IDs are left out.
func (c *Catalog) Names(ctx context.Context, ids []domain.PersonID) ([]domain.PersonName, error) {
	r := []domain.PersonName{}
	for _, p := range c.people {
		if slices.Contains(ids, p.ID) {
			r = append(r, personName(p))
		}
	}
	return r, nil
}

func personName(p domain.Person) domain.PersonName {
	return domain.PersonName{ID: p.ID, Name: p.Name, Aliases: p.Aliases}
}

// AllNames returns every person without their answers, in a new slice.
func (c *Catalog) AllNames(ctx context.Context) ([]domain.PersonName, error) {
	r := make([]domain.PersonName, 0, len(c.people))
	for _, p := range c.people {
		r = append(r, personName(p))
	}
	return r, nil
}

func (c *Catalog) PersonFor(ctx context.Context, p domain.Puzzle) (domain.Person, bool, error) {
	id := c.schedule[int(p-1)%len(c.schedule)] // wraps if the schedule runs out; a test warns a week before
	for _, person := range c.people {
		if person.ID == id {
			return person, true, nil
		}
	}
	return domain.Person{}, true, nil
}
