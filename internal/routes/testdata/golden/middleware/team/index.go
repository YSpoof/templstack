// Package team is the parameter directory /{team}, with middleware.
package team

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:param team string

//templstack:middleware
func Member(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Chain", "team")
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Index(team string) templ.Component { return templ.Text("team.Index " + team) }
