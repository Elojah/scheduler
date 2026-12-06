package mavlink_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/elojah/mavlink"
	"github.com/elojah/mavlink/dialect/common"
	"github.com/elojah/mavlink/param"

	"github.com/elojah/scheduler/internal/schedule"
	schedulemavlink "github.com/elojah/scheduler/internal/schedule/mavlink"
)

// TestWriteParameters: each parameter is set, of the type read from the component, or of the type given.
func TestWriteParameters(t *testing.T) {
	t.Parallel()

	v, address := serve(t)
	params, err := schedulemavlink.WriteParameters(t.Context(), schedulemavlink.WriteParams{
		Link:   link(address),
		Params: map[string]float32{"SYSID_THISMAV": 2, "BATT_CAPACITY": 6000},
		Types:  types(t, `{"SYSID_THISMAV": "MAV_PARAM_TYPE_UINT8"}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(params) != 2 || params[0].Name != "BATT_CAPACITY" || params[1].Name != "SYSID_THISMAV" {
		t.Fatalf("params %+v, want BATT_CAPACITY then SYSID_THISMAV", params)
	}
	if params[0].Type != common.MavParamTypeReal32 {
		t.Errorf("BATT_CAPACITY's type = %v, want REAL32", params[0].Type)
	}
	for name, want := range map[string]float32{"BATT_CAPACITY": 6000, "SYSID_THISMAV": 2} {
		if got, ok := v.Param(name); !ok || got != want {
			t.Errorf("%s = %v, %v, want %v", name, got, ok, want)
		}
	}
}

// TestWriteParameters_Unknown: a parameter the component lacks is its PARAM_ERROR, read for its type.
func TestWriteParameters_Unknown(t *testing.T) {
	t.Parallel()

	_, address := serve(t)
	_, err := schedulemavlink.WriteParameters(t.Context(), schedulemavlink.WriteParams{
		Link:   link(address),
		Params: map[string]float32{"NOPE": 1},
	})
	if !errors.Is(err, param.ErrDoesNotExist) {
		t.Errorf("err = %v, want one matching param.ErrDoesNotExist", err)
	}
}

// TestWriteParameters_TypeWithoutValue: a type for a parameter not set is a TypeWithoutValueError, before any request.
func TestWriteParameters_TypeWithoutValue(t *testing.T) {
	t.Parallel()

	_, err := schedulemavlink.WriteParameters(t.Context(), schedulemavlink.WriteParams{
		Link:   link("127.0.0.1:0"),
		Params: map[string]float32{"BATT_CAPACITY": 6000},
		Types:  types(t, `{"BATT_CAPCITY": "MAV_PARAM_TYPE_REAL32"}`),
	})
	var stray schedulemavlink.TypeWithoutValueError
	if !errors.As(err, &stray) || stray.Name != "BATT_CAPCITY" {
		t.Errorf("err = %v, want a TypeWithoutValueError of BATT_CAPCITY", err)
	}
}

// TestWriteParameters_NotTaken: a value the component echoes as it was is a NotTakenError.
func TestWriteParameters_NotTaken(t *testing.T) {
	t.Parallel()

	_, err := schedulemavlink.WriteParameters(t.Context(), schedulemavlink.WriteParams{
		Link:   link(stubborn(t, 3300)),
		Params: map[string]float32{"BATT_CAPACITY": 100000},
		Types:  types(t, `{"BATT_CAPACITY": "MAV_PARAM_TYPE_REAL32"}`),
	})
	var notTaken schedulemavlink.NotTakenError
	if !errors.As(err, &notTaken) || notTaken.Value != 100000 || notTaken.Echoed != 3300 {
		t.Errorf("err = %v, want a NotTakenError of 100000, echoed 3300", err)
	}
}

// TestWrite: the operation writes its schedule's params.
func TestWrite(t *testing.T) {
	t.Parallel()

	v, address := serve(t)
	params := json.RawMessage(`{"address": "` + address + `", "params": {"BATT_CAPACITY": 4000}}`)
	s := schedule.Schedule{Operation: "mavlink_write", Options: schedule.Options{Params: params}}
	if err := schedulemavlink.Write(t.Context(), s, time.Now()); err != nil {
		t.Fatal(err)
	}
	if got, _ := v.Param("BATT_CAPACITY"); got != 4000 {
		t.Errorf("BATT_CAPACITY = %v, want 4000", got)
	}
}

// TestWrite_Params: params that do not decode, an unknown type or field, a value no float32 holds, or none, are a
// ParamsError, before any request.
func TestWrite_Params(t *testing.T) {
	t.Parallel()

	for _, params := range []string{
		``,
		`{"params": {"BATT_CAPACITY": 1}, "types": {"BATT_CAPACITY": "REAL32"}}`,
		`{"params": {"BATT_CAPACITY": "1"}}`,
		`{"params": {"BATT_CAPACITY": 1e39}}`,
		`{"values": {"BATT_CAPACITY": 1}}`,
	} {
		s := schedule.Schedule{Operation: "mavlink_write", Options: schedule.Options{Params: json.RawMessage(params)}}
		var invalid schedule.ParamsError
		if err := schedulemavlink.Write(t.Context(), s, time.Now()); !errors.As(err, &invalid) {
			t.Errorf("params %q: err = %v, want a ParamsError", params, err)
		}
	}
}

// TestParamType_UnmarshalText: a type is read by its MAVLink name, and another name is an UnknownParamTypeError.
func TestParamType_UnmarshalText(t *testing.T) {
	t.Parallel()

	var typ schedulemavlink.ParamType
	if err := typ.UnmarshalText([]byte("MAV_PARAM_TYPE_INT32")); err != nil || typ.String() != "MAV_PARAM_TYPE_INT32" {
		t.Errorf("MAV_PARAM_TYPE_INT32 = %v, %v", typ, err)
	}
	var unknown schedulemavlink.UnknownParamTypeError
	if err := typ.UnmarshalText([]byte("REAL32")); !errors.As(err, &unknown) {
		t.Errorf("err = %v, want an UnknownParamTypeError", err)
	}
}

// stubborn serves, over TCP until the test ends, component 1 of system 1, which answers each PARAM_SET with the
// parameter at value, unchanged, and returns its address.
func stubborn(t *testing.T, value float32) string {
	t.Helper()

	l, err := new(net.ListenConfig).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		c, err := l.Accept()
		if err != nil {
			return
		}
		sets := make(chan common.ParamSet, 1)
		conn := mavlink.NewConn(c, common.Dialect, mavlink.WithSystemID(1), mavlink.WithComponentID(1),
			mavlink.WithHandler(func(f *mavlink.Frame) {
				var set common.ParamSet
				if f.MessageID == set.ID() && f.Decode(&set) == nil {
					select {
					case sets <- set:
					default:
					}
				}
			}))
		defer func() { _ = conn.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case <-conn.Done():
				return
			case set := <-sets:
				_ = conn.Send(ctx, &common.ParamValue{
					ParamId: set.ParamId, ParamValue: value, ParamType: set.ParamType, ParamCount: 1,
				})
			}
		}
	}()
	t.Cleanup(func() {
		cancel()
		_ = l.Close()
		<-done
	})

	return l.Addr().String()
}

// types decodes names as WriteParams.Types.
func types(t *testing.T, names string) map[string]schedulemavlink.ParamType {
	t.Helper()

	var typ map[string]schedulemavlink.ParamType
	if err := json.Unmarshal([]byte(names), &typ); err != nil {
		t.Fatal(err)
	}

	return typ
}
