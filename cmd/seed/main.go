// Command seed puts the people of a CSV file into the database: go run ./cmd/seed [--update] <file>.
// It reads the database address from DATABASE_URL.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
)

func main() {
	err := run(context.Background(), os.Getenv("DATABASE_URL"), os.Args[1:], time.Now(), os.Stdout)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(ctx context.Context, dbURL string, args []string, now time.Time, out io.Writer) error {
	flags := flag.NewFlagSet("seed", flag.ContinueOnError)
	update := flags.Bool("update", false, "also change people that are already in the database")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return errors.New("usage: go run ./cmd/seed [--update] <file>")
	}

	file, err := os.Open(flags.Arg(0))
	if err != nil {
		return err
	}
	defer func() { _ = file.Close() }()
	people, err := readPeople(file)
	if err != nil {
		return err
	}

	if dbURL == "" {
		return errors.New("DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	err = postgres.Import(ctx, pool, people, now, *update)
	if errors.Is(err, postgres.ErrChanged) {
		return fmt.Errorf("%w\nrun with --update to change them", err)
	}
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(out, "imported %d people\n", len(people))
	return err
}
