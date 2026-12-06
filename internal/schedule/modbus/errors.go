package modbus

import (
	"strconv"
)

// UnknownTableError refuses a table that is not "holding", "input", "coils" or "discrete".
type UnknownTableError struct {
	Table string
}

// Error implements error.
func (e UnknownTableError) Error() string {
	return "unknown table " + strconv.Quote(e.Table) + `: want "holding", "input", "coils" or "discrete"`
}

// ReadOnlyTableError refuses a write to a table other than the holding registers and the coils.
type ReadOnlyTableError struct {
	Table Table
}

// Error implements error.
func (e ReadOnlyTableError) Error() string {
	return "cannot write " + e.Table.String() + `: want "holding" or "coils"`
}

// CoilValueError refuses a coil's value that is neither 0 nor 1.
type CoilValueError struct {
	Value uint16
}

// Error implements error.
func (e CoilValueError) Error() string {
	return "coil value " + strconv.Itoa(int(e.Value)) + ": want 0 or 1"
}
