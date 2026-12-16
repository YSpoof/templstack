package ui

import (
	"net/http"

	"github.com/yspoof/templstack/ui/internal/link"
)

// routeRedirect answers a redirect of a route handler's path step to to,
// a path and query the handler built from the canonical path, with status:
// 307 for another spelling, 308 for the other form of a page's address
// (//templstack:slash). A GET or HEAD of the runtime's navigation in place
// gets the framework's redirect answer with the page header, which the
// runtime follows in place; any other request gets status with Location,
// as http.Redirect writes it, so a submission keeps its method and body.
// Vary keeps a cache from giving one answer for the other.
func routeRedirect(w http.ResponseWriter, r *http.Request, to string, status int) {
	w.Header().Add("Vary", navigateHeader)
	safe := r.Method == http.MethodGet || r.Method == http.MethodHead
	if safe && r.Header.Get(navigateHeader) == "1" {
		writeRedirectAnswer(w, to, currentBuild())
		return
	}
	http.Redirect(w, r, to, status)
}

func init() { link.RouteRedirect = routeRedirect }
