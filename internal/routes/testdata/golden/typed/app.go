// Package typed has path parameters of the application's own types.
package typed

import (
	"errors"
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:layout
func Layout() templ.Component { return templ.Layout("app.Layout") }

//templstack:error
func Oops(status int) templ.Component { return templ.Text("app.Oops " + strconv.Itoa(status)) }

// Slug is lower-case letters.
type Slug string

// UnmarshalText accepts lower-case letters only.
func (s *Slug) UnmarshalText(text []byte) error {
	if len(text) == 0 || strings.Trim(string(text), "abcdefghijklmnopqrstuvwxyz") != "" {
		return errors.New("not a slug")
	}
	*s = Slug(text)
	return nil
}
