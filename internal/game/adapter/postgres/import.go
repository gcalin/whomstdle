package postgres

import (
	"context"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres/sqlcdb"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// ErrRefused is wrapped by every error where Import refused and changed nothing.
var ErrRefused = errors.New("import refused")

// ErrChanged is also wrapped when the refusal is about changing people already in the database.
var ErrChanged = errors.New("would change people already in the database")

// Import adds new people, in one transaction. With update, it also changes existing people.
// It never deletes a person. It refuses, and changes nothing, when:
//   - an ID is not between 1 and the largest int32, or is used twice,
//   - update is false and it would change the name, aliases, answers or hints of a person already in the database,
//   - it would change the name, aliases, answers or hints of a person whose puzzle is open at now.
//
// A refusal wraps ErrRefused and lists every person it is about, by ID and name.
func Import(ctx context.Context, pool *pgxpool.Pool, people []domain.Person, now time.Time, update bool) error {
	var badIDs []domain.Person
	seen := map[domain.PersonID]bool{}
	for _, p := range people {
		if p.ID < 1 || p.ID > math.MaxInt32 || seen[p.ID] {
			badIDs = append(badIDs, p)
		}
		seen[p.ID] = true
	}
	if len(badIDs) > 0 {
		return fmt.Errorf("%w, IDs must be different and between 1 and %d: %s", ErrRefused, math.MaxInt32, list(badIDs))
	}

	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := sqlcdb.New(pool).WithTx(tx)
		rows, err := q.AllPeople(ctx)
		if err != nil {
			return fmt.Errorf("import: all people: %w", err)
		}
		stored := map[domain.PersonID]domain.Person{}
		for _, r := range rows {
			stored[domain.PersonID(r.ID)] = toPerson(r)
		}

		var writes []domain.Person // new or changed
		var changed []domain.Person
		for _, p := range people {
			if p.Aliases == nil {
				p.Aliases = []string{} // nil would be stored as NULL, which the table refuses
			}
			old, exists := stored[p.ID]
			// DeepEqual works because both sides have non-nil aliases and the same answer keys.
			if exists && reflect.DeepEqual(old, p) {
				continue
			}
			writes = append(writes, p)
			if exists {
				changed = append(changed, p)
			}
		}

		if !update && len(changed) > 0 {
			return fmt.Errorf("%w, %w: %s", ErrRefused, ErrChanged, list(changed))
		}
		var inUse []domain.Person
		current := domain.Current(now)
		for _, puzzle := range []domain.Puzzle{current, current - 1} {
			if !domain.Open(puzzle, now) {
				continue
			}
			row, err := q.PersonFor(ctx, int32(puzzle))
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			if err != nil {
				return fmt.Errorf("import: person for puzzle %d: %w", puzzle, err)
			}
			for _, p := range changed {
				if p.ID == domain.PersonID(row.ID) {
					inUse = append(inUse, p)
				}
			}
		}
		if len(inUse) > 0 {
			return fmt.Errorf("%w, would change people whose puzzle is open: %s", ErrRefused, list(inUse))
		}

		for _, p := range writes {
			if err := q.UpsertPerson(ctx, upsertParams(p)); err != nil {
				return fmt.Errorf("import: person %d %q: %w", p.ID, p.Name, err)
			}
		}
		return nil
	})
}

// list names the people by ID and name, sorted.
func list(people []domain.Person) string {
	var items []string
	for _, p := range people {
		items = append(items, fmt.Sprintf("%d %s", p.ID, p.Name))
	}
	sort.Strings(items)
	return strings.Join(items, ", ")
}
