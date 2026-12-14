// Package colors is the directory /colors of the route tree: a page whose
// parameter has a type of the application's own.
package colors

import (
	"errors"
	"strings"
)

// Hex is a colour as six lower-case hexadecimal digits.
type Hex string

// UnmarshalText accepts six lower-case hexadecimal digits only: the page
// reads its parameter with it.
func (h *Hex) UnmarshalText(text []byte) error {
	if len(text) != 6 || strings.Trim(string(text), "0123456789abcdef") != "" {
		return errors.New("not six lower-case hexadecimal digits")
	}
	*h = Hex(text)
	return nil
}

// MarshalText writes the six digits, as UnmarshalText reads them: the typed
// link writes the parameter with it, and panics for a value the page would
// refuse.
func (h Hex) MarshalText() ([]byte, error) {
	return []byte(h), nil
}
