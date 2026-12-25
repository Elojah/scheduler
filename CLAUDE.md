# CLAUDE.md

`github.com/elojah/scheduler`, a dashboard of what `../scraper` reads: scraped on a rule, kept in SQLite, shown a day at
a time. Go 1.26.1. Keep it minimal: one binary, one page, config from the environment. Behaviour is in godoc and the
README, plans in TODO.md. An older scheduler of device operations over MQTT is in git history.

## Layout

- `cmd/scheduler/`: the binary, `package main`. `main.go` (config, start, stop), `scrape.go` (`sources`, the alarm and
  the multicast group, `retryable`), `store.go` and `schema.sql` (SQLite), `api.go` (`GET /api/day`, the static page).
- `cmd/client/`: the page. Vue 3, Vite, TypeScript, PrimeVue 4, Tailwind 4, and chart.js through PrimeVue's `Chart`.
  `App.vue` is everything but `components/SeriesChart.vue`. `format.ts` holds dates and times, in Europe/Paris.
- `Dockerfile`, `docker-compose.yml`: one service, its token from `.env`.

## Commands

```sh
make check    # golangci-lint + tests (-race -shuffle=on -cpu 1,4)
make client   # cmd/client/dist: npm ci, vue-tsc, vite build
make run      # localhost:8080, with .env's token
cd cmd/client && npm run dev                  # hot reload on :5173, /api proxied to :8080
cd cmd/client && npx prettier --check src/    # CI checks it
```

Lint (`.golangci.yml`, alarm's) is `default: all` minus a disable list, tests included. Mind `nlreturn`, `err113`,
`paralleltest`, `godot` and `funcorder`.

## Conventions

- Comments are short: invariants, non-obvious whys, the public contract.
- Logs go through `log/slog`.
- Versions held back: `primevue` 4 and `@primeuix/themes` 2, their next majors wanting a license key; `typescript` 6, as
  vue-tsc needs its JS API; `modernc.org/libc` at the version `modernc.org/sqlite`'s go.mod requires;
  `github.com/elojah/multicast` at a pseudo-version until its next tag.

## Invariants

- The token is only in the environment and `.env`, ignored by git and Docker. scraper's errors, stored and shown, never
  hold it.
- Each source is a subscriber: its goroutine fetches and retries alone. `Publish` never blocks: a buffer of 1 keeps the
  first time due while a source retries, and the others are dropped.
- `store.save` is one transaction: it replaces what the new series' span overlaps, and clears the source's error.
  A failure changes only the error.
- `scraping.stop` cancels the fetches, which report nothing then, and waits for them before the database closes.
- The database holds one connection. Times are Unix seconds. A day is Europe/Paris's: never add 24 h to one.
- Chart colours are checked for colour blindness, in this order and on each theme. Load is apart from wind and solar:
  never two y-axes.

## Tests

- `scrape_test.go` runs in `synctest` bubbles, with fake sources, on a real SQLite in `t.TempDir()`, closed before the
  bubble ends.
- The client has no tests: CI runs prettier, `vue-tsc` and `vite build`.
