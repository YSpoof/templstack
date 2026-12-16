// Package members is behind RequireMember, inside the root's middleware:
// its code is the module of members, served behind both.
package members

import (
	"net/http"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// RequireMember answers 401 unless the request carries the header X-User.
//
//templstack:middleware
func RequireMember(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-User") == "" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Add("X-Chain", "members")
		next.ServeHTTP(w, r)
	})
}

//templstack:page
func Index() templ.Component { return templ.Text("members.Index") }
