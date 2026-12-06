package mavlink

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/elojah/mavlink/dialect/common"
	"github.com/elojah/mavlink/param"
	"github.com/rs/zerolog/log"

	"github.com/elojah/scheduler/internal/schedule"
)

// WriteParams are Write's, from a Schedule's Options.Params: which parameters to set, of which component.
type WriteParams struct {
	Link

	// Params are the values to set, by parameter name, such as {"BATT_CAPACITY": 5200}. A value is sent as a float32,
	// an integer cast to it, as ArduPilot reads it.
	Params map[string]float32 `json:"params"`
	// Types are the types of Params, by name, such as {"BATT_CAPACITY": "MAV_PARAM_TYPE_REAL32"}. A parameter without
	// one is read first, for the type the component gives it.
	Types map[string]ParamType `json:"types,omitempty"`
}

// ParamType is a parameter's type, in Params by its MAVLink name, such as "MAV_PARAM_TYPE_REAL32".
type ParamType common.MavParamType

// Write is a schedule.Operation: it sets the parameters s's Params hold, and logs them as the component echoed them,
// or returns a schedule.ParamsError for Params that do not decode, unknown fields included.
func Write(ctx context.Context, s schedule.Schedule, at time.Time) error {
	p := WriteParams{Link: defaultLink()}
	if err := schedule.DecodeParams(s.Options.Params, &p); err != nil {
		return err
	}
	params, err := WriteParameters(ctx, p)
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
		Msg("write")

	return nil
}

// WriteParameters sets p's parameters, in name order, and returns them as the component echoed them. A type for no
// parameter of p is a TypeWithoutValueError, before any request. The component's refusal comes back as a *param.Error,
// and a value it echoes other than the one sent, as a component does for one out of range, as a NotTakenError: the
// parameters after it are not set.
func WriteParameters(ctx context.Context, p WriteParams) ([]param.Param, error) {
	for name := range p.Types {
		if _, ok := p.Params[name]; !ok {
			return nil, TypeWithoutValueError{Name: name}
		}
	}
	conn, err := p.dial(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = conn.Close() }()

	names := slices.Sorted(maps.Keys(p.Params))
	params := make([]param.Param, len(names))
	for i, name := range names {
		typ, ok := p.Types[name]
		if !ok {
			current, err := param.Read(ctx, conn, p.System, p.Component, name)
			if err != nil {
				return nil, fmt.Errorf("read parameter %s of %s: %w", name, p.Address, err)
			}
			typ = ParamType(current.Type)
		}
		value := p.Params[name]
		if params[i], err = param.Set(ctx, conn, p.System, p.Component, name, value, common.MavParamType(typ)); err != nil {
			return nil, fmt.Errorf("set parameter %s of %s: %w", name, p.Address, err)
		}
		if params[i].Value != value {
			return nil, NotTakenError{Name: name, Value: value, Echoed: params[i].Value}
		}
	}

	return params, nil
}

// String returns t's MAVLink name.
func (t ParamType) String() string {
	return common.MavParamType(t).String()
}

// UnmarshalText sets t to the type text names, such as "MAV_PARAM_TYPE_REAL32", or returns an UnknownParamTypeError.
func (t *ParamType) UnmarshalText(text []byte) error {
	for typ := common.MavParamTypeUint8; typ <= common.MavParamTypeReal64; typ++ {
		if typ.String() == string(text) {
			*t = ParamType(typ)

			return nil
		}
	}

	return UnknownParamTypeError{Type: string(text)}
}
