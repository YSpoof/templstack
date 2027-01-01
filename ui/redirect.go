package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

const (
	// navigateHeader marks a page request of the runtime's navigation in
	// place, which gets a redirect as redirectHeader instead of a 3xx.
	navigateHeader = "X-Templstack-Navigate"
	// redirectHeader holds the destination of the 204 answer that a page
	// fetched for navigation in place, a procedure call or a shard request
	// gets when it redirected.
	redirectHeader = "X-Templstack-Redirect"
)

// Redirect returns a component that ends the page's render with a redirect
// to to, status 303 See Other: rendered anywhere in a page, a layout, an
// error page or a shard, or returned by a Go page function or a shard's
// function. Nothing of the page is sent. A document load gets the 303 with
// Location; the runtime's navigation in place, a procedure call and a shard
// request get a 204 with X-Templstack-Redirect, which the runtime follows.
// A redirect wins over the status the render set (NotFound).
//
// to is a path that starts with exactly one "/", query and fragment kept as
// written, or an absolute http or https URL of an origin AllowRedirect
// admitted, at most 4096 bytes as written. Anything else (the empty text, a
// longer one, a "//" start, a backslash, a space, a control or non-ASCII
// character, a relative form, another scheme) is refused: the answer is a
// 500, and the refusal is logged. One refused for its length alone is a 414,
// not logged: a destination built from the request is as long as the
// visitor made it.
func Redirect(to string) templ.Component {
	return redirect(to, http.StatusSeeOther, "ui.Redirect")
}

// Moved is Redirect with status 308 Permanent Redirect, for a page that
// moved for good.
func Moved(to string) templ.Component {
	return redirect(to, http.StatusPermanentRedirect, "ui.Moved")
}

func redirect(to string, status int, caller string) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
		render.Must(ctx, caller).Outcome = render.Outcome{Redirected: true, Redirect: to, Status: status}
		return render.ErrEnded
	})
}

// navigates reports whether r is a page request of the runtime's navigation
// in place (navigateHeader), a prefetch for one included.
func navigates(r *http.Request) bool { return r.Header.Get(navigateHeader) == "1" }

// allowed holds the origins AllowRedirect admitted, in lower case.
var allowed sync.Map

// AllowRedirect admits redirects to absolute URLs of origin, of the form
// "https://host" or "http://host", a port up to 65535 allowed, such as
// "https://pay.example" or "http://localhost:3000". Origins compare without
// regard to case and as written: "https://pay.example" does not admit
// "https://pay.example:443". Anything else (a path, "/" included, a query, a
// fragment, user information, another scheme) is an error and admits
// nothing. TrustOrigin does not admit a redirect destination. It is safe for
// concurrent use.
func AllowRedirect(origin string) error {
	o, ok := render.Origin(origin)
	if !ok {
		return fmt.Errorf("ui.AllowRedirect: %q is not an origin of the form https://host or http://host", origin)
	}
	allowed.Store(o, true)
	return nil
}

// LocalPath reports whether to is a path that the destination rule accepts
// whatever AllowRedirect admitted: it starts with exactly one "/", holds
// only printable ASCII without a backslash or a space, query and fragment
// included, and is at most 4096 bytes long. A value from the visitor, such as the page to return to after a
// sign-in, is a safe argument of Redirect or Cx.Redirect only when it is
// one:
//
//	if !ui.LocalPath(next) {
//		next = "/"
//	}
//	cx.Redirect(next)
func LocalPath(to string) bool {
	form, _ := render.RedirectForm(to)
	return form == render.Path
}

// redirectAllowed reports whether the destination rule accepts to: a local
// path, or an absolute URL of an origin AllowRedirect admitted.
func redirectAllowed(to string) bool {
	if LocalPath(to) {
		return true
	}
	form, origin := render.RedirectForm(to)
	if form != render.Absolute {
		return false
	}
	_, ok := allowed.Load(origin)
	return ok
}

// refuseRedirect answers 500 for a destination the rule refused, and logs
// it: a bug of the application, which a silent fallback would hide. One
// refused for its length alone is a 414, unlogged (tooLong).
func refuseRedirect(rw http.ResponseWriter, r *http.Request, to string, attrs ...any) {
	if tooLong(to) {
		answerError(rw, r, "414 URI Too Long", http.StatusRequestURITooLong)
		return
	}
	logFailure(r, requestFailure(r, fmt.Errorf("ui: redirect destination %q refused", to)), "ui: redirect destination refused",
		append([]any{"method", r.Method, "path", r.URL.Path, "destination", to}, attrs...)...)
	answerError(rw, r, "500 internal server error", http.StatusInternalServerError)
}

