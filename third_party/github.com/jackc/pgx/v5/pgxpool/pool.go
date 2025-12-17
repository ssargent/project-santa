package pgxpool

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

type Pool struct{}

func New(_ context.Context, _ string) (*Pool, error) {
	return &Pool{}, nil
}

func (p *Pool) Query(_ context.Context, _ string, _ ...any) (pgx.Rows, error) {
	return &emptyRows{}, nil
}

func (p *Pool) QueryRow(_ context.Context, _ string, _ ...any) pgx.Row {
	return &singleRow{err: pgx.ErrNoRows}
}

func (p *Pool) Close() {}

type emptyRows struct{}

func (r *emptyRows) Next() bool          { return false }
func (r *emptyRows) Scan(_ ...any) error { return errors.New("no rows to scan") }
func (r *emptyRows) Close()              {}
func (r *emptyRows) Err() error          { return nil }

type singleRow struct {
	err error
}

func (r *singleRow) Scan(_ ...any) error { return r.err }
