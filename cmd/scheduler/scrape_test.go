package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"sync/atomic"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/elojah/scraper"
	"github.com/elojah/scraper/entsoe"
)

// rule is main's default.
const rule = "FREQ=MINUTELY;INTERVAL=30"

func paris(t *testing.T) *time.Location {
	t.Helper()

	loc, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		t.Fatal(err)
	}

	return loc
}

func openTemp(t *testing.T) *store {
	t.Helper()

	st, err := open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}

	return st
}

// answer is a series of one point at from.
func answer(from time.Time) map[string]scraper.Series {
	return map[string]scraper.Series{"price": {Unit: "EUR/MWh", Points: []scraper.Point{{Start: from, Duration: time.Hour, Value: 1}}}}
}

// bubble runs f in a synctest bubble, whose clock starts on 1 January 2000, with srcs scraped until f returns.
func bubble(t *testing.T, srcs []source, f func(t *testing.T, st *store)) {
	t.Helper()

	loc := paris(t)
	synctest.Test(t, func(t *testing.T) {
		// rule starts in 2026.
		time.Sleep(time.Until(time.Date(2026, 12, 25, 16, 10, 0, 0, loc)))
		st := openTemp(t)
		s, err := scrape(t.Context(), st, srcs, rule, loc)
		if err != nil {
			t.Fatal(err)
		}
		f(t, st)
		if err := s.stop(t.Context()); err != nil {
			t.Error(err)
		}
		if err := st.Close(); err != nil {
			t.Error(err)
		}
	})
}

// check checks source i's status.
func check(t *testing.T, st *store, i int, fetched bool, failure string) {
	t.Helper()

	statuses, err := st.statuses(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if got := statuses[i]; (got.FetchedAt != nil) != fetched || got.Error != failure {
		t.Errorf("%+v, want fetched %t, error %q", got, fetched, failure)
	}
}

// TestScrape checks the fetch at start, then at each time of the rule, and the range asked.
func TestScrape(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	loc := paris(t)
	bubble(t, []source{{"a", func(_ context.Context, from, to time.Time) (map[string]scraper.Series, error) {
		calls.Add(1)
		if !from.Equal(time.Date(2026, 12, 18, 0, 0, 0, 0, loc)) || !to.Equal(time.Date(2026, 12, 27, 0, 0, 0, 0, loc)) {
			t.Errorf("%s to %s, want 18 to 27 December", from, to)
		}

		return answer(from), nil
	}}}, func(t *testing.T, st *store) {
		t.Helper()
		// 16:10, then 16:30, 17:00 and 17:30.
		for _, want := range []int32{1, 2, 3, 4} {
			time.Sleep(time.Second)
			if got := calls.Load(); got != want {
				t.Fatalf("%d fetches at %s, want %d", got, time.Now().In(loc), want)
			}
			time.Sleep(time.Until(time.Now().Truncate(30 * time.Minute).Add(30 * time.Minute)))
		}
		check(t, st, 0, true, "")
	})
}

// TestScrape_Retry checks that a network error is retried until it passes, whatever the source before does.
func TestScrape_Retry(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	bubble(t, []source{
		{"stuck", func(ctx context.Context, _, _ time.Time) (map[string]scraper.Series, error) {
			<-ctx.Done()

			return nil, ctx.Err()
		}},
		{"flaky", func(_ context.Context, from, _ time.Time) (map[string]scraper.Series, error) {
			if calls.Add(1) < 3 {
				return nil, &entsoe.ReadError{Err: io.ErrUnexpectedEOF}
			}

			return answer(from), nil
		}},
	}, func(t *testing.T, st *store) {
		t.Helper()
		time.Sleep(time.Minute)
		if got := calls.Load(); got != 3 {
			t.Errorf("%d fetches, want 3", got)
		}
		check(t, st, 0, false, "")
		check(t, st, 1, true, "")
	})
}

// TestScrape_Fail checks that a source failing for good, or panicking, keeps its last answer and why, until it passes.
func TestScrape_Fail(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		name  string
		fail  func() error
		calls int32
		want  string
	}{
		{"unauthorized", func() error { return &entsoe.StatusError{StatusCode: http.StatusUnauthorized} }, 1, "entsoe: HTTP 401 Unauthorized"},
		{"unavailable", func() error { return &entsoe.StatusError{StatusCode: http.StatusServiceUnavailable} }, 5, "entsoe: HTTP 503 Service Unavailable"},
		{"panic", func() error { panic("oops") }, 1, "subscriber 1: panic: oops"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int32
			var failing atomic.Bool
			bubble(t, []source{{"a", func(_ context.Context, from, _ time.Time) (map[string]scraper.Series, error) {
				calls.Add(1)
				if failing.Load() {
					return nil, c.fail()
				}

				return answer(from), nil
			}}}, func(t *testing.T, st *store) {
				t.Helper()
				time.Sleep(time.Second)
				check(t, st, 0, true, "")

				failing.Store(true)
				calls.Store(0)
				time.Sleep(25 * time.Minute)
				if got := calls.Load(); got != c.calls {
					t.Errorf("%d fetches, want %d", got, c.calls)
				}
				check(t, st, 0, true, c.want)
				if series, err := st.between(t.Context(), time.Unix(0, 0), time.Now()); err != nil || len(series["price"].Points) != 1 {
					t.Errorf("%v, %v, want the point kept", series, err)
				}

				failing.Store(false)
				time.Sleep(30 * time.Minute)
				check(t, st, 0, true, "")
			})
		})
	}
}

func TestScrape_Rule(t *testing.T) {
	t.Parallel()

	st := openTemp(t)
	defer func() { _ = st.Close() }()
	if _, err := scrape(t.Context(), st, nil, "FREQ=OFTEN", time.UTC); err == nil {
		t.Fatal("no error")
	}
}

func TestRetryable(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		err  error
		want bool
	}{
		{&entsoe.ReadError{Err: io.ErrUnexpectedEOF}, true},
		{&net.OpError{Op: "dial", Err: syscall.ECONNREFUSED}, true},
		{&entsoe.StatusError{StatusCode: http.StatusTooManyRequests}, true},
		// ENTSO-E's gateway timing out.
		{&entsoe.StatusError{StatusCode: 599}, true},
		{&entsoe.AcknowledgementError{StatusCode: http.StatusServiceUnavailable}, true},
		{&entsoe.AcknowledgementError{StatusCode: http.StatusUnauthorized}, false},
		{&entsoe.AcknowledgementError{StatusCode: http.StatusBadRequest}, false},
		{&entsoe.StatusError{StatusCode: http.StatusNotFound}, false},
		{&entsoe.DocumentError{Reason: "no point"}, false},
		{entsoe.ErrNoData, false},
	} {
		if got := retryable(c.err); got != c.want {
			t.Errorf("retryable(%v) = %t, want %t", c.err, got, c.want)
		}
	}
}
