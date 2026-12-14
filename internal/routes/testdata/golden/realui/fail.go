package realui

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"
)

// Fail fails after writing part of the page, none of which may be sent.
//
//templstack:page
func Fail() templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, _ = io.WriteString(w, "secret")
		return errors.New("fail")
	})
}
