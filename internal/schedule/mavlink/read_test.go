package mavlink_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/elojah/mavlink/dialect/common"
	"github.com/elojah/mavlink/param"
	"github.com/elojah/mavlink/vehicle"
	"github.com/rs/zerolog"

	"github.com/elojah/scheduler/internal/schedule"
	schedulemavlink "github.com/elojah/scheduler/internal/schedule/mavlink"
)

func TestMain(m *testing.M) {
	zerolog.SetGlobalLevel(zerolog.Disabled)
	os.Exit(m.Run())
}

// TestReadParameters: the parameters named are read, in order.
func TestReadParameters(t *testing.T) {
	t.Parallel()

	_, address := serve(t)
	params, err := schedulemavlink.ReadParameters(t.Context(), schedulemavlink.ReadParams{
		Link:   link(address),
		Params: []string{"SYSID_THISMAV", "BATT_CAPACITY"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 {
		t.Fatalf("%d params, want 2", len(params))
	}
	if p := params[0]; p.Name != "SYSID_THISMAV" || p.Value != 1 || p.Type != common.MavParamTypeUint8 {
		t.Errorf("params[0] = %+v, want SYSID_THISMAV 1 UINT8", p)
	}
	if p := params[1]; p.Name != "BATT_CAPACITY" || p.Value != 5200 || p.Type != common.MavParamTypeReal32 {
		t.Errorf("params[1] = %+v, want BATT_CAPACITY 5200 REAL32", p)
	}
}

// TestReadParameters_All: no parameter named lists them all.
func TestReadParameters_All(t *testing.T) {
	t.Parallel()

	_, address := serve(t)
	params, err := schedulemavlink.ReadParameters(t.Context(), schedulemavlink.ReadParams{Link: link(address)})
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, len(params))
	for i, p := range params {
		names[i] = p.Name
	}
	if want := []string{"BATT_CAPACITY", "SYSID_THISMAV"}; !slices.Equal(names, want) {
		t.Errorf("params %v, want %v", names, want)
	}
}

// TestReadParameters_Unknown: a parameter the component lacks is its PARAM_ERROR.
func TestReadParameters_Unknown(t *testing.T) {
	t.Parallel()

	_, address := serve(t)
	_, err := schedulemavlink.ReadParameters(t.Context(), schedulemavlink.ReadParams{
		Link:   link(address),
		Params: []string{"BATT_CAPACITY", "NOPE"},
	})
	if !errors.Is(err, param.ErrDoesNotExist) {
		t.Errorf("err = %v, want one matching param.ErrDoesNotExist", err)
	}
}

// TestReadParameters_Unreachable: a component that is not listening fails the read.
func TestReadParameters_Unreachable(t *testing.T) {
	t.Parallel()

	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	address := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := schedulemavlink.ReadParameters(t.Context(), schedulemavlink.ReadParams{Link: link(address)}); err == nil {
		t.Error("err = nil, want one")
	}
}

// TestRead: the operation reads its schedule's params, on TCP, of component 1 of system 1 by default, which system 2
// is not.
func TestRead(t *testing.T) {
	t.Parallel()

	_, address := serve(t)
	for params, ok := range map[string]bool{
		`{"address": "` + address + `", "params": ["BATT_CAPACITY"]}`:                   true,
		`{"address": "` + address + `", "network": "tcp", "system": 1, "component": 1}`: true,
		`{"address": "` + address + `", "system": 2, "params": ["BATT_CAPACITY"]}`:      false,
	} {
		ctx, cancel := context.WithTimeout(t.Context(), time.Second)
		s := schedule.Schedule{Operation: "mavlink_read", Options: schedule.Options{Params: json.RawMessage(params)}}
		if err := schedulemavlink.Read(ctx, s, time.Now()); (err == nil) != ok {
			t.Errorf("params %s: err = %v, want ok %v", params, err, ok)
		}
		cancel()
	}
}

// TestRead_Params: params that do not decode, an unknown field or none, are a ParamsError, before any request.
func TestRead_Params(t *testing.T) {
	t.Parallel()

	for _, params := range []string{``, `{"params": "BATT_CAPACITY"}`, `{"param": ["BATT_CAPACITY"]}`, `{"system": 256}`} {
		s := schedule.Schedule{Operation: "mavlink_read", Options: schedule.Options{Params: json.RawMessage(params)}}
		var invalid schedule.ParamsError
		if err := schedulemavlink.Read(t.Context(), s, time.Now()); !errors.As(err, &invalid) {
			t.Errorf("params %q: err = %v, want a ParamsError", params, err)
		}
	}
}

// serve serves a vehicle in memory over TCP until the test ends, a connection at a time, and returns it and its
// address. Its autopilot, component 1 of system 1, has BATT_CAPACITY, a REAL32 at 5200, and SYSID_THISMAV, a UINT8 at
// 1.
func serve(t *testing.T) (*vehicle.Vehicle, string) {
	t.Helper()

	v := vehicle.New(
		vehicle.WithParam("BATT_CAPACITY", 5200, common.MavParamTypeReal32),
		vehicle.WithParam("SYSID_THISMAV", 1, common.MavParamTypeUint8),
	)
	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_ = v.Serve(ctx, c) // until the client closes, or the test ends
		}
	}()
	t.Cleanup(func() {
		cancel()
		_ = l.Close()
		<-done
	})

	return v, l.Addr().String()
}

// link returns the Link to the vehicle at address, as Params default it.
func link(address string) schedulemavlink.Link {
	return schedulemavlink.Link{Address: address, Network: "tcp", System: 1, Component: 1}
}
