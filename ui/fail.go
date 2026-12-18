package ui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// Fail returns a component that ends the page's render with status, from
// 400 to 599: rendered anywhere in a page, a layout, an error page or a
// shard, or returned by a Go page function or a shard's function. Nothing of
// the page is sent. A page gets the nearest error page rendered with status,
// falling back up the tree as for a failed page, and the plain answer of
// status when none renders; a shard rendered again answers with status. A
// Fail inside an error page, or a layout around it, makes that error page
// fail, and the next one up is tried. A chosen status is not logged.
//
// A redirect (Redirect, Moved) wins over a failure, and a failure over the
// status NotFound set; among failures the last one wins. A status outside 400
// to 599 is a bug of the application: the render fails with a 500, and the
// log names the status. A panic stays a 500.
func Fail(status int) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
		rc := render.Must(ctx, "ui.Fail")
		if !rc.Outcome.Redirected {
			rc.Outcome = render.Outcome{Status: status, Failed: true}
		}
		return render.ErrEnded
	})
}

// Fail makes the call answer with status, from 400 to 599, instead of the
// procedure's result, which is ignored: the body is the plain answer of the
// status (answerFailure: 403 gives "Forbidden", 404 "404 page not found",
// an unknown name's), never anything the application wrote.
// In the browser the handler stops at the call and Failed() is "status N". A
// later call replaces the status; a Redirect wins over it; a panic is still
// a 500. A chosen status is not logged; one outside 400 to 599 makes the
// call fail with a 500, logged with the status.
func (cx *Cx) Fail(status int) {
	cx.failure = failure("cx.Fail", status)
}

// failStatus is the error of a render or call that failed with a status
// from 400 to 599 by Fail: an answer the application chose, not a failure to
// log.
type failStatus int

func (f failStatus) Error() string {
	return "ui: failed with status " + strconv.Itoa(int(f))
}

// failure returns the error of a failure with status that caller recorded:
// failStatus for a status from 400 to 599, an error naming the status for
// any other.
func failure(caller string, status int) error {
	if status < 400 || status > 599 {
		return fmt.Errorf("%s: status %d is not from 400 to 599", caller, status)
	}
	return failStatus(status)
}

// answerFailure writes the plain answer of status: its status text, or the
// number when net/http has none. A 404 is http.NotFound's, which answers
// a name nothing declares at every endpoint and a path a ServeMux does not
// serve: a name refused or failed with 404 answers as an unknown one
// (docs/security.md).
func answerFailure(rw http.ResponseWriter, status int) {
	if status == http.StatusNotFound {
		http.NotFound(rw, nil) // it reads no request
		return
	}
	http.Error(rw, cmp.Or(http.StatusText(status), strconv.Itoa(status)), status)
}

// answerContextDone ends a request whose context ended with ctxErr: a
// deadline that passed, a server's timeout with the client still there, is
// answered 503, as http.TimeoutHandler does; a client that went away is
// answered nothing.
func answerContextDone(rw http.ResponseWriter, ctxErr error) {
	if errors.Is(ctxErr, context.DeadlineExceeded) {
		http.Error(rw, "503 service unavailable", http.StatusServiceUnavailable)
	}
}
