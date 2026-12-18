package main

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"
)

// broken is the page for /broken. Its render fails, as a page fails when a
// service it needs does not answer: the visitor gets the error page with
// 500, the log and the hook get the error.
//
//templstack:page
//templstack:server fails on purpose to show the error page
func broken() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return errors.New("the stock service did not answer")
	})
}
