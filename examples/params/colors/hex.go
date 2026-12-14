// Package colors is the directory /colors of the route tree: a page whose
// parameter has a type of the application's own.
package colors

import (
	"errors"
	"strings"
)

// Hex is a colour as six lower-case hexadecimal digits.
type Hex string

// UnmarshalText accepts six lower-case hexadecimal digits only. Any other
// value names no page: the error page answers 404 before the page runs.
func (h *Hex) UnmarshalText(text []byte) error {
	if len(text) != 6 || strings.Trim(string(text), "0123456789abcdef") != "" {
		return errors.New("not six lower-case hexadecimal digits")
	}
	*h = Hex(text)
	return nil
}
