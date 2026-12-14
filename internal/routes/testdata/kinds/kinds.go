// Package kinds holds a path parameter type outside the route trees.
package kinds

import "errors"

// Color is red or green.
type Color string

// UnmarshalText accepts red and green.
func (c *Color) UnmarshalText(text []byte) error {
	if s := string(text); s == "red" || s == "green" {
		*c = Color(s)
		return nil
	}
	return errors.New("not a color")
}

// Plain has no UnmarshalText.
type Plain string

// Value has UnmarshalText on its value: it compiles as a parameter type,
// and would set a copy.
type Value string

// UnmarshalText sets a copy of v.
func (v Value) UnmarshalText(text []byte) error {
	v = Value(text)
	_ = v
	return nil
}

// MarshalText writes c, for typed links.
func (c Color) MarshalText() ([]byte, error) { return []byte(c), nil }

// Tone has UnmarshalText but no MarshalText: a page may take it, a typed
// link may not.
type Tone string

// UnmarshalText accepts any text.
func (t *Tone) UnmarshalText(text []byte) error {
	*t = Tone(text)
	return nil
}
