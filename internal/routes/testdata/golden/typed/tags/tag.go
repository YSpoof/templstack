// Package tags declares its own parameter type.
package tags

import (
	"errors"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Name has one to five bytes.
type Name string

// UnmarshalText accepts one to five bytes.
func (n *Name) UnmarshalText(text []byte) error {
	if len(text) == 0 || len(text) > 5 {
		return errors.New("bad name")
	}
	*n = Name(text)
	return nil
}

//templstack:page
func Tag(name Name) templ.Component { return templ.Text("tags.Tag " + string(name)) }
