package modbus_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/elojah/modbus"
	"github.com/rs/zerolog"

	"github.com/elojah/scheduler/internal/schedule"
	schedulemodbus "github.com/elojah/scheduler/internal/schedule/modbus"
)

func TestMain(m *testing.M) {
	zerolog.SetGlobalLevel(zerolog.Disabled)
	os.Exit(m.Run())
}

// TestReadValues: each table reads, bits as 0 or 1.
func TestReadValues(t *testing.T) {
	t.Parallel()

	address := serve(t)
	for _, c := range []struct {
		table string
		start uint16
		want  []uint16
	}{
		{"holding", 1, []uint16{21365, 28243}},
		{"input", 0, []uint16{215, 232}},
		{"coils", 2, []uint16{1, 0}},
		{"discrete", 0, []uint16{0, 1}},
	} {
		values, err := schedulemodbus.ReadValues(t.Context(), schedulemodbus.ReadParams{
			Address:  address,
			Unit:     1,
			Table:    table(t, c.table),
			Start:    c.start,
			Quantity: 2,
		})
		if err != nil {
			t.Errorf("%s: %v", c.table, err)

			continue
		}
		if !slices.Equal(values, c.want) {
			t.Errorf("%s: values = %v, want %v", c.table, values, c.want)
		}
	}
}

// TestReadValues_Exception: an address past the device's table is its exception.
func TestReadValues_Exception(t *testing.T) {
	t.Parallel()

	_, err := schedulemodbus.ReadValues(t.Context(), schedulemodbus.ReadParams{
		Address:  serve(t),
		Unit:     1,
		Table:    table(t, "holding"),
		Start:    100,
		Quantity: 1,
	})
	if !errors.Is(err, modbus.ErrIllegalDataAddress) {
		t.Errorf("err = %v, want one matching ErrIllegalDataAddress", err)
	}
}

// TestReadValues_Unreachable: a device that is not listening fails the read.
func TestReadValues_Unreachable(t *testing.T) {
	t.Parallel()

	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	p := schedulemodbus.ReadParams{Address: address, Unit: 1, Table: table(t, "holding"), Quantity: 1}
	if _, err := schedulemodbus.ReadValues(t.Context(), p); err == nil {
		t.Error("err = nil, want one")
	}
}

// TestRead: the operation reads its schedule's params, a holding register by default, which a quantity of 0 is not.
func TestRead(t *testing.T) {
	t.Parallel()

	address := serve(t)
	for params, ok := range map[string]bool{
		`{"address": "` + address + `"}`:                                              true,
		`{"address": "` + address + `", "table": "coils", "start": 3, "quantity": 5}`: true,
		`{"address": "` + address + `", "quantity": 0}`:                               false,
	} {
		s := schedule.Schedule{Operation: "modbus_read", Options: schedule.Options{Params: json.RawMessage(params)}}
		if err := schedulemodbus.Read(t.Context(), s, time.Now()); (err == nil) != ok {
			t.Errorf("params %s: err = %v, want ok %v", params, err, ok)
		}
	}
}

// TestRead_Params: params that do not decode, an unknown table or field or none, are a ParamsError, before any
// request.
func TestRead_Params(t *testing.T) {
	t.Parallel()

	for _, params := range []string{``, `{"table": "registers"}`, `{"register": 0}`, `{"quantity": -1}`} {
		s := schedule.Schedule{Operation: "modbus_read", Options: schedule.Options{Params: json.RawMessage(params)}}
		var invalid schedule.ParamsError
		if err := schedulemodbus.Read(t.Context(), s, time.Now()); !errors.As(err, &invalid) {
			t.Errorf("params %q: err = %v, want a ParamsError", params, err)
		}
	}
}

// TestTable_UnmarshalText: a table is read by its name, and an unknown one is an UnknownTableError.
func TestTable_UnmarshalText(t *testing.T) {
	t.Parallel()

	if got := table(t, "input"); got != schedulemodbus.Table(modbus.InputRegisters) || got.String() != "input" {
		t.Errorf("input = %v", got)
	}
	var tb schedulemodbus.Table
	var unknown schedulemodbus.UnknownTableError
	if err := tb.UnmarshalText([]byte("Holding")); !errors.As(err, &unknown) {
		t.Errorf("err = %v, want an UnknownTableError", err)
	}
}

// serve serves a device in memory over Modbus TCP until the test ends, and returns its address: holding registers 0,
// then "SunS", input registers 215 and 232, coils 0 0 1 0 1 0 0 0, discrete inputs 0 1.
func serve(t *testing.T) string {
	t.Helper()

	device := modbus.NewMemory(modbus.Tables{
		HoldingRegisters: []uint16{0, 21365, 28243, 0},
		InputRegisters:   []uint16{215, 232},
		Coils:            []bool{false, false, true, false, true, false, false, false},
		DiscreteInputs:   []bool{false, true},
	})
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	served := make(chan error, 1)
	go func() { served <- modbus.Serve(ctx, l, device) }()
	t.Cleanup(func() {
		cancel()
		if err := <-served; err != nil {
			t.Error(err)
		}
	})

	return l.Addr().String()
}

// table returns the table named name.
func table(t *testing.T, name string) schedulemodbus.Table {
	t.Helper()

	var tb schedulemodbus.Table
	if err := tb.UnmarshalText([]byte(name)); err != nil {
		t.Fatal(err)
	}

	return tb
}
