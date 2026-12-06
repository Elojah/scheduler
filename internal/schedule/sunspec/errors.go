package sunspec

import "strconv"

// ModelNotFoundError is returned for a model the device at Address does not have.
type ModelNotFoundError struct {
	Address string
	Model   uint16
}

// Error implements error.
func (e ModelNotFoundError) Error() string {
	return "no model " + strconv.Itoa(int(e.Model)) + " at " + e.Address
}

// PointNotFoundError is returned for a point Model does not have.
type PointNotFoundError struct {
	Model uint16
	Point string
}

// Error implements error.
func (e PointNotFoundError) Error() string {
	return "model " + strconv.Itoa(int(e.Model)) + " has no point " + strconv.Quote(e.Point)
}

// PointValueError is returned for a value Point does not take, before any write: a string naming no symbol of an enum,
// or a number that is not whole for an integer that is no measurement.
type PointValueError struct {
	Point string
	Value string
}

// Error implements error.
func (e PointValueError) Error() string {
	return "point " + strconv.Quote(e.Point) + " does not take " + e.Value
}

// UnsupportedValueError refuses a point's value that is neither a JSON number nor a string.
type UnsupportedValueError struct {
	Value string
}

// Error implements error.
func (e UnsupportedValueError) Error() string {
	return "a point's value is a number or a string, not " + e.Value
}
