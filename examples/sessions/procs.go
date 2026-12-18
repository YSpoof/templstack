package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"

	"github.com/yspoof/templstack/ui"
)

// password is the example's one password.
const password = "secret"

// checkPassword reports whether name may sign in with given, comparing in
// constant time. A real application stores a password hash (argon2id,
// bcrypt) per user, compares hashes with subtle.ConstantTimeCompare and
// limits failed attempts per account and per address.
func checkPassword(name, given string) bool {
	a, b := sha256.Sum256([]byte(given)), sha256.Sum256([]byte(password))
	return name != "" && len(name) <= 40 && subtle.ConstantTimeCompare(a[:], b[:]) == 1
}

// signInLink returns the sign-in page with back, the page to return to, in
// ?next=. back comes from the request, as long as the visitor made it (a
// long search term in the address is enough), and a redirect destination
// has a limit: when it does not fit, the link has no next, and the visitor
// lands on / after signing in.
func signInLink(back string) string {
	if link := "/signin?next=" + url.QueryEscape(back); ui.LocalPath(link) {
		return link
	}
	return "/signin"
}

// returnTo returns the page to come back to after signing in, for
// signInLink: the address of a GET or HEAD request; the path alone of any
// other (the data request of a navigation the browser renders, a form's
// post, whose query names the form), since its query is no page's
// address. A request of the framework's own endpoints (a resource read by
// the browser) names no page: the visitor returns to /.
func returnTo(r *http.Request) string {
	switch {
	case strings.HasPrefix(r.URL.Path, "/_templstack/"):
		return "/"
	case r.Method == http.MethodGet || r.Method == http.MethodHead:
		return r.URL.RequestURI()
	default:
		return r.URL.EscapedPath()
	}
}

// Viewer is who is signed in: all the page shows of the session.
type Viewer struct {
	Name string
}

// viewer reads the session. For a visitor who is not signed in it redirects
// to the sign-in page, with the page to return to, and the render ends.
var viewer = ui.NewResource0("sessions.viewer", func(cx *ui.Cx) (Viewer, error) {
	name := whoIs(cx)
	if name == "" {
		cx.Redirect(signInLink(returnTo(cx.Request())))
	}
	return Viewer{Name: name}, nil
})

// signInProc signs the visitor in and redirects to next, the page the visitor
// was sent from. next comes from the visitor, so it is used only when it is a
// path of this site: anything else, such as //evil.example, would turn the
// sign-in into an open redirect, and the server refuses it. A wrong password
// returns false, and the page says so.
var signInProc = ui.NewProc3("sessions.signIn", func(cx *ui.Cx, name, given, next string) bool {
	if !checkPassword(name, given) {
		return false
	}
	signIn(cx, name)
	if !ui.LocalPath(next) {
		next = "/"
	}
	cx.Redirect(next)
	return true
})

// signOutProc ends the session and sends the browser to the sign-in page. It
// is a procedure, never a page of GET: a page fetched ahead on hover, or a
// link on another site, must not be able to sign anyone out.
var signOutProc = ui.NewProc0("sessions.signOut", func(cx *ui.Cx) bool {
	signOut(cx)
	cx.Redirect("/signin")
	return true
})
