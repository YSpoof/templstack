// Package colours holds a page whose parameter has a type of its own.
package colours

import (
	"errors"
	"strings"
)

// Hex is a colour as six hexadecimal digits.
type Hex string

// UnmarshalText accepts six lower-case hexadecimal digits.
func (h *Hex) UnmarshalText(text []byte) error {
	if len(text) != 6 || strings.Trim(string(text), "0123456789abcdef") != "" {
		return errors.New("not a colour")
	}
	*h = Hex(text)
	return nil
}
