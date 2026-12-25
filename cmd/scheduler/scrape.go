package main

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"log/slog"
	"net/http"
	"time"

	"github.com/elojah/alarm"
	"github.com/elojah/multicast"
	"github.com/elojah/multicast/message"
	"github.com/elojah/multicast/middleware"
	"github.com/elojah/multicast/subscriber"
	"github.com/elojah/rrule"
	"github.com/elojah/scraper"
	"github.com/elojah/scraper/entsoe"
)

const (
	// past is how many days before today each fetch asks again: ENTSO-E revises them.
	past = 7
	// ahead is where a fetch ends, in days from today's start: tomorrow included.
	ahead = 2
)

// source is one request to ENTSO-E, returning series by name.
type source struct {
	name  string
	fetch func(ctx context.Context, from, to time.Time) (map[string]scraper.Series, error)
}

// sources returns all of c's.
func sources(c *entsoe.Client) []source {
	return []source{
		{"prices", func(ctx context.Context, from, to time.Time) (map[string]scraper.Series, error) {
			s, err := c.DayAheadPrices(ctx, entsoe.FR, from, to)

			return map[string]scraper.Series{"price": s}, err
		}},
		{"load", func(ctx context.Context, from, to time.Time) (map[string]scraper.Series, error) {
			s, err := c.LoadForecast(ctx, entsoe.FR, from, to)

			return map[string]scraper.Series{"load": s}, err
		}},
		{"wind and solar", func(ctx context.Context, from, to time.Time) (map[string]scraper.Series, error) {
			s, err := c.WindSolarForecast(ctx, entsoe.FR, from, to)

			return map[string]scraper.Series{
				"solar":         s[entsoe.Solar],
				"wind_onshore":  s[entsoe.WindOnshore],
				"wind_offshore": s[entsoe.WindOffshore],
			}, err
		}},
	}
}

// scraping is an alarm publishing each time to fetch at to a group, of a subscriber per source.
type scraping struct {
	alarm *alarm.Alarm
	group *multicast.Group[time.Time]
	// cancel ends the fetches under way, and their retries.
	cancel context.CancelFunc
}

// scrape fetches srcs into st now, then at each time of rule in loc, until stop. Each source is fetched in a goroutine
// of its own, so that one failing holds up no other.
func scrape(ctx context.Context, st *store, srcs []source, rule string, loc *time.Location) (*scraping, error) {
	r, err := rrule.Parse(rule)
	if err != nil {
		return nil, fmt.Errorf("rule %q: %w", rule, err)
	}

	// stop cancels the fetches, not the signal, so that it is what waits for them.
	ctx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	s := &scraping{alarm: alarm.New(), group: multicast.New[time.Time](), cancel: cancel}
	for _, src := range srcs {
		if err := s.subscribe(ctx, st, src, loc); err != nil {
			cancel()

			return nil, err
		}
	}

	now := time.Now()
	go func() {
		_ = s.alarm.Ring(ctx, startingNow(now, r.Between(time.Date(2026, 1, 1, 0, 0, 0, 0, loc), now, time.Time{})),
			func(ctx context.Context, at time.Time) {
				s.group.Publish(ctx, at, message.WithNonBlocking[time.Time]())
			})
	}()

	return s, nil
}

// startingNow yields now, then times.
func startingNow(now time.Time, times iter.Seq[time.Time]) iter.Seq[time.Time] {
	return func(yield func(time.Time) bool) {
		if yield(now) {
			times(yield)
		}
	}
}

// subscribe fetches src into st at each time published. A failure is retried, then kept in st.
func (s *scraping) subscribe(ctx context.Context, st *store, src source, loc *time.Location) error {
	if err := st.add(ctx, src.name); err != nil {
		return err
	}

	_, err := s.group.Subscribe(ctx, func(ctx context.Context, _ uint64, at time.Time) error {
		y, m, d := at.In(loc).Date()
		series, err := src.fetch(ctx, time.Date(y, m, d-past, 0, 0, 0, 0, loc), time.Date(y, m, d+ahead, 0, 0, 0, 0, loc))
		if err != nil {
			slog.Debug("fetch failed", "source", src.name, "err", err)

			return err
		}
		if err := st.save(ctx, src.name, time.Now(), series); err != nil {
			return err
		}
		slog.Info("fetched", "source", src.name)

		return nil
	},
		// A time due while the source retries waits for it. Others due meanwhile are dropped.
		subscriber.WithBuffer[time.Time](1),
		subscriber.WithMiddleware(
			middleware.Recover[time.Time](),
			middleware.Retry[time.Time](middleware.RetryPolicy{
				Attempts: 5, Delay: 10 * time.Second, Multiplier: 2, Jitter: 0.2, IsRetryable: retryable,
			}),
		),
		subscriber.WithErrorHandler[time.Time](func(ctx context.Context, err error) {
			// Stopping, or a time dropped: the source did not fail.
			if ctx.Err() != nil || errors.Is(err, subscriber.ErrDropped) {
				return
			}
			slog.Error("source failed", "source", src.name, "err", err)
			if err := st.fail(ctx, src.name, err); err != nil {
				slog.Error("failure not stored", "source", src.name, "err", err)
			}
		}),
	)

	return err
}

// stop ends the alarm and the fetches, and waits for them until ctx is done.
func (s *scraping) stop(ctx context.Context) error {
	s.cancel()

	return errors.Join(s.alarm.Shutdown(ctx), s.group.Shutdown(ctx))
}

// retryable reports whether err may pass if asked again soon: a network's, or ENTSO-E's gateway. What it refuses, or
// answers wrong, waits for the next time.
func retryable(err error) bool {
	if errors.Is(err, entsoe.ErrRateLimited) {
		return true
	}
	if ack := (*entsoe.AcknowledgementError)(nil); errors.As(err, &ack) {
		return ack.StatusCode >= http.StatusInternalServerError
	}
	if se := (*entsoe.StatusError)(nil); errors.As(err, &se) {
		return se.StatusCode >= http.StatusInternalServerError
	}

	return !errors.Is(err, entsoe.ErrNoData) && !errors.Is(err, entsoe.ErrInvalidDocument)
}
