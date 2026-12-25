package main

import (
	"context"
	"database/sql"
	_ "embed"
	"errors"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver, without cgo

	"github.com/elojah/scraper"
)

//go:embed schema.sql
var schema string

// store keeps series and what became of each source in SQLite.
type store struct {
	*sql.DB
}

// status is a source's: when it was last fetched, nil if never, and why it failed since, if it did.
type status struct {
	Name      string     `json:"name"`
	FetchedAt *time.Time `json:"fetched_at"`
	Error     string     `json:"error"`
}

// open opens the database at path, creating it if need be.
func open(ctx context.Context, path string) (*store, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	// One writer: SQLite has one anyway.
	db.SetMaxOpenConns(1)
	if _, err := db.ExecContext(ctx, schema); err != nil {
		return nil, errors.Join(err, db.Close())
	}

	return &store{DB: db}, nil
}

// add makes source known, if it is not.
func (s *store) add(ctx context.Context, source string) error {
	_, err := s.ExecContext(ctx, `INSERT INTO sources (name) VALUES (?) ON CONFLICT DO NOTHING`, source)

	return err
}

// save keeps what source answered at. Each series replaces the points its span overlaps, whatever their resolution.
func (s *store) save(ctx context.Context, source string, at time.Time, series map[string]scraper.Series) error {
	tx, err := s.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// Does nothing once committed.
	defer func() { _ = tx.Rollback() }()

	insert, err := tx.PrepareContext(ctx, `INSERT INTO points (series, start, duration, value, unit) VALUES (?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer func() { _ = insert.Close() }()

	for name, sr := range series {
		if len(sr.Points) == 0 {
			continue
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM points WHERE series = ? AND start < ? AND start + duration > ?`,
			name, sr.End().Unix(), sr.Points[0].Start.Unix()); err != nil {
			return err
		}
		for _, p := range sr.Points {
			if _, err := insert.ExecContext(ctx, name, p.Start.Unix(), int64(p.Duration.Seconds()), p.Value, sr.Unit); err != nil {
				return err
			}
		}
	}
	if _, err := tx.ExecContext(ctx, `UPDATE sources SET fetched_at = ?, error = '' WHERE name = ?`, at.Unix(), source); err != nil {
		return err
	}

	return tx.Commit()
}

// fail keeps why source failed, until it is saved again.
func (s *store) fail(ctx context.Context, source string, cause error) error {
	_, err := s.ExecContext(ctx, `UPDATE sources SET error = ? WHERE name = ?`, cause.Error(), source)

	return err
}

// between returns each series' points starting in [from, to), without the series that have none.
func (s *store) between(ctx context.Context, from, to time.Time) (map[string]scraper.Series, error) {
	rows, err := s.QueryContext(ctx,
		`SELECT series, start, duration, value, unit FROM points WHERE start >= ? AND start < ? ORDER BY series, start`,
		from.Unix(), to.Unix())
	if err != nil {
		return nil, err
	}
	// rows.Err reports what Close would.
	defer func() { _ = rows.Close() }()

	series := make(map[string]scraper.Series)
	for rows.Next() {
		var (
			name, unit      string
			start, duration int64
			value           float64
		)
		if err := rows.Scan(&name, &start, &duration, &value, &unit); err != nil {
			return nil, err
		}
		series[name] = scraper.Series{Unit: unit, Points: append(series[name].Points, scraper.Point{
			Start: time.Unix(start, 0).UTC(), Duration: time.Duration(duration) * time.Second, Value: value,
		})}
	}

	return series, rows.Err()
}

// statuses returns every source's, in the order they were added.
func (s *store) statuses(ctx context.Context) ([]status, error) {
	rows, err := s.QueryContext(ctx, `SELECT name, fetched_at, error FROM sources ORDER BY rowid`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	statuses := []status{}
	for rows.Next() {
		var (
			st status
			at sql.NullInt64
		)
		if err := rows.Scan(&st.Name, &at, &st.Error); err != nil {
			return nil, err
		}
		if at.Valid {
			t := time.Unix(at.Int64, 0).UTC()
			st.FetchedAt = &t
		}
		statuses = append(statuses, st)
	}

	return statuses, rows.Err()
}
