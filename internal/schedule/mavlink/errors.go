package mavlink

import (
	"strconv"
)

// UnknownParamTypeError refuses a type that is not a MAV_PARAM_TYPE's name, such as "MAV_PARAM_TYPE_REAL32".
type UnknownParamTypeError struct {
	Type string
}

// Error implements error.
func (e UnknownParamTypeError) Error() string {
	return "unknown parameter type " + strconv.Quote(e.Type) + ": want a MAV_PARAM_TYPE, such as MAV_PARAM_TYPE_REAL32"
}

// TypeWithoutValueError refuses a type given for a parameter that is not set.
type TypeWithoutValueError struct {
	Name string
}

// Error implements error.
func (e TypeWithoutValueError) Error() string {
	return "type of parameter " + strconv.Quote(e.Name) + ", which is not set"
}

// NotTakenError is returned for a parameter the component echoed with another value than the one sent: it did not
// take it.
type NotTakenError struct {
	Name   string
	Value  float32
	Echoed float32
}

// Error implements error.
func (e NotTakenError) Error() string {
	return "parameter " + strconv.Quote(e.Name) + " not set to " + format(e.Value) + ": it is " + format(e.Echoed)
}

// format writes v as the component sent it.
func format(v float32) string {
	return strconv.FormatFloat(float64(v), 'g', -1, 32)
}
