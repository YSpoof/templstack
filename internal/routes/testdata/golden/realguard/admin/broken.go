package admin

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"
)

// Broken fails: its error page renders behind the same middleware, once.
//
//templstack:page
func Broken() templ.Component {
	return templ.ComponentFunc(func(context.Context, io.Writer) error { return errors.New("broken") })
}
