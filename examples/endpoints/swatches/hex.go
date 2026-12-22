// Package swatches is the directory /swatches of the route tree: an endpoint
// that draws the image of a colour.
package swatches

import (
	"errors"
	"strings"
)

// Hex is a colour as six lower-case hexadecimal digits.
type Hex string

// UnmarshalText accepts six lower-case hexadecimal digits only. Any other
// value answers, before the endpoint runs, as a path that names nothing
// under /swatches, and nothing but hex is written into the image.
func (h *Hex) UnmarshalText(text []byte) error {
	if len(text) != 6 || strings.Trim(string(text), "0123456789abcdef") != "" {
		return errors.New("not six lower-case hexadecimal digits")
	}
	*h = Hex(text)
	return nil
}
