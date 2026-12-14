// Package tags declares its own parameter type: a page package, which the
// links package may not import.
package tags

import (
	"errors"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Name has one to twenty bytes.
type Name string

// UnmarshalText accepts one to twenty bytes.
func (n *Name) UnmarshalText(text []byte) error {
	if len(text) == 0 || len(text) > 20 {
		return errors.New("bad name")
	}
	*n = Name(text)
	return nil
}

// MarshalText writes n.
func (n Name) MarshalText() ([]byte, error) { return []byte(n), nil }

//templstack:page
func Tag(name Name) templ.Component { return templ.Text("tags.Tag " + string(name)) }
