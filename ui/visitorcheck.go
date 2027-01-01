package ui

import (
	"log/slog"
	"net/http"
	"regexp"
	"sync"

	"github.com/yspoof/templstack/internal/render"
)

// The visitor check: a page acts only for the visitor it was rendered for.
// Every request of the runtime carries its page's visitor tag in
// X-Templstack-Visitor. Once the middleware handed the request on, which may
// name the visitor (SnapshotVisitor), and before anything of its body is
// decoded, the tag is compared with the request's visitor (otherVisitor). A
// session that became another one's in another tab would otherwise run the
// old page's acts, with the ids the old page holds, for the new visitor. An
// act of another visitor's page is refused (refuseVisitor): a procedure, a
// form, an upload hook but abort, a stream the runtime does not repeat. A read is
// served, with the rights of the visitor it runs for, and marked
// (markVisitor): a shard, a resource, a stream declared with Restart, the
// live connection and an update of its names. The check guards a visitor
// against their own old page and is no authorization: a request without the
// header is served.
//
// A page rendered for one visitor never comes to send another's tag. Its
// answer tells it a new one, in X-Templstack-Visitor, in two cases only
// (tellVisitor): a page of no one whose own request signed someone in, and a
// session the application renewed for the same person (RenewSession). A
// session started over another (StartSession) may be another person's, which
// nothing here can tell from a renewal: the page is told nothing, and its acts
// are refused until it is refreshed or left.

// sessionOther is the value of sessionGoneHeader that says the request's
// page is of another visitor. Unlike the others it is the framework's word,
// so one of a guard stands before it.
const sessionOther = "changed"

// tagForm is the form of a visitor's tag (tagOf).
var tagForm = regexp.MustCompile(`^[0-9a-f]{16}$`)

// pageTag returns the tag of the page that sent r, "" for one that names no
// one ("", none, "?" of a shared page) or is of another form.
func pageTag(r *http.Request) string {
	if sent := r.Header.Values(visitorHeader); len(sent) == 1 && tagForm.MatchString(sent[0]) {
		return sent[0]
	}
	return ""
}

// ofName reports whether tag is a name's, one SnapshotVisitor gave: its
// first digit is 8 to f (tagOf).
func ofName(tag string) bool { return tag >= "8" }

// otherVisitor reports whether the page that sent r, a request the
// middleware handed on, names another visitor than r's. A tag is compared
// with its own kind alone, which its first digit tells (tagOf):
//
//   - a session's with the one the middleware left: another visitor when it
//     left one and the tag is not that one's, nor the carried one's that the
//     middleware renewed (RenewSession). A session the middleware started over
//     the page's own is another visitor's. What the function does to the
//     session comes after the check;
//   - a name's with the one SnapshotVisitor gave: another visitor when it
//     gave one that differs. Middleware that names no one, as that of a
//     package outside the page's, tells nothing.
//
// A page without a tag (pageTag) and a request with no visitor compare with
// nothing: what such a request may do is the guards' to say.
func otherVisitor(r *http.Request) bool {
	rec, tag := render.RequestFrom(r.Context()), pageTag(r)
	if rec == nil || tag == "" {
		return false
	}
	if ofName(tag) {
		name, _ := rec.Visitor()
		return name != "" && tag != tagOf(name, true)
	}
	left := currentSession(rec)
	if left == "" || tag == tagOf(left, false) {
		return false
	}
	return tag != tagOf(incomingSession(rec), false) || !renewals(rec).has(left)
}

// refuseVisitor answers r, an act the middleware of the item of e called name
// handed on, when its page is
// of another visitor, and reports whether it did: 412 Precondition Failed,
// without the build of refuseStale's, with X-Templstack-Session: changed
// (sayOther).
// The cookies the middleware set go with it, as with any refusal.
func refuseVisitor(rw http.ResponseWriter, r *http.Request, e endpoint, name string) bool {
	keepChecked(r, e, name)
	if !otherVisitor(r) {
		return false
	}
	sayOther(rw.Header())
	answerError(rw, r, "412 precondition failed: the page is of another visitor; reload it", http.StatusPreconditionFailed)
	return true
}

// markVisitor adds X-Templstack-Session: changed to the answer to r, a read
// the middleware of the item of e called name handed on ("" for the live
// connection's, which are several), when its page is of another visitor
// (sayOther).
func markVisitor(rw http.ResponseWriter, r *http.Request, e endpoint, name string) {
	keepChecked(r, e, name)
	if otherVisitor(r) {
		sayOther(rw.Header())
	}
}

// sayOther sets X-Templstack-Session: changed on h, unless a guard that
// handed the request on set the header (SessionGone): its word stands.
func sayOther(h http.Header) {
	if h.Get(sessionGoneHeader) == "" {
		h.Set(sessionGoneHeader, sessionOther)
	}
}

