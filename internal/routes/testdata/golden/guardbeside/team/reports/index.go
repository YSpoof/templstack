// Package reports is /{team}/reports, with middleware that refuses no one.
package reports

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:middleware
func Count(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Chain", "reports")
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Index(team string) templ.Component { return templ.Text("reports.Index " + team) }
