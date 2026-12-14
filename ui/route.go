package ui

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// route serves a page of a route tree; generated code calls it as
// gen.Route. page returns the page's component, or noPage when the path
// names no page, as for a parameter that does not parse. When the page
// fails (its component returns an error or panics) the failure is logged
// and the answer is an error page with status 500; for noPage it is one
// with status 404. errorPages, which may be nil, gives the error pages to
// try for that status, nearest first, each inside its layouts: the first
// that renders is sent, with the page header like any rendered page; when
// none renders, each failure is logged and the answer is the plain 500 or
// 404. A function that returns nil, because the layouts cannot take the
// path's parameters, is passed over.
func route(page func(r *http.Request) templ.Component, errorPages link.ErrorPages) http.Handler {
	return servePage(page, errorPages)
}

// routeNotFound serves a path that names no page of a route tree: an error
// page of errorPages with status 404, as route does for noPage.
func routeNotFound(errorPages link.ErrorPages) http.Handler {
	return servePage(func(*http.Request) templ.Component { return noPage }, errorPages)
}

// noPage and skipped are markers that servePage recognizes by identity.
var (
	noPage     templ.Component = marker("no page")
	skipped    templ.Component = marker("skipped")
	errSkipped                 = errors.New("ui: error page passed over")
)

// marker is a component that renders nothing.
type marker string

// Render writes nothing.
func (marker) Render(context.Context, io.Writer) error { return nil }

// routeProtect returns h behind the cross-origin protection of procedure
// calls: a request a browser marks as coming from another site, or whose
// Origin differs from its Host when the browser sends no Sec-Fetch-Site,
// gets 403, unless TrustOrigin admitted its origin. Requests with a safe
// method (GET, HEAD, OPTIONS), and requests without Sec-Fetch-Site and
// Origin, as from programs other than browsers, pass.
func routeProtect(h http.Handler) http.Handler { return crossOrigin.Handler(h) }

// The functions of ui/gen, which generated code calls.
func init() {
	link.RegisterScript = registerScript
	link.Route = route
	link.RouteNotFound = routeNotFound
	link.NoPage = noPage
	link.Protect = routeProtect
}
