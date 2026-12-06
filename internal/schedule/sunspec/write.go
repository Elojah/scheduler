package sunspec

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"time"

	"github.com/elojah/modbus"
	"github.com/elojah/sunspec/v2"
	"github.com/elojah/sunspec/v2/model"
	"github.com/rs/zerolog/log"

	"github.com/elojah/scheduler/internal/schedule"
)

// WriteParams are Write's, from a Schedule's Options.Params: what to write, to which device.
type WriteParams struct {
	// Address is the device's host and port, such as "sunspec:502".
	Address string `json:"address"`
	// Unit is the device's Modbus unit, 1 for most behind no gateway.
	Unit uint8 `json:"unit"`
	// Model is the ID of the model to write, such as 123, an inverter's controls.
	Model uint16 `json:"model"`
	// Points are the values to set, by point name.
	Points map[string]Value `json:"points"`
}

// Value is a point's value: a JSON number, a measurement scaled by its scale factor or an integer, or a string, an
// enum's symbol or text.
type Value struct {
	number json.Number
	text   string
}

// Write is a schedule.Operation: it writes the points s's Params set, and logs them, or returns a schedule.ParamsError
// for Params that do not decode, unknown fields included.
func Write(ctx context.Context, s schedule.Schedule, at time.Time) error {
	var p WriteParams
	if err := schedule.DecodeParams(s.Options.Params, &p); err != nil {
		return err
	}
	points, err := WritePoints(ctx, p)
	if err != nil {
		return err
	}
	log.Info().
		Stringer("id", s.ID).
		Time("at", at).
		Str("address", p.Address).
		Uint16("model", p.Model).
		Strs("points", texts(points)).
		Msg("write")

	return nil
}

// WritePoints reads p's model from the device at p.Address, sets its points, in name order, and writes them in as few
// requests as they allow, and returns them. A point the model lacks is a PointNotFoundError, a value it does not take a
// PointValueError or the setter's *sunspec.PointError, such as one matching sunspec.ErrReadOnly: then nothing is
// written.
func WritePoints(ctx context.Context, p WriteParams) ([]*sunspec.Point, error) {
	client := modbus.NewClient(modbus.NewTCPTransport(p.Address))
	defer func() { _ = client.Close() }()

	m, err := readModel(ctx, client, p.Address, p.Unit, p.Model)
	if err != nil {
		return nil, err
	}
	names := slices.Sorted(maps.Keys(p.Points))
	points := make([]*sunspec.Point, len(names))
	for i, name := range names {
		if points[i] = m.Point(name); points[i] == nil {
			return nil, PointNotFoundError{Model: p.Model, Point: name}
		}
		if err := set(points[i], p.Points[name]); err != nil {
			return nil, err
		}
	}
	if err := m.Write(ctx); err != nil {
		return nil, fmt.Errorf("write model %d of %s: %w", p.Model, p.Address, err)
	}

	return points, nil
}

// UnmarshalJSON takes a JSON number or string, and refuses any other value with an UnsupportedValueError.
func (v *Value) UnmarshalJSON(b []byte) error {
	*v = Value{}
	switch {
	case len(b) > 0 && b[0] == '"':
		return json.Unmarshal(b, &v.text)
	case len(b) > 0 && (b[0] == '-' || '0' <= b[0] && b[0] <= '9'):
		v.number = json.Number(b)

		return nil
	default:
		return UnsupportedValueError{Value: string(b)}
	}
}

// String returns v as JSON writes it.
func (v Value) String() string {
	if v.number != "" {
		return v.number.String()
	}

	return strconv.Quote(v.text)
}

// set sets p to v: a number with SetFloat, scaled, or with SetInt or SetUint for the points SetFloat refuses, enums and
// bitfields, if whole; a string with the value of an enum's symbol so named, else with SetText.
func set(p *sunspec.Point, v Value) error {
	if v.number == "" {
		return setText(p, v)
	}
	f, err := v.number.Float64()
	if err != nil {
		return PointValueError{Point: p.Name(), Value: v.String()}
	}
	if err := p.SetFloat(f); !errors.Is(err, sunspec.ErrType) {
		return err
	}
	if i, err := v.number.Int64(); err == nil {
		return p.SetInt(i)
	}
	if u, err := strconv.ParseUint(v.number.String(), 10, 64); err == nil {
		return p.SetUint(u)
	}

	return PointValueError{Point: p.Name(), Value: v.String()}
}

// setText sets p to the value of its symbol named v, if p is an enum, else to the text v.
func setText(p *sunspec.Point, v Value) error {
	d := p.Definition()
	if d.Type != model.Enum16 && d.Type != model.Enum32 {
		return p.SetText(v.text)
	}
	for _, s := range d.Symbols {
		if s.Name == v.text {
			return p.SetUint(uint64(s.Value))
		}
	}

	return PointValueError{Point: p.Name(), Value: v.String()}
}
