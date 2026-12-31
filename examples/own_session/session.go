package main

import (
	"net/http"

	"github.com/yspoof/templstack/examples/own_session/members"
	"github.com/yspoof/templstack/ui"
)

// formBytes bounds the body of the two forms: next, the longest value, is
// at most 4096 bytes before it is escaped.
const formBytes = 16 << 10

// App is the whole application: the two plain handlers of its session, and
// the route tree for everything else. The tree checks the origin of its own
// requests; the handlers beside it need the standard library's check.
func App() http.Handler {
	protection := http.NewCrossOriginProtection()
	mux := http.NewServeMux()
	mux.Handle("POST /login", protection.Handler(http.HandlerFunc(login)))
	mux.Handle("POST /logout", protection.Handler(http.HandlerFunc(logout)))
	mux.Handle("/", Handler())
	return mux
}

// login starts a session for the chosen account and goes to next, the page
// the guard sent the visitor from. No script sees this answer, so
// ui.SessionChanged leaves a mark, which the next page tells the other tabs
// of.
func login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, formBytes)
	account, next := r.PostFormValue("account"), r.PostFormValue("next")
	if !members.Known(account) {
		http.Error(w, "No such account.", http.StatusUnprocessableEntity)
		return
	}
	// next comes from the visitor: only a path of this site is followed.
	if !ui.LocalPath(next) {
		next = "/"
	}
	members.SignIn(w, r, account)
	ui.SessionChanged(w, r)
	http.Redirect(w, r, next, http.StatusSeeOther)
}

// logout ends the session. It lands on /signedout, a page without the
// runtime, or on /login, which has it, for "Use another account".
func logout(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, formBytes)
	to := "/signedout"
	if r.PostFormValue("then") == "login" {
		to = "/login"
	}
	members.SignOut(w, r)
	ui.SessionChanged(w, r)
	http.Redirect(w, r, to, http.StatusSeeOther)
}
