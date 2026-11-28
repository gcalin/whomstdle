// Package postgres stores the catalog (people and the schedule) in Postgres.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/sqlcdb"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// Catalog looks up people and the person for each puzzle.
type Catalog struct{ q *sqlcdb.Queries }

// NewCatalog returns a Catalog that uses pool.
func NewCatalog(pool *pgxpool.Pool) *Catalog {
	return &Catalog{q: sqlcdb.New(pool)}
}

// PersonFor returns the person for puzzle p. ok is false when there is no such puzzle.
func (c *Catalog) PersonFor(ctx context.Context, p domain.Puzzle) (domain.Person, bool, error) {
	row, err := c.q.PersonFor(ctx, int32(p))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Person{}, false, nil
	}
	if err != nil {
		return domain.Person{}, false, fmt.Errorf("person for puzzle %d: %w", p, err)
	}
	return domain.Person{
		ID:      domain.PersonID(row.ID),
		Name:    row.Name,
		Aliases: row.Aliases,
		Answers: answers(row),
		Hints:   row.Hints,
	}, true, nil
}
