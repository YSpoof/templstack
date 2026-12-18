package run

import (
	"strconv"
	"strings"
)

// panic of a string in called functions, and the string calls the links
// use: ContainsAny and TrimPrefix.

// positive returns n, or panics with a message that names it.
func positive(n int) int {
	if n <= 0 {
		panic("positive: " + strconv.Itoa(n) + " is not above 0")
	}
	return n
}

// segment refuses an empty text or one with a slash, a backslash or a NUL
// byte, and gives the rest after a leading slash.
func segment(s string) string {
	if s == "" || strings.ContainsAny(s, "/\\\x00") {
		panic("segment: refused")
	}
	return strings.TrimPrefix(s, "a")
}

// Panics calls positive: its panic, or its value.
func Panics(n int) int { return positive(n) * 2 }

// PanicFirst panics before a later call would: Go and JavaScript both stop
// at the first.
func PanicFirst(n int) int { return positive(n) + positive(n-1) }

// Segments refuses texts by ContainsAny and trims a prefix.
func Segments(n int) string {
	texts := []string{"abc", "a", "bé😀", "ab/c", "x\\y", "nul\x00", ""}
	return segment(texts[n])
}

// AnyOf reports ContainsAny over runes of several widths, and an empty
// set.
func AnyOf(n int) []bool {
	s := "x😀"
	for range n {
		s = "é" + s
	}
	return []bool{strings.ContainsAny(s, "é"), strings.ContainsAny(s, "😀q"), strings.ContainsAny(s, ""), strings.ContainsAny("", "a"), strings.ContainsAny(s, "ab")}
}

// Trimmed trims prefixes: absent, whole, empty and repeated once only.
func Trimmed(n int) []string {
	s := ""
	for range n {
		s += "ab"
	}
	return []string{strings.TrimPrefix(s, "ab"), strings.TrimPrefix(s, ""), strings.TrimPrefix(s, s), strings.TrimPrefix(s, "b"), strings.TrimPrefix("é😀", "é")}
}
