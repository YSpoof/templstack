// Package linked asks for typed links in its package links.
package linked

import (
	"errors"
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Slug is lower-case letters. It is declared in the root, which the links
// package may not import, so its links take a type parameter.
type Slug string

// UnmarshalText accepts lower-case letters, spaces and non-ASCII letters.
func (s *Slug) UnmarshalText(text []byte) error {
	if len(text) == 0 || strings.ContainsAny(string(text), "ABCDEFGHIJKLMNOPQRSTUVWXYZ") {
		return errors.New("not a slug")
	}
	*s = Slug(text)
	return nil
}

// MarshalText writes s.
func (s Slug) MarshalText() ([]byte, error) { return []byte(s), nil }

//templstack:page
func Home() templ.Component { return templ.Text("Home") }
