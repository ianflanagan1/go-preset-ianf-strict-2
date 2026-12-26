// Package fixture breaks one guardrail of each analyzer the suite runs.
package fixture

import (
	"errors"
	"os"
	"unsafe" // no-escape-hatches reports it.
)

// Size uses unsafe, so that its import is kept.
func Size() uintptr {
	return unsafe.Sizeof(0)
}

// Redirect assigns another package's variable: no-package-level-variable-changes
// reports it.
func Redirect() {
	os.Stdout = os.Stderr
}

// Port is a value type: a project named type over a basic type.
type Port int

// ParsePort is Port's parse function.
func ParsePort(n int) (Port, error) {
	if n < 1 || n > 65535 {
		return 0, errors.New("port out of range")
	}
	return Port(n), nil
}

// Pair is a value by shape with an unexported field and no parse function:
// no-mixed-struct-roles reports it.
type Pair struct {
	A int
	b int
}

// DefaultPort converts to a value type outside its parse function:
// no-value-construction-outside-parse-function reports it.
func DefaultPort() Port {
	return Port(80)
}

// Bump takes a pointer to a value type: no-value-mutation reports it.
func Bump(p *Port) Port {
	return *p
}

// Blank declares the zero value of a project type: no-zero-values reports it.
func Blank() Port {
	var p Port
	return p
}

// Failed reads a result after its call failed: no-result-read-on-failure
// reports it.
func Failed() int {
	p, err := ParsePort(1)
	if err != nil {
		return int(p)
	}
	return int(p)
}

// Discard drops the error a call returns: no-unused-errors reports it.
func Discard() {
	_, _ = ParsePort(1)
}

// Shape is sealed, with no //sumtype:decl comment:
// no-unmarked-sealed-interfaces reports it.
type Shape interface{ isShape() }

// Level is an enum.
type Level int

// The levels.
const (
	Low Level = iota + 1
	High
)

// Describe switches on an enum with a default arm: no-default-arms reports
// it.
func Describe(l Level) string {
	switch l {
	case Low:
		return "low"
	case High:
		return "high"
	default:
		return "unknown"
	}
}

// String gives a level's text under a name only fmt looks for, with no
// conversion to fmt.Stringer: no-hook-methods reports it.
func (l Level) String() string {
	return Describe(l)
}

// Reading embeds a level, which promotes its String: no-embedded-fields
// reports it.
type Reading struct {
	Level
}

// Span groups two parameters under one type: no-grouped-parameters reports
// it.
func Span(from, to int) int {
	return to - from
}

// ErrAssignable is a sentinel error that any code can assign:
// no-package-level-variables reports it.
var ErrAssignable = errors.New("assignable")

// Notify takes a boolean that chooses how it notifies:
// no-boolean-parameters-or-fields reports it.
func Notify(urgent bool) string {
	if urgent {
		return "now"
	}
	return "later"
}

// Clock is an open interface: a type in any package that has Hour
// implements it.
type Clock interface {
	Hour() int
}

// Wall is a Clock.
type Wall struct{}

// Hour returns the hour on the wall clock.
func (Wall) Hour() int {
	return 0
}

// IsWall asks which implementation of Clock c is:
// no-concrete-type-assertions-on-open-interfaces reports it.
func IsWall(c Clock) bool {
	_, ok := c.(Wall)
	return ok
}
