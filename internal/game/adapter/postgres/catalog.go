// Package postgres stores the catalog (people and the schedule) in Postgres.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"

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

// Names returns the people with these IDs, without their answers. Unknown IDs are left out.
func (c *Catalog) Names(ctx context.Context, ids []domain.PersonID) ([]domain.PersonName, error) {
	// The column is an int32, so a bigger ID cannot belong to anyone. Skip it, do not wrap it.
	ints := make([]int32, 0, len(ids))
	for _, id := range ids {
		if id >= 0 && id <= math.MaxInt32 {
			ints = append(ints, int32(id))
		}
	}
	if len(ints) == 0 {
		return nil, nil
	}
	rows, err := c.q.Names(ctx, ints)
	if err != nil {
		return nil, fmt.Errorf("names: %w", err)
	}
	names := make([]domain.PersonName, len(rows))
	for i, r := range rows {
		names[i] = domain.PersonName{ID: domain.PersonID(r.ID), Name: r.Name, Aliases: r.Aliases}
	}
	return names, nil
}

// AllNames returns every person without their answers, in any order.
func (c *Catalog) AllNames(ctx context.Context) ([]domain.PersonName, error) {
	rows, err := c.q.AllNames(ctx)
	if err != nil {
		return nil, fmt.Errorf("all names: %w", err)
	}
	names := make([]domain.PersonName, len(rows))
	for i, r := range rows {
		names[i] = domain.PersonName{ID: domain.PersonID(r.ID), Name: r.Name, Aliases: r.Aliases}
	}
	return names, nil
}

// LastPuzzle returns the highest scheduled puzzle, or 0 when there is none.
func (c *Catalog) LastPuzzle(ctx context.Context) (domain.Puzzle, error) {
	n, err := c.q.LastPuzzle(ctx)
	if err != nil {
		return 0, fmt.Errorf("last puzzle: %w", err)
	}
	return domain.Puzzle(n), nil
}
