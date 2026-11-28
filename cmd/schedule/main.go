// Command schedule picks the people for the next 30 puzzles: go run ./cmd/schedule [--write].
// Without --write it only shows them. It reads the database address from DATABASE_URL.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// days is how many puzzles one run schedules.
const days = 30

func main() {
	err := run(context.Background(), os.Getenv("DATABASE_URL"), os.Args[1:], time.Now(), os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dbURL string, args []string, now time.Time, out io.Writer) error {
	flags := flag.NewFlagSet("schedule", flag.ContinueOnError)
	write := flags.Bool("write", false, "save the new puzzles")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("usage: go run ./cmd/schedule [--write]")
	}
	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	last, recent, err := postgres.Recent(ctx, pool, gap)
	if err != nil {
		return err
	}
	first := max(last+1, domain.Current(now))
	everyone, err := postgres.NewCatalog(pool).AllNames(ctx)
	if err != nil {
		return err
	}
	people := make([]domain.PersonID, len(everyone))
	nameOf := map[domain.PersonID]string{}
	for i, p := range everyone {
		people[i] = p.ID
		nameOf[p.ID] = p.Name
	}
	picked, err := pick(people, recent, days, rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())))
	if err != nil {
		return err
	}

	for i, id := range picked {
		puzzle := first + domain.Puzzle(i)
		_, err := fmt.Fprintf(out, "puzzle %d (%s): %s\n", puzzle, domain.Start(puzzle).Format(time.DateOnly), nameOf[id])
		if err != nil {
			return err
		}
	}
	if !*write {
		_, err = fmt.Fprintln(out, "preview only, run with --write to save")
		return err
	}
	if err := postgres.AddPuzzles(ctx, pool, first, picked); err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "scheduled %d puzzles\n", len(picked))
	return err
}
