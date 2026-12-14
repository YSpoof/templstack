// Package links receives the typed links of the tree.
//
//templstack:links
package links

import "errors"

// T is a parameter type of the links package itself, which the links name
// without an import. Its name is the one a type parameter would take.
type T string

// UnmarshalText accepts a non-empty text.
func (t *T) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		return errors.New("empty")
	}
	*t = T(text)
	return nil
}

// MarshalText writes t.
func (t T) MarshalText() ([]byte, error) { return []byte(t), nil }
