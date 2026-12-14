// Package shared is a package of the tree without pages: the links package
// imports it.
package shared

import (
	"errors"
	"strings"
)

// Code is an upper-case code.
type Code string

// UnmarshalText accepts upper-case codes.
func (c *Code) UnmarshalText(text []byte) error {
	if len(text) == 0 || strings.ToUpper(string(text)) != string(text) {
		return errors.New("not a code")
	}
	*c = Code(text)
	return nil
}

// MarshalText writes c.
func (c Code) MarshalText() ([]byte, error) { return []byte(c), nil }
