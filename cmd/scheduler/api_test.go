package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"
)

func TestDay(t *testing.T) {
	t.Parallel()

	loc := paris(t)
	st := openTemp(t)
	t.Cleanup(func() { _ = st.Close() })
	if err := st.add(t.Context(), "load"); err != nil {
		t.Fatal(err)
	}
	// Quarter-hours of 24 to 26 October 2026, the 25th being 25 hours.
	vs := make([]float64, 4*(24+25+24))
	for i := range vs {
		vs[i] = float64(i)
	}
	if err := st.save(t.Context(), "load", noon, values(time.Date(2026, 10, 24, 0, 0, 0, 0, loc), 15*time.Minute, vs...)); err != nil {
		t.Fatal(err)
	}
	h := routes(st, loc, fstest.MapFS{"index.html": {Data: []byte("client")}})

	for _, c := range []struct {
		date   string
		status int
		points int
		first  float64
	}{
		{"2026-10-24", http.StatusOK, 96, 0},
		{"2026-10-25", http.StatusOK, 100, 96},
		{"2026-10-26", http.StatusOK, 96, 196},
		{"2026-10-27", http.StatusOK, 0, 0},
		{"yesterday", http.StatusBadRequest, 0, 0},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/day?date="+c.date, nil))
		if w.Code != c.status {
			t.Fatalf("%s: %d, want %d", c.date, w.Code, c.status)
		}
		if c.status != http.StatusOK {
			continue
		}
		var d day
		if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
			t.Fatal(err)
		}
		points := d.Series["load"].Points
		if len(points) != c.points || len(d.Sources) != 1 {
			t.Fatalf("%s: %d points and %d sources, want %d and 1", c.date, len(points), len(d.Sources), c.points)
		}
		if c.points > 0 && (points[0].Value != c.first || !points[0].Start.Equal(d.From) || !points[c.points-1].End.Equal(d.To)) {
			t.Errorf("%s: %v to %v, want %v from %s to %s", c.date, points[0], points[c.points-1], c.first, d.From, d.To)
		}
	}
}

func TestDay_Today(t *testing.T) {
	t.Parallel()

	loc := paris(t)
	st := openTemp(t)
	t.Cleanup(func() { _ = st.Close() })
	w := httptest.NewRecorder()
	routes(st, loc, fstest.MapFS{}).ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/day", nil))
	var d day
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if now := time.Now(); now.Before(d.From) || !now.Before(d.To) || d.Sources == nil || d.Series == nil {
		t.Errorf("%+v, want today, without null", d)
	}
}
