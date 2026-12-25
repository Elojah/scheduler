<p align="center">
  <img src="assets/logo.svg" alt="scheduler" width="180">
</p>

# scheduler

[![CI](https://github.com/Elojah/scheduler/actions/workflows/ci.yml/badge.svg)](https://github.com/Elojah/scheduler/actions/workflows/ci.yml)

A dashboard of France's electricity, a day at a time: day-ahead prices, load forecast, and wind and solar forecasts,
scraped from ENTSO-E by [scraper](https://github.com/elojah/scraper) and kept in SQLite. One binary, one page.

## Run

It needs an ENTSO-E token: scraper's README says how to get one.

```sh
echo "ENTSOE_TOKEN=…" > .env && chmod 600 .env   # not in git, nor in the image
docker compose up --build                        # http://localhost:8080
```

Or without Docker, with Go 1.26 and Node 24: `make client run`.

| Variable | Default | |
| --- | --- | --- |
| `ENTSOE_TOKEN` | | Required. |
| `RULE` | `FREQ=MINUTELY;INTERVAL=30` | When to scrape, an [RRULE](https://github.com/elojah/rrule) in Europe/Paris. |
| `ADDRESS` | `localhost:8080` | What to listen on. There is no login. |
| `DATABASE` | `scheduler.db` | SQLite's file, created if need be. |
| `STATIC` | `cmd/client/dist` | The built page. |

## How it scrapes

- An [alarm](https://github.com/elojah/alarm) rings at the start, then at each time of `RULE`.
- It publishes the time to a [multicast](https://github.com/elojah/multicast) group of three subscribers, prices, load,
  and wind and solar, which fetch side by side: one failing holds up no other.
- Each asks from 7 days ago to the end of tomorrow, as ENTSO-E revises its forecasts, and replaces what it had.
- A network error, a rate limit or a 5xx is tried 5 times, from 10 s apart, twice as long each time. Anything else waits
  for the next time.
- A source that failed keeps its last values, and the page says why until it passes.

Prices for tomorrow come out at about 12:45 CET, wind and solar later in the afternoon.

## API

`GET /api/day?date=2026-12-25`, today by default, returns the day in France, 23 or 25 hours when clocks change:

```json
{
  "date": "2026-12-25", "from": "2026-12-25T00:00:00+01:00", "to": "2026-12-26T00:00:00+01:00",
  "series": {"price": {"unit": "EUR/MWh", "points": [{"start": "…", "end": "…", "value": 26.58}]}},
  "sources": [{"name": "prices", "fetched_at": "2026-12-25T15:30:14Z", "error": ""}]
}
```

The series are `price`, `load`, `solar`, `wind_onshore` and `wind_offshore`, those the day has.

## Development

```sh
make check                    # lint, and tests with -race
make client                   # the page, into cmd/client/dist
cd cmd/client && npm run dev  # the page reloading as it changes, on make run's API
```

## License

MIT.
