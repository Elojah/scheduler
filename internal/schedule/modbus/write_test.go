package modbus_test

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/elojah/modbus"

	"github.com/elojah/scheduler/internal/schedule"
	schedulemodbus "github.com/elojah/scheduler/internal/schedule/modbus"
)

// TestWriteValues: registers and coils are written, one or several, and read back so.
func TestWriteValues(t *testing.T) {
	t.Parallel()

	address := serve(t)
	for _, c := range []struct {
		table    string
		start    uint16
		values   []uint16
		quantity uint16
		multiple bool
	}{
		{"holding", 0, []uint16{7}, 1, false},
		{"holding", 3, []uint16{9}, 1, true},
		{"holding", 1, []uint16{1, 2}, 2, false},
		{"coils", 0, []uint16{1}, 1, false},
		{"coils", 1, []uint16{1}, 1, true},
		{"coils", 5, []uint16{1, 0, 1}, 3, false},
	} {
		p := schedulemodbus.WriteParams{
			Address:  address,
			Unit:     1,
			Table:    table(t, c.table),
			Start:    c.start,
			Values:   c.values,
			Multiple: c.multiple,
		}
		if err := schedulemodbus.WriteValues(t.Context(), p); err != nil {
			t.Errorf("%s %d %v: %v", c.table, c.start, c.values, err)

			continue
		}
		read, err := schedulemodbus.ReadValues(t.Context(), schedulemodbus.ReadParams{
			Address:  address,
			Unit:     1,
			Table:    p.Table,
			Start:    c.start,
			Quantity: c.quantity,
		})
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(read, c.values) {
			t.Errorf("%s %d: read %v, want %v", c.table, c.start, read, c.values)
		}
	}
}

// TestWriteValues_ReadOnly: the input registers and discrete inputs cannot be written, and no request is sent.
func TestWriteValues_ReadOnly(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"input", "discrete"} {
		p := schedulemodbus.WriteParams{Address: "127.0.0.1:0", Table: table(t, name), Values: []uint16{1}}
		var readOnly schedulemodbus.ReadOnlyTableError
		if err := schedulemodbus.WriteValues(t.Context(), p); !errors.As(err, &readOnly) {
			t.Errorf("%s: err = %v, want a ReadOnlyTableError", name, err)
		}
	}
}

// TestWriteValues_Coil: a coil neither 0 nor 1 is a CoilValueError, and no request is sent.
func TestWriteValues_Coil(t *testing.T) {
	t.Parallel()

	p := schedulemodbus.WriteParams{Address: "127.0.0.1:0", Table: table(t, "coils"), Values: []uint16{1, 2}}
	var invalid schedulemodbus.CoilValueError
	if err := schedulemodbus.WriteValues(t.Context(), p); !errors.As(err, &invalid) || invalid.Value != 2 {
		t.Errorf("err = %v, want a CoilValueError of 2", err)
	}
}

// TestWriteValues_Exception: an address past the device's table is its exception.
func TestWriteValues_Exception(t *testing.T) {
	t.Parallel()

	p := schedulemodbus.WriteParams{Address: serve(t), Unit: 1, Table: table(t, "holding"), Start: 100, Values: []uint16{1}}
	if err := schedulemodbus.WriteValues(t.Context(), p); !errors.Is(err, modbus.ErrIllegalDataAddress) {
		t.Errorf("err = %v, want one matching ErrIllegalDataAddress", err)
	}
}

// TestWrite: the operation writes its schedule's params, to the holding registers by default.
func TestWrite(t *testing.T) {
	t.Parallel()

	address := serve(t)
	params := json.RawMessage(`{"address": "` + address + `", "unit": 1, "start": 3, "values": [42]}`)
	s := schedule.Schedule{Operation: "modbus_write", Options: schedule.Options{Params: params}}
	if err := schedulemodbus.Write(t.Context(), s, time.Now()); err != nil {
		t.Fatal(err)
	}
	read, err := schedulemodbus.ReadValues(t.Context(), schedulemodbus.ReadParams{
		Address:  address,
		Unit:     1,
		Table:    table(t, "holding"),
		Start:    3,
		Quantity: 1,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(read, []uint16{42}) {
		t.Errorf("read %v, want [42]", read)
	}
}

// TestWrite_Params: params that do not decode, an unknown table or field, a value out of range or none, are a
// ParamsError, before any request.
func TestWrite_Params(t *testing.T) {
	t.Parallel()

	for _, params := range []string{``, `{"table": "registers"}`, `{"value": 1}`, `{"values": [65536]}`} {
		s := schedule.Schedule{Operation: "modbus_write", Options: schedule.Options{Params: json.RawMessage(params)}}
		var invalid schedule.ParamsError
		if err := schedulemodbus.Write(t.Context(), s, time.Now()); !errors.As(err, &invalid) {
			t.Errorf("params %q: err = %v, want a ParamsError", params, err)
		}
	}
}
