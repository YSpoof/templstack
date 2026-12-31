// Package members holds the pages of a signed-in visitor, behind Guard, and
// the application's sessions. It is a group: its page is at /.
//
//templstack:group
package members

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/yspoof/templstack/ui"
)

type accountKey struct{}

// accountOf returns the account Guard let through.
func accountOf(ctx context.Context) string {
	account, _ := ctx.Value(accountKey{}).(string)
	return account
}

// Guard refuses a visitor without a session and says so to the page that
// asked (ui.SessionGone). The page is to fetch itself again, and so reach the
// login, only when the browser still sent a session and this program lost it,
// as in a restart. After a sign-out the browser sends none, or, in a request
// already under way, one that was ended here: the other tabs are marked and
// stay where they are.
//
// Only a request for a page is redirected to the login. One the runtime makes
// for a part of an open page, a live shard's, a procedure's or a code
// module's, has its address below ui.AssetsPath and gets a 401: a redirect
// there would take a tab nobody touches to the login, right after a sign-out
// elsewhere too, and without the page's address to return to.
//
//templstack:middleware
func Guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		account, lost := signedIn(r)
		if account == "" {
			ui.SessionGone(w, lost)
			if strings.HasPrefix(r.URL.Path, ui.AssetsPath) {
				ui.ErrorPage(w, r, http.StatusUnauthorized)
				return
			}
			http.Redirect(w, r, loginLink(r), http.StatusSeeOther)
			return
		}
		// The framework does this for its own session only.
		w.Header().Set("Cache-Control", "private, no-store")
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), accountKey{}, account)))
	})
}

// loginLink returns the login with the page to return to in ?next=: the
// address of r, a request for a page, but its path alone when it is a POST,
// whose query names a form or a data request. One too long for a redirect is
// left out: the visitor lands on / then.
func loginLink(r *http.Request) string {
	back := r.URL.EscapedPath()
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		back = r.URL.RequestURI()
	}
	if link := "/login?next=" + url.QueryEscape(back); ui.LocalPath(link) {
		return link
	}
	return "/login"
}
