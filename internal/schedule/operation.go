package schedule

import (
	"bytes"
	"context"
	"encoding/json"
	"time"
)

// Operation is run at each time of an enabled Schedule's rule, with the Schedule as of its last change of Operation or
// Params, in its alarm's goroutine: an Operation slower than the gap between times makes the next ones late, which
// Options.MaxDelay and Options.Coalesce drop. ctx is cancelled once the Service's Close ctx is done.
type Operation func(ctx context.Context, s Schedule, at time.Time) error

// Operations maps the keys that Schedule.Operation names to what they run.
type Operations map[string]Operation

// Blank returns placeholder operations, which do nothing: "noop".
func Blank() Operations {
	return Operations{
		"noop": func(context.Context, Schedule, time.Time) error { return nil },
	}
}

// DecodeParams decodes params into v as the API decodes a request: strictly, an unknown field refused. A field params
// lacks keeps what v held, its default. It returns a ParamsError for params that do not decode, none included.
func DecodeParams(params json.RawMessage, v any) error {
	d := json.NewDecoder(bytes.NewReader(params))
	d.DisallowUnknownFields()
	if err := d.Decode(v); err != nil {
		return ParamsError{Err: err}
	}

	return nil
}
