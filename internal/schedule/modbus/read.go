package modbus

import (
	"context"
	"fmt"
	"time"

	"github.com/elojah/modbus"
	"github.com/rs/zerolog/log"

	"github.com/elojah/scheduler/internal/schedule"
)

// ReadParams are Read's, from a Schedule's Options.Params: what to read, from which device.
type ReadParams struct {
	// Address is the device's host and port, such as "plc:502".
	Address string `json:"address"`
	// Unit is the device's Modbus unit, 1 for most behind no gateway.
	Unit uint8 `json:"unit"`
	// Table is the table to read from, the holding registers by default.
	Table Table `json:"table"`
	// Start is the address of the first register or bit to read, from 0, as on the wire.
	Start uint16 `json:"start"`
	// Quantity is how many registers or bits to read, 1 by default.
	Quantity uint16 `json:"quantity"`
}

// Read is a schedule.Operation: it reads the registers or bits s's Params name, and logs them, or returns a
// schedule.ParamsError for Params that do not decode, unknown fields included.
func Read(ctx context.Context, s schedule.Schedule, at time.Time) error {
	p := ReadParams{Table: Table(modbus.HoldingRegisters), Quantity: 1}
	if err := schedule.DecodeParams(s.Options.Params, &p); err != nil {
		return err
	}
	values, err := ReadValues(ctx, p)
	if err != nil {
		return err
	}
	log.Info().
		Stringer("id", s.ID).
		Time("at", at).
		Str("address", p.Address).
		Stringer("table", p.Table).
		Uint16("start", p.Start).
		Uints16("values", values).
		Msg("read")

	return nil
}

// ReadValues reads p's registers, or its bits, as 0 or 1, from the device at p.Address. The device's exceptions come
// back as a *modbus.ExceptionError, and a request it cannot take, such as a quantity of 0, as a *modbus.RequestError.
func ReadValues(ctx context.Context, p ReadParams) ([]uint16, error) {
	client := modbus.NewClient(modbus.NewTCPTransport(p.Address))
	defer func() { _ = client.Close() }()

	table := modbus.Table(p.Table)
	if table == modbus.Coils || table == modbus.DiscreteInputs {
		bits, err := client.ReadBits(ctx, p.Unit, table, p.Start, p.Quantity)
		if err != nil {
			return nil, fmt.Errorf("read %s of %s: %w", table, p.Address, err)
		}
		values := make([]uint16, len(bits))
		for i, bit := range bits {
			if bit {
				values[i] = 1
			}
		}

		return values, nil
	}
	values, err := client.ReadRegisters(ctx, p.Unit, table, p.Start, p.Quantity)
	if err != nil {
		return nil, fmt.Errorf("read %s of %s: %w", table, p.Address, err)
	}

	return values, nil
}
