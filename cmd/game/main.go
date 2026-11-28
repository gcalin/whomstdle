// Command game serves the guessing game in the browser.
// It reads the database address from DATABASE_URL.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/gcalin/whomstdle/internal/game/adapter/memory"
	"github.com/gcalin/whomstdle/internal/game/adapter/postgres"
	"github.com/gcalin/whomstdle/internal/game/adapter/web"
	"github.com/gcalin/whomstdle/internal/game/app"
	"github.com/gcalin/whomstdle/internal/game/domain"
)

// minDaysLeft is how many puzzles must be scheduled after today before we warn.
const minDaysLeft = 7

// newHandler builds the whole game: storage, app and web. Tests call it with their own catalog and a fixed clock.
func newHandler(catalog app.Catalog, now func() time.Time) http.Handler {
	return web.NewHandler(app.New(memory.NewGames(), catalog, now))
}

func main() {
	ctx := context.Background()
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set, see README → Database")
	}
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("DATABASE_URL: %v", err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("cannot reach the database at DATABASE_URL: %v", err)
	}

	catalog := postgres.NewCatalog(pool)
	last, err := catalog.LastPuzzle(ctx)
	if err != nil {
		log.Fatalf("cannot read the puzzles (did you run cmd/migrate?): %v", err)
	}
	if left := int(last - domain.Current(time.Now())); left < minDaysLeft {
		log.Printf("warning: only %d puzzles scheduled after today, run cmd/schedule", max(left, 0))
	}

	addr := ":8080"
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, newHandler(catalog, time.Now)))
}
