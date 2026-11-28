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
