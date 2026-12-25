package main

import (
	"encoding/json"
	"io/fs"
	"log/slog"
	"net/http"
	"time"

	"github.com/elojah/scraper"
)

// day is a local day of every series: 23 or 25 hours when clocks change.
type day struct {
	Date    string            `json:"date"`
	From    time.Time         `json:"from"`
	To      time.Time         `json:"to"`
	Series  map[string]series `json:"series"`
	Sources []status          `json:"sources"`
}

type series struct {
	Unit   string  `json:"unit"`
	Points []point `json:"points"`
}

type point struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
	Value float64   `json:"value"`
}

// routes serves the client from static, and GET /api/day?date=2026-12-25, today in loc by default.
func routes(st *store, loc *time.Location, static fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(static))
	mux.HandleFunc("GET /api/day", func(w http.ResponseWriter, r *http.Request) {
		date := r.URL.Query().Get("date")
		if date == "" {
			date = time.Now().In(loc).Format(time.DateOnly)
		}
		from, err := time.ParseInLocation(time.DateOnly, date, loc)
		if err != nil {
			http.Error(w, "date is not YYYY-MM-DD", http.StatusBadRequest)

			return
		}

		d := day{Date: date, From: from, To: from.AddDate(0, 0, 1)}
		stored, err := st.between(r.Context(), d.From, d.To)
		if err == nil {
			d.Series = view(stored)
			d.Sources, err = st.statuses(r.Context())
		}
		if err != nil {
			slog.Error("day not read", "date", date, "err", err) //nolint:gosec // a date, parsed
			http.Error(w, "database error", http.StatusInternalServerError)

			return
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(d); err != nil {
			slog.Error("day not written", "err", err)
		}
	})

	return mux
}

// view is stored as the API writes it.
func view(stored map[string]scraper.Series) map[string]series {
	v := make(map[string]series, len(stored))
	for name, s := range stored {
		points := make([]point, 0, len(s.Points))
		for _, p := range s.Points {
			points = append(points, point{Start: p.Start, End: p.End(), Value: p.Value})
		}
		v[name] = series{Unit: s.Unit, Points: points}
	}

	return v
}
