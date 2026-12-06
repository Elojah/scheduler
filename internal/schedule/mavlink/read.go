package mavlink

import (
	"context"
	"fmt"
	"time"

	"github.com/elojah/mavlink/param"
	"github.com/rs/zerolog/log"

	"github.com/elojah/scheduler/internal/schedule"
)

// ReadParams are Read's, from a Schedule's Options.Params: which parameters to read, of which component.
type ReadParams struct {
	Link

	// Params are the names of the parameters to read, such as "BATT_CAPACITY", all of them if none.
	Params []string `json:"params,omitempty"`
}

// Read is a schedule.Operation: it reads the parameters s's Params name, and logs them, or returns a
// schedule.ParamsError for Params that do not decode, unknown fields included.
func Read(ctx context.Context, s schedule.Schedule, at time.Time) error {
	p := ReadParams{Link: defaultLink()}
	if err := schedule.DecodeParams(s.Options.Params, &p); err != nil {
		return err
	}
	params, err := ReadParameters(ctx, p)
	if err != nil {
		return err
	}
	log.Info().
		Stringer("id", s.ID).
		Time("at", at).
		Str("address", p.Address).
		Uint8("system", p.System).
		Uint8("component", p.Component).
		Strs("params", texts(params)).
		Msg("read")

	return nil
}

// ReadParameters reads p's parameters, in order, or all of them, by index. The component's refusal comes back as a
// *param.Error, such as one matching param.ErrDoesNotExist, and a list that missed some as a *param.ListError.
func ReadParameters(ctx context.Context, p ReadParams) ([]param.Param, error) {
	conn, err := p.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	if len(p.Params) == 0 {
		params, err := param.List(ctx, conn, p.System, p.Component)
		if err != nil {
			return nil, fmt.Errorf("list parameters of %s: %w", p.Address, err)
		}

		return params, nil
	}
	params := make([]param.Param, len(p.Params))
	for i, name := range p.Params {
		if params[i], err = param.Read(ctx, conn, p.System, p.Component, name); err != nil {
			return nil, fmt.Errorf("read parameter %s of %s: %w", name, p.Address, err)
		}
	}

	return params, nil
}
