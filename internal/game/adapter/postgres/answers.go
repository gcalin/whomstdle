package postgres

import (
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/sqlcdb"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// answers maps the answer columns of a people row to questions.
func answers(r sqlcdb.Person) map[domain.Question]string {
	return map[domain.Question]string{
		domain.Alive:       r.Alive,
		domain.Gender:      r.Gender,
		domain.Field:       r.Field,
		domain.Country:     r.Country,
		domain.BirthDecade: r.BirthDecade,
		domain.ActiveEra:   r.ActiveEra,
		domain.Languages:   r.Languages,
		domain.PublicRole:  r.PublicRole,
		domain.Awards:      r.Awards,
	}
}

// upsertParams is the reverse of answers: it turns a person into the columns of a people row.
func upsertParams(p domain.Person) sqlcdb.UpsertPersonParams {
	return sqlcdb.UpsertPersonParams{
		ID:          int32(p.ID),
		Name:        p.Name,
		Aliases:     p.Aliases,
		Alive:       p.Answers[domain.Alive],
		Gender:      p.Answers[domain.Gender],
		Field:       p.Answers[domain.Field],
		Country:     p.Answers[domain.Country],
		BirthDecade: p.Answers[domain.BirthDecade],
		ActiveEra:   p.Answers[domain.ActiveEra],
		Languages:   p.Answers[domain.Languages],
		PublicRole:  p.Answers[domain.PublicRole],
		Awards:      p.Answers[domain.Awards],
		Hints:       p.Hints,
	}
}

// toPerson turns a people row into a person.
func toPerson(r sqlcdb.Person) domain.Person {
	return domain.Person{
		ID:      domain.PersonID(r.ID),
		Name:    r.Name,
		Aliases: r.Aliases,
		Answers: answers(r),
		Hints:   r.Hints,
	}
}
