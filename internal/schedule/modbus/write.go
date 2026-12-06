package modbus

import (
	"context"
	"fmt"
	"time"

	"github.com/elojah/modbus"
	"github.com/rs/zerolog/log"

	"github.com/elojah/scheduler/internal/schedule"
)

// WriteParams are Write's, from a Schedule's Options.Params: what to write, to which device.
type WriteParams struct {
	// Address is the device's host and port, such as "plc:502".
	Address string `json:"address"`
	// Unit is the device's Modbus unit, 1 for most behind no gateway.
	Unit uint8 `json:"unit"`
	// Table is the table to write to, the holding registers by default, or the coils.
	Table Table `json:"table"`
	// Start is the address of the first register or coil to write, from 0, as on the wire.
	Start uint16 `json:"start"`
	// Values are written from Start on: registers from 0 to 65535, coils 0 or 1.
	Values []uint16 `json:"values"`
	// Multiple writes a single value with Write Multiple Registers (0x10), or Coils (0x0F), rather than Write Single
	// Register (0x06), or Coil (0x05): devices disagree on which one value needs.
	Multiple bool `json:"multiple,omitempty"`
}

// Write is a schedule.Operation: it writes the values s's Params hold, and logs them, or returns a
// schedule.ParamsError for Params that do not decode, unknown fields included.
func Write(ctx context.Context, s schedule.Schedule, at time.Time) error {
	p := WriteParams{Table: Table(modbus.HoldingRegisters)}
	if err := schedule.DecodeParams(s.Options.Params, &p); err != nil {
		return err
	}
	if err := WriteValues(ctx, p); err != nil {
		return err
	}
	log.Info().
		Stringer("id", s.ID).
		Time("at", at).
		Str("address", p.Address).
		Stringer("table", p.Table).
		Uint16("start", p.Start).
		Uints16("values", p.Values).
		Msg("write")

	return nil
}

// WriteValues writes p's values to the device at p.Address. It returns a ReadOnlyTableError for a table other than the
// holding registers and the coils, and a CoilValueError for a coil neither 0 nor 1, before any request. The device's
// exceptions come back as a *modbus.ExceptionError, and a request it cannot take, such as one without values, as a
// *modbus.RequestError.
func WriteValues(ctx context.Context, p WriteParams) error {
	table := modbus.Table(p.Table)
	if table != modbus.HoldingRegisters && table != modbus.Coils {
		return ReadOnlyTableError{Table: p.Table}
	}
	var coils []bool
	if table == modbus.Coils {
		coils = make([]bool, len(p.Values))
		for i, v := range p.Values {
			if v > 1 {
				return CoilValueError{Value: v}
			}
			coils[i] = v == 1
		}
	}

	client := modbus.NewClient(modbus.NewTCPTransport(p.Address))
	defer func() { _ = client.Close() }()

	single := len(p.Values) == 1 && !p.Multiple
	var err error
	switch {
	case table == modbus.Coils && single:
		err = client.WriteCoil(ctx, p.Unit, p.Start, coils[0])
	case table == modbus.Coils:
		err = client.WriteCoils(ctx, p.Unit, p.Start, coils)
	case single:
		err = client.WriteRegister(ctx, p.Unit, p.Start, p.Values[0])
	default:
		err = client.WriteRegisters(ctx, p.Unit, p.Start, p.Values)
	}
	if err != nil {
		return fmt.Errorf("write %s of %s: %w", table, p.Address, err)
	}

	return nil
}
