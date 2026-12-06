// Package sunspec holds schedule.Operations on SunSpec devices, over Modbus TCP: Read and Write, "sunspec_read" and
// "sunspec_write" in the scheduler. Each dials at each time, and closes the connection once done, so that none is held
// between times: many devices accept only one.
package sunspec

import (
	"context"
	"fmt"
	"time"

	"github.com/elojah/modbus"
	"github.com/elojah/sunspec/v2"
	"github.com/rs/zerolog/log"

	"github.com/elojah/scheduler/internal/schedule"
)

// ReadParams are Read's, from a Schedule's Options.Params: what to read, from which device.
type ReadParams struct {
	// Address is the device's host and port, such as "sunspec:502".
	Address string `json:"address"`
	// Unit is the device's Modbus unit, 1 for most behind no gateway.
	Unit uint8 `json:"unit"`
	// Model is the ID of the model to read, such as 103, a three-phase inverter's.
	Model uint16 `json:"model"`
	// Points are the names of the model's points to read, all of them if none.
	Points []string `json:"points,omitempty"`
}

// Read is a schedule.Operation: it reads the points s's Params name, and logs them, or returns a schedule.ParamsError
// for Params that do not decode, unknown fields included.
func Read(ctx context.Context, s schedule.Schedule, at time.Time) error {
	var p ReadParams
	if err := schedule.DecodeParams(s.Options.Params, &p); err != nil {
		return err
	}
	points, err := ReadPoints(ctx, p)
	if err != nil {
		return err
	}
	log.Info().
		Stringer("id", s.ID).
		Time("at", at).
		Str("address", p.Address).
		Uint16("model", p.Model).
		Strs("points", texts(points)).
		Msg("read")

	return nil
}

// ReadPoints reads p's points from the device at p.Address, or returns a ModelNotFoundError or a PointNotFoundError
// for what the device lacks.
func ReadPoints(ctx context.Context, p ReadParams) ([]*sunspec.Point, error) {
	client := modbus.NewClient(modbus.NewTCPTransport(p.Address))
	defer func() { _ = client.Close() }()

	m, err := readModel(ctx, client, p.Address, p.Unit, p.Model)
	if err != nil {
		return nil, err
	}
	if len(p.Points) == 0 {
		return m.Points(), nil
	}
	points := make([]*sunspec.Point, len(p.Points))
	for i, name := range p.Points {
		if points[i] = m.Point(name); points[i] == nil {
			return nil, PointNotFoundError{Model: p.Model, Point: name}
		}
	}

	return points, nil
}

// readModel discovers the models of the device at address, and reads the one with ID model.
func readModel(ctx context.Context, client *modbus.Client, address string, unit uint8, model uint16) (*sunspec.Model, error) {
	device, err := sunspec.Discover(ctx, client, unit)
	if err != nil {
		return nil, fmt.Errorf("discover %s: %w", address, err)
	}
	m := device.Model(model)
	if m == nil {
		return nil, ModelNotFoundError{Address: address, Model: model}
	}
	if err := m.Read(ctx); err != nil {
		return nil, fmt.Errorf("read model %d of %s: %w", model, address, err)
	}

	return m, nil
}

// texts returns points as their String writes them, such as "W: 2501 W".
func texts(points []*sunspec.Point) []string {
	values := make([]string, len(points))
	for i, point := range points {
		values[i] = point.String()
	}

	return values
}
