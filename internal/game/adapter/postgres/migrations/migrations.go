// Package migrations holds the database schema, as numbered goose migrations.
package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io"

	"github.com/pressly/goose/v3"
)

//go:embed *.sql
var files embed.FS

// Up runs every migration that has not run yet.
func Up(ctx context.Context, db *sql.DB) error {
	p, err := newProvider(db)
	if err != nil {
		return err
	}
	_, err = p.Up(ctx)
	return err
}

// Down undoes the last migration.
func Down(ctx context.Context, db *sql.DB) error {
	p, err := newProvider(db)
	if err != nil {
		return err
	}
	_, err = p.Down(ctx)
	return err
}

// Status prints which migrations have run.
func Status(ctx context.Context, db *sql.DB, w io.Writer) error {
	p, err := newProvider(db)
	if err != nil {
		return err
	}
	list, err := p.Status(ctx)
	if err != nil {
		return err
	}
	for _, m := range list {
		_, err := fmt.Fprintf(w, "%-20s %s\n", m.Source.Path, m.State)
		if err != nil {
			return err
		}
	}
	return nil
}

func newProvider(db *sql.DB) (*goose.Provider, error) {
	return goose.NewProvider(goose.DialectPostgres, db, files)
}
