package ui

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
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

// answerContextDone ends the request r, whose context ended: by a deadline
// that passed or a middleware's own cancel, the server's act with the
// client still there, it is answered 503, as http.TimeoutHandler does; a
// client that went away is answered nothing. An answer is written here for
// every client that may still read: the empty 200 net/http writes for a
// handler that wrote nothing goes past the writer that sends the request's
// cookies (cookieWriter). A middleware's cancel is logged: a chain that
// always cancels has every request answered so, and neither the log nor the
// error hook has another word of it (logFailure). A deadline is no mistake.
// The 503 is never kept, whatever the chain set: it may carry the visitor's
// cookies. gone is clientGone(r), which the caller reads once, for the
// status told too (endedStatus): a client may leave in between.
func answerContextDone(rw http.ResponseWriter, r *http.Request, gone bool) {
	if gone {
		return
	}
	if errors.Is(r.Context().Err(), context.Canceled) {
		slog.WarnContext(r.Context(), "ui: a middleware handed on a context it cancelled: answered 503", "path", r.URL.Path)
	}
	rw.Header().Set("Cache-Control", "no-store")
	http.Error(rw, "503 service unavailable", http.StatusServiceUnavailable)
}

// endedStatus returns the status the error hook is told for a failure of
// the function of a page, a resource or a stream whose request's context ended: the
// 503 answerContextDone answers, or 500 when the client is gone and is
// answered nothing.
func endedStatus(gone bool) int {
	if gone {
		return http.StatusInternalServerError
	}
	return http.StatusServiceUnavailable
}

// arrivedKey is the key of the request context that holds the context the
// request arrived with at the framework's outermost entry (install), which
// no middleware of a chain can end; for a read that rides in a mutation's
// answer, noClient (rideResources).
type arrivedKey struct{}

// noClient is a cancelled context: the one a request arrived with that no
// client reads an answer of (clientGone).
var noClient = func() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}()

// clientGone reports whether the client of r, whose context ended, went
// away: the context r arrived with was cancelled, not only one a
// middleware derived from it. A handler around the framework's that
// cancels its own counts as the client. So does a context of
// http.Server.BaseContext that the application cancels at a shutdown: the
// clients Shutdown still drains are answered nothing.
func clientGone(r *http.Request) bool {
	arrived, ok := r.Context().Value(arrivedKey{}).(context.Context)
	if !ok {
		arrived = r.Context()
	}
	return errors.Is(arrived.Err(), context.Canceled)
}
