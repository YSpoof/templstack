// Package kit holds the middleware the directories of slasherr share.
package kit

import (
	"cmp"
	"net/http"
	"strconv"

	"github.com/yspoof/templstack/ui"
)

// Guard is the middleware of the directory name: a request with
// X-Refuse: name gets ui.ErrorPage, of the status X-Status gives, 404
// without; any other request is handed on.
func Guard(name string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Refuse") != name {
			next.ServeHTTP(w, r)
			return
		}
		status, _ := strconv.Atoi(cmp.Or(r.Header.Get("X-Status"), "404"))
		ui.ErrorPage(w, r, status)
	})
}
