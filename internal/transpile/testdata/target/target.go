// Package target declares constants for the tests of what depends on the
// build target (targetconst.go).
package target

import "os"

// Separator is derived from a constant that differs between targets.
const Separator = "in" + string(os.PathSeparator)

// Size is the same on every target.
const Size = 20

// Level is an enumeration.
type Level int

// The levels.
const (
	Low Level = iota + 1
	High
)

// Path reads Separator in its body.
func Path(s string) string { return s + Separator }
