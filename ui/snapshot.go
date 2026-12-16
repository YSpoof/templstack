package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/yspoof/templstack/internal/render"
)

// Snapshots (add-snapshots): the runtime keeps every snapshot record under
// the tag of the visitor whose page stored it and restores a record only
// into a page of the same tag, so one visitor's drafts never reach
// another's page in the same tab. The tag is a one-way digest: neither the
// session's token nor its id can be derived from it.

// visitorDomain separates the tag's digest from every other use of the
// same input.
const visitorDomain = "templstack snapshot\x00"

// SnapshotVisitor names the visitor of the request ctx belongs to for
// snapshots, in place of the framework's session (StartSession): an
// application that keeps its sessions by a cookie of its own calls it in
// its middleware with the session's id, so that the snapshots stored for
// one visitor are never restored into another's pages. "" names no one.
// Only a one-way digest of id reaches the page, unsalted and readable by
// every script of the page: id must be bound to the session and not
// guessable, never a user id or an email, which a table reverses:
//
//	id := sessionIDFromMyCookie(r) // random, changes at each sign-in
//	ui.SnapshotVisitor(r.Context(), id)
//
// ctx is as for Cookie. It panics in a resource's function, which only
// reads.
func SnapshotVisitor(ctx context.Context, id string) {
	writeRecord(ctx, "ui.SnapshotVisitor").SetVisitor(id)
}

// unknownVisitor is the tag of a page a shared cache may keep: the runtime
// stores and restores nothing on it and keeps the records.
const unknownVisitor = "?"

type answerHeaderKey struct{}

// withAnswerHeader returns r carrying the header of its page's answer, as
// the application set it before the render.
func withAnswerHeader(r *http.Request, h http.Header) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), answerHeaderKey{}, h))
}

// shareable reports whether the answer's Cache-Control, as set before the
// render, lets a shared cache keep the page: it holds neither a bare
// private nor no-store. None at all becomes private, no-cache (Page).
func shareable(ctx context.Context) bool {
	h, ok := ctx.Value(answerHeaderKey{}).(http.Header)
	if !ok || len(h.Values("Cache-Control")) == 0 {
		return false
	}
	for _, value := range h.Values("Cache-Control") {
		for directive := range strings.SplitSeq(value, ",") {
			switch strings.ToLower(strings.TrimSpace(directive)) {
			case "private", "no-store":
				return false
			}
		}
	}
	return true
}

// visitorAttribute returns ` data-templstack-visitor="TAG"` for the script
// element of a page render, TAG the first 16 hexadecimal digits of the
// SHA-256 of visitorDomain and the visitor's name: the one SnapshotVisitor
// gave, else the id of the request's session as Session sees it at this
// point of the render; "" when there is none or outside a render;
// unknownVisitor on a page a shared cache may keep (shareable), whatever the
// session, so no visitor's tag is served to others. It does not mark the
// session read: the answer's headers stay as they were. The head digest
// leaves the attribute out.
func visitorAttribute(ctx context.Context) string {
	rec := render.RequestFrom(ctx)
	if rec == nil || render.From(ctx) == nil {
		return ""
	}
	tag := unknownVisitor
	if !shareable(ctx) {
		id, named := rec.Visitor()
		if !named {
			id = currentSession(rec)
		}
		if id == "" {
			return ""
		}
		sum := sha256.Sum256([]byte(visitorDomain + id))
		tag = hex.EncodeToString(sum[:8])
	}
	attr := ` data-templstack-visitor="` + tag + `"`
	if hs, ok := ctx.Value(headKey{}).(*headState); ok {
		hs.visitor = attr // the head digest is the same for every visitor
	}
	return attr
}

// warnedVisitor makes warnVisitor report once per process.
var warnedVisitor = new(sync.Once)

// warnVisitor reports once, in development mode, a page that declares a
// snapshot for a request with cookies but neither the framework's session
// nor a name SnapshotVisitor gave: with a session cookie of the
// application's own, every visitor of a tab shares one tag.
func warnVisitor(rc *render.Context, r *http.Request) {
	rec := render.RequestFrom(r.Context())
	if !render.Dev || rec == nil || !rc.DeclaresState("s") || len(r.Cookies()) == 0 || currentSession(rec) != "" {
		return
	}
	if _, named := rec.Visitor(); !named {
		warnedVisitor.Do(func() {
			slog.Warn("ui: a page declares a Snapshot for a request with cookies but no session of ui.StartSession: "+
				"if the application keeps sessions by a cookie of its own, call ui.SnapshotVisitor in its middleware, or the visitors of a tab share the snapshots", "path", r.URL.Path)
		})
	}
}
