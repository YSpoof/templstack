// Package masks holds functions that testdata/cross calls from another
// package of the module (transpile.Sources).
package masks

import (
	"strings"

	"github.com/yspoof/templstack/internal/transpile/testdata/text"
)

// Twice is a pure function.
func Twice(n int) int { return n * 2 }

// Quad calls a function of its own package.
func Quad(n int) int { return Twice(Twice(n)) }

// Label calls a function of a third package.
func Label(s string) string { return text.Wrap(Digits(s)) }

// Digits keeps the digits of s.
func Digits(s string) string {
	out := ""
	for _, c := range strings.Split(s, "") {
		if digit(c) {
			out += c
		}
	}
	return out
}

// digit is unexported: only functions of its own package call it.
func digit(c string) bool { return strings.Contains("0123456789", c) }

// CPF writes the first eleven digits of s as 000.000.000-00.
func CPF(s string) string {
	out := ""
	for i, c := range strings.Split(Digits(s), "") {
		switch i {
		case 3, 6:
			out += "."
		case 9:
			out += "-"
		case 11:
			return out
		}
		out += c
	}
	return out
}

// Even and Odd call each other.
func Even(n int) bool {
	if n == 0 {
		return true
	}
	return Odd(n - 1)
}

// Odd calls Even.
func Odd(n int) bool {
	if n == 0 {
		return false
	}
	return Even(n - 1)
}

var table = 3

// Table reads a package variable.
func Table() int { return table }

// Pick is generic.
func Pick[T any](a, b T) T { return a }

// Div can panic.
func Div(a, b int) int { return a / b }

// Mask has a method.
type Mask struct{ Width int }

// Apply is a method.
func (m Mask) Apply(s string) string { return s }

// Grow has a pointer receiver.
func (m *Mask) Grow() int { return m.Width + 1 }

// Kind is a named int of this package, with iota constants.
type Kind int

const (
	Plain Kind = iota
	Bold
)

// Prefix is a constant of this package.
const Prefix = "#"

// Item is a struct of this package.
type Item struct {
	Name string
	Kind Kind
}

// Tag takes a struct of its package and reads its constants.
func Tag(it Item) string {
	if it.Kind == Bold {
		return Prefix + it.Name + "!"
	}
	return Prefix + it.Name
}

// Label is a method that calls a function of its package.
func (it Item) Label() string { return Tag(it) }
