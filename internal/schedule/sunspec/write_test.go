package sunspec_test

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/elojah/sunspec/v2"

	"github.com/elojah/scheduler/internal/schedule"
	schedulesunspec "github.com/elojah/scheduler/internal/schedule/sunspec"
)

// TestWritePoints: a measurement is set scaled, an enum by its symbol or its value, and reads back so.
func TestWritePoints(t *testing.T) {
	t.Parallel()

	address := serve(t)
	written, err := schedulesunspec.WritePoints(t.Context(), schedulesunspec.WriteParams{
		Address: address,
		Unit:    1,
		Model:   123,
		Points:  points(t, `{"WMaxLimPct": 50, "WMaxLim_Ena": "ENABLED", "Conn": 1}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 3 || written[0].Name() != "Conn" {
		t.Fatalf("written %v, want 3 points in name order", written)
	}

	read, err := schedulesunspec.ReadPoints(t.Context(), schedulesunspec.ReadParams{
		Address: address,
		Unit:    1,
		Model:   123,
		Points:  []string{"WMaxLimPct", "WMaxLim_Ena", "Conn"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if pct, ok := read[0].Float(); !ok || pct != 50 {
		t.Errorf("WMaxLimPct = %v, %v, want 50", pct, ok)
	}
	if ena, ok := read[1].Symbol(); !ok || ena.Name != "ENABLED" {
		t.Errorf("WMaxLim_Ena = %v, %v, want ENABLED", ena.Name, ok)
	}
	if conn, ok := read[2].Symbol(); !ok || conn.Name != "CONNECT" {
		t.Errorf("Conn = %v, %v, want CONNECT", conn.Name, ok)
	}
}

// TestWritePoints_ReadOnly: a point that is not writable is refused, and nothing is written.
func TestWritePoints_ReadOnly(t *testing.T) {
	t.Parallel()

	_, err := schedulesunspec.WritePoints(t.Context(), schedulesunspec.WriteParams{
		Address: serve(t),
		Unit:    1,
		Model:   103,
		Points:  points(t, `{"W": 100}`),
	})
	if !errors.Is(err, sunspec.ErrReadOnly) {
		t.Errorf("err = %v, want one matching ErrReadOnly", err)
	}
}

// TestWritePoints_UnknownPoint: a point the model lacks is a PointNotFoundError.
func TestWritePoints_UnknownPoint(t *testing.T) {
	t.Parallel()

	_, err := schedulesunspec.WritePoints(t.Context(), schedulesunspec.WriteParams{
		Address: serve(t),
		Unit:    1,
		Model:   123,
		Points:  points(t, `{"Watts": 100}`),
	})
	var notFound schedulesunspec.PointNotFoundError
	if !errors.As(err, &notFound) || notFound.Point != "Watts" {
		t.Errorf("err = %v, want a PointNotFoundError of Watts", err)
	}
}

// TestWritePoints_Value: a symbol an enum lacks, or a fraction for it, is a PointValueError.
func TestWritePoints_Value(t *testing.T) {
	t.Parallel()

	address := serve(t)
	for _, values := range []string{`{"WMaxLim_Ena": "ON"}`, `{"Conn": 1.5}`} {
		_, err := schedulesunspec.WritePoints(t.Context(), schedulesunspec.WriteParams{
			Address: address,
			Unit:    1,
			Model:   123,
			Points:  points(t, values),
		})
		var invalid schedulesunspec.PointValueError
		if !errors.As(err, &invalid) {
			t.Errorf("points %s: err = %v, want a PointValueError", values, err)
		}
	}
}

// TestWrite: the operation writes its schedule's params.
func TestWrite(t *testing.T) {
	t.Parallel()

	params, err := json.Marshal(map[string]any{
		"address": serve(t),
		"unit":    1,
		"model":   123,
		"points":  map[string]any{"WMaxLimPct": 80},
	})
	if err != nil {
		t.Fatal(err)
	}
	s := schedule.Schedule{Operation: "sunspec_write", Options: schedule.Options{Params: params}}
	if err := schedulesunspec.Write(t.Context(), s, time.Now()); err != nil {
		t.Error(err)
	}
}

// TestWrite_Params: params that do not decode, a value neither a number nor a string included, are a ParamsError,
// before any request.
func TestWrite_Params(t *testing.T) {
	t.Parallel()

	for _, params := range []string{
		``,
		`{"address": "localhost:502", "points": {"W": true}}`,
		`{"address": "localhost:502", "points": {"W": null}}`,
		`{"address": "localhost:502", "values": {"W": 1}}`,
	} {
		s := schedule.Schedule{Operation: "sunspec_write", Options: schedule.Options{Params: json.RawMessage(params)}}
		var invalid schedule.ParamsError
		if err := schedulesunspec.Write(t.Context(), s, time.Now()); !errors.As(err, &invalid) {
			t.Errorf("params %q: err = %v, want a ParamsError", params, err)
		}
	}
}

// points decodes values as WriteParams.Points.
func points(t *testing.T, values string) map[string]schedulesunspec.Value {
	t.Helper()

	var p map[string]schedulesunspec.Value
	if err := json.Unmarshal([]byte(values), &p); err != nil {
		t.Fatal(err)
	}

	return p
}
