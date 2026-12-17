// Package share is a share of files reached by its token, which its
// middleware checks: the endpoint of its resource, which has no token in
// its path, is refused to everyone.
package share

import (
	"net/http"

	"github.com/yspoof/templstack/ui"
)

//templstack:param token string

// RequireToken refuses, with 403, every request whose path does not carry
// the valid token a.
//
//templstack:middleware
func RequireToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.PathValue("token") != "a" {
			http.Error(w, "403 forbidden", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Files lists the files of the share id.
var Files = ui.NewResource1("share.files", func(cx *ui.Cx, id string) (string, error) {
	return "the files of share " + id, nil
})
