package rejected

import "github.com/yspoof/templstack/rx"

// Optional strings translate as null or a string: what would tell a
// pointer from its value, or hold one where only values go, is refused.

var (
	lang, other *string
	page        *int
	langs       []*string
)

// Pages holds an optional string, which no struct field may.
type Pages struct{ Lang *string }

// Optional lists the refused uses of optional strings.
var Optional = []any{
	func() bool { return lang == other }, // want "comparing two optional strings is not supported in a reactive expression: Go compares the pointers; compare each with nil, then their values"
	func() bool { return lang != other }, // want "comparing two optional strings is not supported"
	func() { *lang = "x" },               // want "assigning to *lang is not supported in a reactive expression"
	func() int { return *page },          // want "pointer dereference is not supported in a reactive expression"
	func() int { return len(langs) },     // want "len of []*string is not supported in a reactive expression"
	func() { _ = Pages{} },               // want "composite literal of type rejected.Pages"
	func() { _ = rx.Signal[*string]{} },  // want "is not supported"
	func(s string) *string { return &s }, // want "taking the address of a value is not supported in a reactive expression: pointers do not travel; pass the value"
}
