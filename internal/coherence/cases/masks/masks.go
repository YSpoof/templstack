// Package masks holds functions that the cases of package cases call from
// another package of the module: the translator reads their bodies from
// this package's own check (transpile.Sources).
package masks

import "strings"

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

// digit is unexported: only functions of this package call it.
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

// PerUnit panics with a zero n.
func PerUnit(a, n int) int { return a / n }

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
