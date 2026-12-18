package main

import (
	"context"
	"errors"
	"io"

	"github.com/a-h/templ"
)

// brokenDetail is what the failing page's render reports. It names an
// address and a password, as a real failure might, so the test can check
// that none of it reaches the visitor: it goes to the server's log only.
const brokenDetail = "the stock service at 10.0.0.7 refused password hunter2"

// broken is the page for /broken. Its render fails on purpose, as a page
// fails when a service it needs does not answer: the visitor gets the error
// page with status 500.
//
//templstack:page
//templstack:server fails on purpose to show the error page
func broken() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return errors.New(brokenDetail)
	})
}
