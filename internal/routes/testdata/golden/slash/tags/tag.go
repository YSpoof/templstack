// Package tags declares a parameter type that takes any text, a slash
// included.
package tags

import (
	"errors"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Name is any text but the empty one.
type Name string

// UnmarshalText accepts a non-empty text.
func (n *Name) UnmarshalText(text []byte) error {
	if len(text) == 0 {
		return errors.New("empty")
	}
	*n = Name(text)
	return nil
}

// MarshalText writes n.
func (n Name) MarshalText() ([]byte, error) { return []byte(n), nil }

//templstack:page
func Tag(name Name) templ.Component { return templ.Text("tags.Tag " + string(name)) }
