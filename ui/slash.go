package ui

import (
	"net/http"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// routeRedirect answers a redirect of a route handler's path step to to,
// a path and query the handler built from the canonical path, with status:
// 307 for another spelling, 308 for the other form of a page's address
// (//templstack:slash). A GET or HEAD of the runtime's navigation in place
// gets the framework's redirect answer with the page header, which the
// runtime follows in place, unless the form rule refuses to (a backslash
// in the query, a destination over render.MaxDestination bytes); any other
// request, and that one, gets status with Location, as http.Redirect
// writes it, so a submission keeps its method and body and the runtime
// loads the address as a document (an opaque redirect to its fetch).
// Vary keeps a cache from giving one answer for the other. An unsafe
// request from another site or origin gets the one refusal instead
// (refuseCrossOrigin), as at every address: the 307 comes before the
// route is known, so no open endpoint or trusted origin passes there; the
// 308 comes behind the page's chain, which refused such a request already.
func routeRedirect(w http.ResponseWriter, r *http.Request, to string, status int) {
	if refuseCrossOrigin(w, r, false) {
		return
	}
	w.Header().Add("Vary", navigateHeader)
	warnSlashRedirect(r, to)
	safe := r.Method == http.MethodGet || r.Method == http.MethodHead
	if form, _ := render.RedirectForm(to); safe && navigates(r) && form != render.Refused {
		writeRedirectAnswer(w, to, currentBuild())
		return
	}
	http.Redirect(w, r, to, status)
}

func init() { link.RouteRedirect = routeRedirect }