// tooLong reports whether the destination rule refuses to for its length
// alone. The application cannot tell this from the rest: a destination it
// wrote is over the limit only when written so, one it built from the
// request (a ?next= of the request URI) is as long as the visitor made it.
// Length is taken for the visitor's doing, which is not reported, since any
// visitor can send one.
func tooLong(to string) bool {
	if len(to) <= render.MaxDestination {
		return false
	}
	form, origin := render.FormOfAnyLength(to)
	_, admitted := allowed.Load(origin)
	return form == render.Path || form == render.Absolute && admitted
}

// answerPageRedirect answers a page whose render redirected to to with
// status: a GET or HEAD from the runtime's navigation in place gets 204 with
// the destination and the page header, which the runtime requires before it
// follows the destination; any other request gets status with Location.
// Vary keeps a cache from giving one answer for the other.
func answerPageRedirect(rw http.ResponseWriter, r *http.Request, to string, status int, build string) {
	if !redirectAllowed(to) {
		privateCache(rw.Header())
		refuseRedirect(rw, r, to)
		return
	}
	h := rw.Header()
	h.Add("Vary", navigateHeader)
	privateCache(h)
	if IsNavigation(r) {
		writeRedirectAnswer(rw, to, build)
		return
	}
	h.Set("Location", to)
	rw.WriteHeader(status)
}

// answerEndpointRedirect answers a request of the endpoint e (a procedure
// call, a stream, a shard or resource request) that redirected to to: the
// redirect answer without the page header. The caller has set
// Cache-Control: no-store.
func answerEndpointRedirect(rw http.ResponseWriter, r *http.Request, to string, e endpoint, name string) {
	if !redirectAllowed(to) {
		refuseRedirect(rw, r, to, e.key, name)
		return
	}
	writeRedirectAnswer(rw, to, "")
}

// writeRedirectAnswer writes the framework's redirect answer, which the
// runtime follows instead of a 3xx that fetch would follow blindly or hide:
// 204, the destination in X-Templstack-Redirect, no body, and for a page
// fetched for navigation in place the page header with build ("" for
// none). to has passed the destination rule.
func writeRedirectAnswer(rw http.ResponseWriter, to, build string) {
	rw.Header().Set(redirectHeader, to)
	if build != "" {
		rw.Header().Set(pageHeader, build)
	}
	rw.WriteHeader(http.StatusNoContent)
}

// Go navigates the browser to to, adding a history entry, from an event
// handler or the function of an Effect; the generator translates it into a
// call of the browser's runtime. to is a path, or, as a constant only, an
// absolute http or https URL. It panics on the server.
func Go(to string) { browserOnly("ui.Go") }

// Replace is Go that replaces the current history entry instead of adding
// one. It panics on the server.
func Replace(to string) { browserOnly("ui.Replace") }

// RefreshPage fetches the page on screen again and swaps it in place, from
// an event handler, a trigger or the function of an Effect: the server
// renders it afresh while what the visitor entered stays in the browser.
// A control with a two-way binding (Bind, BindField, BindAt, BindGroup) and
// an id keeps the value the visitor gave it when the new page has a control
// with that id and the same kind of binding, and the server rendered the
// same value for it as before; focus and selection return by id. All this
// only where the new page is the same visitor's, by the name SnapshotVisitor
// gave or the session of StartSession, or the page before named no visitor
// (typed while signed out, then signed in): in another visitor's page, or
// after a session started anew for the same person, only the scroll stays.
// An application with a session cookie of its own calls SnapshotVisitor, or
// its visitors are not told apart (docs/refresh.md). It is also the way out
// of a page whose acts are refused, as another visitor signed in
// (docs/visitorcheck.md). State that handlers set
// is not kept. No history entry is added, the address and the scroll
// position stay, the leave guard is not asked. A page that cannot be
// shown in place loads as a document, after the leave guard asks.
// A procedure or a form's function calls cx.RefreshPage instead. It panics
// on the server.
func RefreshPage() { browserOnly("ui.RefreshPage") }

// Back goes one history entry back, from an event handler or the function
// of an Effect. It panics on the server.
func Back() { browserOnly("ui.Back") }

// BackOr goes one history entry back when the page's session has one to go
// back to, and otherwise navigates to to, replacing the current entry, as
// Replace does: a page opened by its address, from a bookmark or another
// site, goes to its list instead of leaving the site:
//
//	<button { on.Click(func() { ui.BackOr("/orders") })... }>Back</button>
//
// With the Navigation API the browser tells (navigation.canGoBack: an
// earlier entry of the same origin); without it, the runtime knows the
// entries it made by navigation in place, so an earlier entry left by a
// document load counts as none and to is shown. to follows the rules of Go.
// It runs from an event handler or the function of an Effect, and panics on
// the server.
func BackOr(to string) { browserOnly("ui.BackOr") }

func browserOnly(name string) {
	panic(name + ": navigation runs in the browser only, from an event handler or the function of an Effect")
}
