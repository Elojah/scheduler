package main

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/elojah/scraper"
)

var noon = time.Date(2026, 12, 25, 12, 0, 0, 0, time.UTC)

// values is a load of vs, of d each, back to back from start.
func values(start time.Time, d time.Duration, vs ...float64) map[string]scraper.Series {
	s := scraper.Series{Unit: "MW"}
	for i, v := range vs {
		s.Points = append(s.Points, scraper.Point{Start: start.Add(time.Duration(i) * d), Duration: d, Value: v})
	}

	return map[string]scraper.Series{"load": s}
}

// TestStore_Save checks that a revision replaces what its span overlaps, at another resolution too, and nothing else,
// and that the database reopens as it was.
func TestStore_Save(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "test.db")
	st, err := open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if err := st.add(t.Context(), "load"); err != nil {
		t.Fatal(err)
	}
	for _, series := range []map[string]scraper.Series{
		values(noon, time.Hour, 1, 2, 3, 4),
		// From within the second hour to the third's end.
		values(noon.Add(90*time.Minute), 30*time.Minute, 20, 30, 31),
		// An empty series replaces nothing.
		{"load": {}},
	} {
		if err := st.save(t.Context(), "load", noon, series); err != nil {
			t.Fatal(err)
		}
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	if st, err = open(t.Context(), path); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = st.Close() }()
	got, err := st.between(t.Context(), noon, noon.Add(4*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	want := values(noon.Add(90*time.Minute), 30*time.Minute, 20, 30, 31)["load"]
	want.Points = append([]scraper.Point{{Start: noon, Duration: time.Hour, Value: 1}}, want.Points...)
	want.Points = append(want.Points, scraper.Point{Start: noon.Add(3 * time.Hour), Duration: time.Hour, Value: 4})
	if !reflect.DeepEqual(got["load"], want) {
		t.Errorf("%v, want %v", got["load"], want)
	}
	check(t, st, 0, true, "")
}
