// Package mavlink holds schedule.Operations on the parameters of a MAVLink component, such as a vehicle's autopilot,
// over TCP or UDP: Read and Write, "mavlink_read" and "mavlink_write" in the scheduler. Each dials at each time, and
// closes the connection once done, so that none is held between times, as SITL's TCP port takes one client.
package mavlink

import (
	"context"
	"fmt"

	"github.com/elojah/mavlink"
	"github.com/elojah/mavlink/dialect/common"
	"github.com/elojah/mavlink/param"
)

// Link is the component Params address, and how to reach it.
type Link struct {
	// Address is the host and port to dial, such as "sitl:5760".
	Address string `json:"address"`
	// Network is "tcp", by default, or "udp", sending to Address and reading what comes from it.
	Network string `json:"network"`
	// System and Component are the IDs of the component, 1 and 1 by default: the first vehicle's autopilot.
	System    uint8 `json:"system"`
	Component uint8 `json:"component"`
}

// defaultLink returns a Link's defaults, which Params override.
func defaultLink() Link {
	return Link{Network: "tcp", System: 1, Component: 1}
}

// dial connects to l, as a ground station: system 255, component 190. Each request on it waits 5s at most.
func (l Link) dial(ctx context.Context) (*mavlink.Conn, error) {
	conn, err := mavlink.Dial(ctx, l.Network, l.Address, common.Dialect)
	if err != nil {
		return nil, fmt.Errorf("dial %s: %w", l.Address, err)
	}

	return conn, nil
}

// texts returns params as "NAME: value".
func texts(params []param.Param) []string {
	values := make([]string, len(params))
	for i, p := range params {
		values[i] = p.Name + ": " + format(p.Value)
	}

	return values
}