// namelessKey keys, in a request's record (Once), whether the request arrived
// with no name: its middleware had given none (SnapshotVisitor) at the visitor
// check, before the function, which may give one. false for a request that
// reached no check.
type namelessKey struct{}

// keepChecked keeps whether r arrived with no name (namelessKey), at its
// visitor check for the item of e called name, and warns of an item that is
// not checked.
func keepChecked(r *http.Request, e endpoint, name string) {
	rec := render.RequestFrom(r.Context())
	if rec == nil {
		return
	}
	id, named := rec.Visitor()
	rec.Once(namelessKey{}, func() any { return id == "" })
	if !named {
		warnUnchecked(r, e, name)
	}
}

// uncheckedWarned holds the items warnUnchecked warned of, kind and name.
var uncheckedWarned sync.Map

// warnUnchecked warns once per item, in development mode, when a page with
// the tag of a name asks for the item of e called name ("" for none to
// warn of), whose middleware gave no name: otherVisitor compares nothing.
func warnUnchecked(r *http.Request, e endpoint, name string) {
	if !render.Dev || name == "" || !ofName(pageTag(r)) {
		return
	}
	if _, warned := uncheckedWarned.LoadOrStore([2]string{e.key, name}, true); !warned {
		slog.WarnContext(r.Context(), "ui: a request of a page that ui.SnapshotVisitor named is not checked against the page's visitor: its middleware names none; "+
			"call ui.SnapshotVisitor there with the same name, or an old page of another visitor can use it", e.key, name)
	}
}

// tellVisitor tells the page that sent r its new tag in h, the header of the
// answer of status to r, when the request signed someone in on a page of no one
// or renewed the page's session: by newTag for a request of a part of the page
// on screen, which says the tag it is of; by tellRenewed for a page the runtime
// fetches. A document's load or form post
// is told nothing, nor is a part's redirect or page refresh (cx.RefreshPage),
// whose page brings its tag, nor an answer from status 500 up, which starts
// no session.
func tellVisitor(h http.Header, r *http.Request, rec *render.Request, status int) {
	if status >= 500 {
		return
	}
	if navigates(r) || r.Header.Get(prefetchHeader) == "1" {
		tellRenewed(h, rec)
		return
	}
	if status >= 300 && status < 400 || h.Get(redirectHeader) != "" || h.Get(refreshPageHeader) != "" {
		return
	}
	// A POST, whose answer no shared cache keeps.
	sent := r.Header.Values(visitorHeader)
	if len(sent) != 1 || r.Method != http.MethodPost || r.Header.Get(requestHeader) != "1" {
		return
	}
	if tag := newTag(rec, sent[0]); tag != "" && tag != sent[0] {
		h.Set(visitorHeader, tag)
	}
}

// tellRenewed tells, in h, the header of an answer to a page fetch of the
// runtime (a navigation, a prefetch), that the request of rec renewed the
// session (RenewSession): the tag of the one it leaves, and in X-Templstack-Visitor-From
// that of the one its cookie carried. The page on screen stays when the
// fetched one is not shown, a redirect or a refusal to a prefetch too, and
// adopts the new tag only when the other is its own, so a fetch from A's page
// that renews B's session gives it nothing. A script reads no header of a 3xx,
// only of the runtime's own redirect answer: redirectWriter and
// answerPageRedirect write that one, but not for the redirect to the other
// form of a page's address, nor does a handler outside a route tree. No cache
// may keep the answer, a CDN's neither.
func tellRenewed(h http.Header, rec *render.Request) {
	left := currentSession(rec)
	if !renewals(rec).has(left) {
		return
	}
	h.Set(visitorHeader, tagOf(left, false))
	h.Set(visitorFromHeader, tagOf(incomingSession(rec), false))
	neverStore(h)
}

// newTag returns the tag of the visitor the answer of rec leaves, for a page
// that sent the tag sent, "" for none to tell:
//
//   - to a page of no one, when the request arrived with no one, that of who
//     it signed in: a name's when it gave a name, as visitorTag does, else a
//     session's;
//   - to a page of the session the cookie carried that of the same person's
//     new one, which RenewSession started.
//
// No other: not another session's, nor another name's. An application that
// names its visitor gives a name that survives its renewals.
func newTag(rec *render.Request, sent string) string {
	carried, left := incomingSession(rec), currentSession(rec)
	if sent != "" {
		if sent == tagOf(carried, false) && renewals(rec).has(left) {
			return tagOf(left, false)
		}
		return ""
	}
	name, named := rec.Visitor()
	nameless, _ := rec.Once(namelessKey{}, func() any { return false })
	switch {
	case carried != "":
		return ""
	case !named:
		return tagOf(left, false)
	case nameless.(bool):
		return tagOf(name, true)
	}
	return ""
}
