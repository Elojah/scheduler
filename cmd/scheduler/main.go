// Command scheduler scrapes France's day-ahead prices, load forecast, and wind and solar forecasts from ENTSO-E, keeps
// them in a SQLite database, and serves a dashboard of them until SIGINT or SIGTERM. Its config is its environment:
//
//	ENTSOE_TOKEN  ENTSO-E's security token, required
//	RULE          when to scrape, an RRULE in Europe/Paris: FREQ=MINUTELY;INTERVAL=30
//	ADDRESS       what to listen on: localhost:8080
//	DATABASE      the database's file, created if need be: scheduler.db
//	STATIC        the built client's directory: cmd/client/dist
package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata" // Europe/Paris in a scratch image

	"github.com/elojah/scraper/entsoe"
)

// closeTO is how long the requests and fetches under way get once signalled.
const closeTO = 5 * time.Second

var errNoToken = errors.New("ENTSOE_TOKEN is not set")

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx)
	stop()
	if err != nil {
		slog.Error("scheduler stopped", "err", err)
		os.Exit(1)
	}
}

// run scrapes and serves until ctx is done.
func run(ctx context.Context) error {
	token := os.Getenv("ENTSOE_TOKEN")
	if token == "" {
		return errNoToken
	}
	paris, err := time.LoadLocation("Europe/Paris")
	if err != nil {
		return err
	}

	st, err := open(ctx, cmp.Or(os.Getenv("DATABASE"), "scheduler.db"))
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer func() { _ = st.Close() }()

	l, err := new(net.ListenConfig).Listen(ctx, "tcp", cmp.Or(os.Getenv("ADDRESS"), "localhost:8080"))
	if err != nil {
		return err
	}
	static := os.DirFS(cmp.Or(os.Getenv("STATIC"), "cmd/client/dist"))
	srv := &http.Server{Handler: routes(st, paris, static), ReadHeaderTimeout: closeTO}
	defer func() { _ = srv.Close() }()

	s, err := scrape(ctx, st, sources(entsoe.New(token)), cmp.Or(os.Getenv("RULE"), "FREQ=MINUTELY;INTERVAL=30"), paris)
	if err != nil {
		return err
	}
	failed := make(chan error, 1)
	go func() { failed <- srv.Serve(l) }()
	slog.Info("scheduler up", "address", l.Addr().String()) //nolint:gosec // slog quotes it

	select {
	case err = <-failed:
	case <-ctx.Done():
	}

	// The database closes last, once nothing uses it.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeTO)
	defer cancel()

	return errors.Join(err, srv.Shutdown(ctx), s.stop(ctx))
}
