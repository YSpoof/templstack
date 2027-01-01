package ui

import "net/http"

// sessionGoneHeader says, on an answer to a request of the runtime, that a
// guard found no valid session: one of the values below.
const sessionGoneHeader = "X-Templstack-Session"

// The values of sessionGoneHeader. In the order of text "" < sessionGone <
// sessionGoneRefresh, so max joins those of several guards.
const (
	sessionGone        = "gone"
	sessionGoneRefresh = "gone refresh"
)

// SessionGone says that the request came without a valid session: a guard,
// an application's middleware, calls it before it refuses the request, and
// then answers as it would without it (a redirect to the login, a 401,
// ErrorPage). It sets the header X-Templstack-Session of w and nothing
// else, so call it before the answer's header is written:
//
//	if !signedIn {
//		sid, err := r.Cookie("sid")
//		ui.SessionGone(w, err == nil && !signedOut(sid.Value)) // refresh: a session was sent, and it expired or was lost
//		if strings.HasPrefix(r.URL.Path, ui.AssetsPath) { // a part of a page asks: no redirect for it to follow
//			ui.ErrorPage(w, r, http.StatusUnauthorized)
//			return
//		}
//		http.Redirect(w, r, "/login", http.StatusSeeOther)
//		return
//	}
//
// It is the guard's word: the framework never says it by itself, from a
// status or a redirect; its own value of the header, changed, says that the
// page is of another visitor (docs/visitorcheck.md), and one of a guard
// stands before it: so a guard that calls SessionGone refuses the request. One
// that hands a read on hides the word that keeps the page from acting with
// another visitor's content. The answer to a page's live connection, and to a change
// of its names, carries it when the guard of a live shard the
// page shows refused with it. The guard of a server event or of a resource
// says nothing there: those name data, not a part of the page. A live shard
// is placed only on a page whose request passed the shard's own guard, so
// its refusal is one of the page; a page may listen to an event whose guard
// it never passed. For the guard's word the runtime marks the page as signed
// out (data-templstack-session="gone"; "changed" for the framework's), and with
// refresh fetches the page again, so its guard can lead to the login.
//
// Pass refresh only when the browser still sent a session and the server
// lost it, in a restart, or let it expire. Never pass it when the browser
// sent none, or one that was signed out: a navigation nobody asked for
// would, behind a single sign-on provider, sign the person in again in
// every open tab.
//
// With a session cookie of its own, an application has to tell the two
// apart itself. A sign-out in another tab while this tab connects can meet
// a guard that still got the old cookie and finds its session unknown. For
// a session of StartSession the framework drops what the guards of a live
// connection said when another answer of the same process ended the session
// during the checks; it does not know any other session, and drops nothing
// there, nor for a shard that polls or a connection another process holds.
// So such an application passes refresh only for a session it can
// tell expired or lost from one it signed out, as signedOut above does by
// remembering the ids of signed-out sessions for a while; one that cannot
// passes false behind single sign-on.
//
// A guard that hides a page's existence behind a 404 must not call it: the
// header tells a refused name from one nothing declares. Nor must a guard
// that answers a 5xx: a session store that fails is a 503 and says nothing
// about the session, and while the checks of a live connection ignore what
// such a guard said, any other answer carries the header whatever its
// status.
func SessionGone(w http.ResponseWriter, refresh bool) {
	value := sessionGone
	if refresh {
		value = sessionGoneRefresh
	}
	w.Header().Set(sessionGoneHeader, value)
}

// tellGone says gone, what keptNames returned for the connection c, on h,
// the header of the answer to the request the checks ran for. It says
// nothing when another answer ended c's session meanwhile: the guards
// judged a session the browser has no more, a refresh after a sign-out
// could sign the person in again, and the page connects again and is told
// of the one it has now. A session that ends after this call takes the
// header back where the answer still can: serveFrames and serveNames.
func tellGone(h http.Header, c *liveConn, gone string) {
	if gone != "" && !hub.ending(c) {
		h.Set(sessionGoneHeader, gone)
	}
}
