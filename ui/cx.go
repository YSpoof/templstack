// Package ui is what an application's Go code uses outside templates: the
// page handler, the browser files, the render context, procedures, and the
// shards that render part of a page again from the server (NewShard0 to
// NewShard3). It holds redirects and navigation (Redirect, Moved, Go,
// Replace, Back, AllowRedirect), chosen statuses (Fail, NotFound), the head
// of the document (Head), the origins a protected endpoint admits
// (TrustOrigin), and the stylesheet (Styles). The middleware of a route tree
// also guards the procedures and shards created by the code of its
// packages. The vocabulary of templ files is in package rx.
package ui

import (
	"context"
	"fmt"
	"net/http"

	"github.com/yspoof/templstack/internal/render"
)

// Cx is what the function of a procedure, a stream, a resource or a form
// receives as its first argument: the context and the HTTP request of the
// call.
type Cx struct {
	ctx     context.Context
	request *http.Request
	// redirected marks a call of Redirect, whatever its destination: an
	// empty one is refused, not taken for none.
	redirected bool
	// redirect is the destination Redirect recorded.
	redirect string
	// emits are the events Emit recorded.
	emits emits
	// failure is the failure Fail recorded, nil for none.
	failure error
	// refresh holds the names of the shards Refresh named, in order;
	// refreshResources those of the resources.
	refresh, refreshResources []string
	// refreshPage marks a call of RefreshPage.
	refreshPage bool
	// form marks the Cx of a form's function, the only one Stay accepts.
	form bool
	// stay marks a call of Stay not replaced by a later Redirect, keep
	// its option KeepValues.
	stay, keep bool
	// resource is the name of the resource whose function the Cx is of, ""
	// for none: such a Cx only reads (writes).
	resource string
}

// Redirect makes the call answer with a redirect to to instead of the
// procedure's result, which is ignored: the browser stops the handler at the
// call and goes to to, adding a history entry. A later call replaces the
// destination, and an earlier Stay. to follows the destination rule of
// ui.Redirect; a refused one makes the call fail with a 500, logged, as does
// a panic after Redirect.
func (cx *Cx) Redirect(to string) {
	cx.redirected = true
	cx.redirect = to
	cx.stay = false
}

// StayOption changes what Stay asks of the browser. KeepValues is its one
// value.
type StayOption uint8

// KeepValues, passed to cx.Stay, keeps what the visitor typed in the
// form's controls after the stay, instead of returning them to the values
// the page loaded with: for a dialog that stays open and shows what was just
// saved.
const KeepValues StayOption = 1

// Stay makes the success of a form's function keep the visitor on the page:
// a submission of the runtime is answered 204 with X-Templstack-Stay, so
// the runtime clears the form's errors, resets its controls (unless
// KeepValues is passed), renders the shards of Refresh again and dispatches
// the flash and the events of Emit, without navigating; a document
// submission gets the 303 to the page itself, as without Stay. It replaces
// an earlier Redirect or Stay, and a later Redirect replaces it. An error
// returned is a failure as without Stay. Outside a form's function, in a
// procedure or a stream, or with another option than KeepValues, it
// panics.
//
// A function that signs in another person than the page's, or switches the
// tenant, calls Redirect instead, or RefreshPage beside Stay: the acts of a
// page that only stays are refused from then on (docs/visitorcheck.md).
func (cx *Cx) Stay(options ...StayOption) {
	cx.writes("cx.Stay")
	if !cx.form {
		panic("ui: cx.Stay belongs in a form's function; a procedure or a stream has no page to stay on")
	}
	keep := false
	for _, o := range options {
		if o != KeepValues {
			panic(fmt.Sprintf("ui: cx.Stay got the option %d; ui.KeepValues is the only one", o))
		}
		keep = true
	}
	cx.stay, cx.keep = true, keep
	cx.redirected = false
	cx.redirect = ""
}

// Context returns the context of the request, for cancellation and deadlines.
func (cx *Cx) Context() context.Context {
	return cx.ctx
}

// Request returns the HTTP request of the call. In a resource's function it
// is the request of the page whose render reads the resource, or of the
// resource's endpoint, whose URL is not the page's; its context is the
// function's, which only reads.
func (cx *Cx) Request() *http.Request {
	return cx.request
}

// NewContext returns ctx carrying a new render context, for rendering a
// component outside HTTP, such as in a test or for static output. Within
// HTTP, Page does this.
func NewContext(ctx context.Context) context.Context {
	return render.With(ctx, &render.Context{})
}

// Request returns the HTTP request of the render that ctx belongs to, or nil
// outside HTTP.
func Request(ctx context.Context) *http.Request {
	if rc := render.From(ctx); rc != nil {
		return rc.Request
	}
	return nil
}
