// Package modbus holds schedule.Operations on Modbus devices, over Modbus TCP: Read and Write, "modbus_read" and
// "modbus_write" in the scheduler. Each dials at each time, and closes the connection once done, so that none is held
// between times: many devices accept only one.
package modbus

import (
	"github.com/elojah/modbus"
)

// Table is a table of the Modbus data model, in Params by the name the modbus command gives it: "holding", "input",
// "coils" or "discrete". The holding registers by default.
type Table modbus.Table

// tables maps each table's name to it.
var tables = map[string]modbus.Table{
	"holding":  modbus.HoldingRegisters,
	"input":    modbus.InputRegisters,
	"coils":    modbus.Coils,
	"discrete": modbus.DiscreteInputs,
}

// String returns t's name in Params.
func (t Table) String() string {
	for name, table := range tables {
		if table == modbus.Table(t) {
			return name
		}
	}

	return modbus.Table(t).String()
}

// UnmarshalText sets t to the table named text, or returns an UnknownTableError.
func (t *Table) UnmarshalText(text []byte) error {
	table, ok := tables[string(text)]
	if !ok {
		return UnknownTableError{Table: string(text)}
	}
	*t = Table(table)

	return nil
}
