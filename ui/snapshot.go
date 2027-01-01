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
// The name also decides what a layout kept on screen may keep
// (docs/layouts.md): it must differ for every visitor and change at every
// sign-in and sign-out, or one visitor's layout live shards, live state
// and signals stay on screen for the next on a shared browser. And it
// decides whether a refresh of the page (RefreshPage) or the render after a
// write of a render key keeps what was typed, the open dialogs and the
// focus: only under the same name, or from a page that named no one
// (docs/refresh.md). With the framework's sessions call nothing: the name
// replaces the session's visitor, which development mode reports; the
// exception is an application that renews the session of the same person
// (RenewSession) and wants what they typed kept: it gives a random value
// made at sign-in and copied to each new session. A constant name is right
// only for an application with no accounts at all.
//
// A page also acts only for the name it was rendered with: once the
// middleware of a procedure, form or stream gives another, it is refused
// (412, refuseVisitor). So give one same name on every chain; an item whose
// chain gives no name is not checked, such as a procedure of a package
// outside the route tree, which development mode reports. An application
// that renews its sessions gives a random value kept across the renewal, or
// its other open tabs are refused after it.
//
// ctx is as for Cookie. It panics in a resource's function, which only
// reads.
func SnapshotVisitor(ctx context.Context, id string) {
	rec := writeRecord(ctx, "ui.SnapshotVisitor")
	if ctx.Value(ridingKey{}) == nil {
		rec.SetVisitor(id)
	}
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
// element of a page render, TAG the tag (tagOf) of the visitor's name: the
// one SnapshotVisitor gave, else the id of the request's session as Session sees it at this
// point of the render; "" when there is none or outside a render;
// unknownVisitor on a page a shared cache may keep (shareable), whatever the
// session, so no visitor's tag is served to others. It does not mark the
// session read: the answer's headers stay as they were. The head digest
// leaves the attribute out.
func visitorAttribute(ctx context.Context) string {
	attr := visitorTagAttribute(visitorTag(ctx))
	if attr == "" {
		return ""
	}
	if hs, ok := ctx.Value(headKey{}).(*headState); ok {
		hs.visitor = attr // the head digest is the same for every visitor
	}
	return attr
}

// visitorTagAttribute returns the attribute of the visitor's tag, "" for none.
func visitorTagAttribute(tag string) string {
	if tag == "" {
		return ""
	}
	return ` data-templstack-visitor="` + tag + `"`
}

// visitorTag returns the tag visitorAttribute writes, "" for none.
func visitorTag(ctx context.Context) string {
	rec := render.RequestFrom(ctx)
	if rec == nil || render.From(ctx) == nil {
		return ""
	}
	if shareable(ctx) {
		return unknownVisitor
	}
	id, named := rec.Visitor()
	if !named {
		id = currentSession(rec)
	}
	return tagOf(id, named)
}

// tagOf returns the tag of the visitor id, "" for none: the first 16
// hexadecimal digits of the SHA-256 of visitorDomain and id, the first bit
// set for a name SnapshotVisitor gave (named) and cleared for the id of the
// framework's session. So the first digit, 8 to f or 0 to 7, tells which
// one a tag is compared with (otherVisitor).
func tagOf(id string, named bool) string {
	if id == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(visitorDomain + id))
	sum[0] &= 0x7f
	if named {
		sum[0] |= 0x80
	}
	return hex.EncodeToString(sum[:8])
}

// namesVisitor reports whether a page of visitor tag tag names its
// visitor: neither none nor unknownVisitor, which every visitor of a
// shared copy shares. Only such a page's frame digest leaves out what the
// browser keeps current (render.Context.Cutting): the runtime replaces the
// body for another visitor's page, and two pages that name no one count as
// one visitor's.
func namesVisitor(tag string) bool {
	return tag != "" && tag != unknownVisitor
}

// warnedVisitor makes warnVisitor report once per process.
var warnedVisitor = new(sync.Once)

// warnedNamedSession makes warnVisitor report a SnapshotVisitor name over
// the framework's session once per process.
var warnedNamedSession = new(sync.Once)

// warnVisitor reports once, in development mode, a page that declares a
// snapshot for a request with cookies but neither the framework's session
// nor a name SnapshotVisitor gave: with a session cookie of the
// application's own, every visitor of a tab shares one tag. It reports
// once too a render with both a SnapshotVisitor name and the framework's
// session: the name replaces the session's visitor, so a constant one
// keeps a layout's live content and state across sign-ins.
func warnVisitor(rc *render.Context, r *http.Request) {
	rec := render.RequestFrom(r.Context())
	if !render.Dev || rec == nil {
		return
	}
	_, named := rec.Visitor()
	session := currentSession(rec) != ""
	switch {
	case named && session:
		warnedNamedSession.Do(func() {
			slog.Warn("ui: the name ui.SnapshotVisitor gave replaces the visitor of the framework's session: "+
				"snapshots, layout live shards and live state are kept per that name; with ui.StartSession call nothing, "+
				"or give a name that differs for every visitor and changes at every sign-in and sign-out", "path", r.URL.Path)
		})
	case !named && !session && rc.DeclaresState("s") && len(r.Cookies()) > 0:
		warnedVisitor.Do(func() {
			slog.Warn("ui: a page declares a Snapshot for a request with cookies but no session of ui.StartSession: "+
				"if the application keeps sessions by a cookie of its own, call ui.SnapshotVisitor in its middleware, or the visitors of a tab share the snapshots", "path", r.URL.Path)
		})
	}
}
