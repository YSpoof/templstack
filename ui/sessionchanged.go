package ui

import (
	"net/http"
	"slices"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

const (
	// newsCookie is the reserved name of the news mark: a cookie, 1, that
	// tells the next document with the runtime that the browser's session
	// changed, which deletes it and tells the other tabs
	// (browser/sessionMark.js). The script reads it under this name and
	// under the one with the __Host- prefix.
	newsCookie = "templstack-news"
	// newsLife is how long a mark no document read waits.
	newsLife = 10 * time.Minute
)

// SessionChanged tells the browser that this answer changed the visitor's
// session, for an application with a session cookie of its own: its other
// open tabs then make their live connections again and ask for their live
// parts again, as after ui.StartSession and ui.EndSession, which say so
// themselves and need no call. Call it where the application set, replaced
// or deleted its cookie (a sign-in, a sign-out, another account), before
// the answer's status is written: later it does nothing. A second call
// changes nothing.
//
// It needs nothing of the framework around it: w and r are those of any
// handler or middleware, such as a POST /logout on the application's own
// mux that answers a 303:
//
//	func logout(w http.ResponseWriter, r *http.Request) {
//		http.SetCookie(w, &http.Cookie{Name: "sid", Path: "/", MaxAge: -1})
//		ui.SessionChanged(w, r)
//		http.Redirect(w, r, "/login", http.StatusSeeOther)
//	}
//
// In a procedure or a form's function call cx.SessionChanged.
//
// The answer to a call of the runtime (X-Templstack-Request: 1) says it in
// the header X-Templstack-Live, which the runtime reads. No script sees the
// header of a 3xx: redirect such a request with Redirect or cx.Redirect. No
// script sees the answer to any other request either, a link or a form the
// browser sends: it sets a cookie, the mark, which lives ten minutes. The
// next page with the runtime deletes it and tells the other tabs. So a
// sign-out that lands on a page without the runtime tells no tab until a
// page with it loads, unless that page includes SessionNewsScript.
//
// The answer to a navigation of the runtime (X-Templstack-Navigate: 1) gets
// both: of such an answer the runtime reads a page of the generated handler
// only, and loads the address as a document after any other, a 3xx among
// them.
//
// The mark is __Host-templstack-news with Secure on a TLS connection, and
// templstack-news without Secure on any other and in development mode. A
// browser drops a __Host- cookie from a plain HTTP page without a word, and
// a handler outside the framework cannot tell such a page from one behind a
// proxy that ends TLS (X-Forwarded-Proto is never read: any client can send
// it). The plain name arrives from both. The mark holds no secret, only 1,
// and proves nothing: a forged one, which a sibling host name can plant
// under the plain name, costs the visitor's own tabs one more request for
// their live parts, at the pace all such news is held to.
//
// In a middleware whose answer nobody gets (the checks of a live
// connection, a resource's chain run for a page's read) it does nothing.
func SessionChanged(w http.ResponseWriter, r *http.Request) { tellChanged(w, r, false) }

// tellChanged is SessionChanged; read says that the runtime reads the
// answer to its navigation: one of the generated handler.
func tellChanged(w http.ResponseWriter, r *http.Request, read bool) {
	h := w.Header()
	call, navigation := r.Header.Get(requestHeader) == "1", navigates(r)
	if call || navigation {
		h.Set(liveSessionHeader, "reconnect")
	}
	if call || navigation && read {
		return
	}
	mark := newCookie(wireName(render.Dev || r.TLS == nil, newsCookie), "1", newsLife)
	mark.HttpOnly = false // the browser's script reads it
	if line := mark.String(); !slices.Contains(h["Set-Cookie"], line) {
		h.Add("Set-Cookie", line)
	}
}

// SessionChanged is ui.SessionChanged for the request of cx: call it in a
// procedure or a form's function that changed the application's own session,
// also in a resource's function that found it changed. It goes with the
// cookies SetCookie sets: an answer with a 5xx status, a panic's among them,
// and a page render that failed tell nothing.
//
// It does nothing where no answer is left to tell it, or none that a tab
// reads: once the answer's header is written, as in a stream after its first
// frame, on a live connection, and outside a request.
func (cx *Cx) SessionChanged() {
	if rec := render.RequestFrom(cx.ctx); rec != nil {
		rec.Set(&http.Cookie{Name: newsCookie}) // send makes it SessionChanged
	}
}
