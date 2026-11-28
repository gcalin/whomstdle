package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/sqlcdb"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// Recent returns the last scheduled puzzle (0 if none) and the people of the last n puzzles, oldest first.
func Recent(ctx context.Context, pool *pgxpool.Pool, n int) (domain.Puzzle, []domain.PersonID, error) {
	q := sqlcdb.New(pool)
	last, err := q.LastPuzzle(ctx)
	if err != nil {
		return 0, nil, fmt.Errorf("recent: last puzzle: %w", err)
	}
	rows, err := q.RecentPeople(ctx, int32(n))
	if err != nil {
		return 0, nil, fmt.Errorf("recent people: %w", err)
	}
	ids := make([]domain.PersonID, len(rows))
	for i, r := range rows {
		ids[i] = domain.PersonID(r)
	}
	return domain.Puzzle(last), ids, nil
}

// AddPuzzles schedules ids[0] for puzzle first, ids[1] for first+1, and so on, in one transaction.
// It refuses when first is not after the last scheduled puzzle, so a started puzzle never changes.
func AddPuzzles(ctx context.Context, pool *pgxpool.Pool, first domain.Puzzle, ids []domain.PersonID) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := sqlcdb.New(tx)
		last, err := q.LastPuzzle(ctx)
		if err != nil {
			return fmt.Errorf("add puzzles: last puzzle: %w", err)
		}
		if int32(first) <= last {
			return fmt.Errorf("add puzzles: puzzle %d is not after the last scheduled puzzle %d", first, last)
		}
		for i, id := range ids {
			err := q.InsertPuzzle(ctx, sqlcdb.InsertPuzzleParams{Number: int32(first) + int32(i), PersonID: int32(id)})
			if err != nil {
				return fmt.Errorf("add puzzles: puzzle %d: %w", int(first)+i, err)
			}
		}
		return nil
	})
}
