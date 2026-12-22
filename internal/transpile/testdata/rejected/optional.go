package rejected

import "github.com/yspoof/templstack/rx"

// Optional values translate as null or a scalar: what would tell a
// pointer from its value is refused, and so is a pointer to anything but
// a bool, an integer, a float64 or a string.

var (
	lang, other       *string
	agree, sure       *bool
	optCount, optMore *int
	choice, alt       Choice
	wrapped           OptBool
	deep              **bool
	spot              *Spot
	ratio             *float32
)

// Choice is a struct that holds an optional value: Go's == compares its
// pointers.
type Choice struct {
	Title string
	News  *bool
}

// Holder holds a Choice: == compares the pointer inside too.
type Holder struct{ C Choice }

// OptBool is a named pointer type.
type OptBool *bool

// Spot is a struct a pointer may not point to.
type Spot struct{ X int }

// Level has a method with a pointer receiver.
type Level int

// Up raises the level it points to.
func (l *Level) Up() int { *l++; return int(*l) }

var level *Level

// Optional lists the refused uses of optional values.
var Optional = []any{
	func() bool { return lang == other },       // want "comparing two optional strings is not supported in a reactive expression: Go compares the pointers; compare each with nil, then their values"
	func() bool { return lang != other },       // want "comparing two optional strings is not supported"
	func() bool { return agree == sure },       // want "comparing two optional bools is not supported in a reactive expression: Go compares the pointers"
	func() bool { return optCount != optMore }, // want "comparing two optional ints is not supported"
	func() bool { return choice == alt },       // want "comparing two rejected.Choice values, which hold optional values, is not supported in a reactive expression: Go compares the pointers inside; compare the fields"
	func(a, b Holder) bool { return a != b },   // want "comparing two rejected.Holder values, which hold optional values, is not supported"
	func() bool { // want "comparing two optional bools is not supported"
		switch agree {
		case sure:
			return true
		}
		return false
	},
	func() { *lang = "x" },                // want "assigning to *lang is not supported in a reactive expression"
	func() { *agree = true },              // want "assigning to *agree is not supported in a reactive expression"
	func(s string) *string { return &s },  // want "taking the address of a value is not supported in a reactive expression: the browser holds no pointers; pass the value"
	func() **bool { return &choice.News }, // want "taking the address of a value is not supported"
	func() bool { return wrapped != nil }, // want "OptBool"
	func() bool { return **deep },         // want "pointer dereference is not supported in a reactive expression"
	func() int { return spot.X },          // want "reading spot.X through a pointer is not supported"
	func() bool { return ratio != nil },   // want "*float32"
	func() { *optCount++ },                // want "assigning to *optCount is not supported in a reactive expression"
	func() { *optCount += 1 },             // want "assigning to *optCount is not supported in a reactive expression"
	func(v bool) *bool { return new(v) },  // want "calling new is not supported in a reactive expression"
	func() int { return level.Up() },      // want "the method Level.Up has a pointer receiver"
	func() bool { return wrapped != nil }, // want "a named pointer type does not travel; use *bool"
	func() { _ = rx.Signal[*string]{} },   // want "is not supported"
}
