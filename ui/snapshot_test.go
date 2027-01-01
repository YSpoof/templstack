package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

var visitorAttr = regexp.MustCompile(`data-templstack-visitor="([^"]*)"`)

// wantTag is the tag of the framework's session id, as the runtime compares
// it: its first digit is 0 to 7.
func wantTag(id string) string { return tagFrom("01234567", id) }

// wantNameTag is the tag of a name SnapshotVisitor gave: its first digit is
// 8 to f.
func wantNameTag(name string) string { return tagFrom("89abcdef", name) }

// tagFrom is the start of the digest of id, its first digit taken from the
// eight of first.
func tagFrom(first, id string) string {
	sum := sha256.Sum256([]byte("templstack snapshot\x00" + id))
	return first[sum[0]>>4&7:][:1] + hex.EncodeToString(sum[:8])[1:]
}

// Finding 1 of the review of add-snapshots: a page names its visitor on the
// script element, a one-way digest of the session that changes with
// StartSession and EndSession, or of the name SnapshotVisitor gave; the
// answer's headers stay those of a page that did not read the session.
func TestSnapshotVisitorTag(t *testing.T) {
	setDev(t, false)
	for _, test := range []struct {
		name   string
		cookie string
		before func(ctx context.Context)
		want   string // "" for no attribute; "new" for the tag of the session started
	}{
		{"no session", "", nil, ""},
		{"a session", plantedToken, nil, wantTag(sessionID(false, plantedToken))},
		{"not a token", "short", nil, ""},
		{"started", plantedToken, func(ctx context.Context) { StartSession(ctx, 0) }, "new"},
		{"ended", plantedToken, func(ctx context.Context) { EndSession(ctx) }, ""},
		{"named by the application", plantedToken, func(ctx context.Context) { SnapshotVisitor(ctx, "u1") }, wantNameTag("u1")},
		{"named no one", plantedToken, func(ctx context.Context) { SnapshotVisitor(ctx, "") }, ""},
	} {
		before := test.before
		h := Page(func(*http.Request) templ.Component {
			return then(templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
				if before != nil {
					before(ctx)
				}
				return nil
			}), Scripts())
		})
		r := httptest.NewRequest("GET", "/", nil)
		if test.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "__Host-session", Value: test.cookie})
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		body := rw.Body.String()
		want := test.want
		if want == "new" {
			token := strings.TrimPrefix(strings.SplitN(rw.Header().Get("Set-Cookie"), ";", 2)[0], "__Host-session=")
			want = wantTag(sessionID(false, token))
		}
		got := ""
		if m := visitorAttr.FindStringSubmatch(body); m != nil {
			got = m[1]
			if got == "" {
				t.Errorf("%s: an empty attribute is written: %s", test.name, body)
			}
		}
		if got != want {
			t.Errorf("%s: tag %q, want %q: %s", test.name, got, want, body)
		}
		if strings.Contains(body, plantedToken) || strings.Contains(body, sessionID(false, plantedToken)) {
			t.Errorf("%s: the page holds the token or the id: %s", test.name, body)
		}
		// Reading the session for the tag changes no header: a page that
		// did not read it stays private, no-cache.
		if test.before == nil {
			if got := rw.Header().Values("Cache-Control"); len(got) != 1 || got[0] != "private, no-cache" {
				t.Errorf("%s: Cache-Control %q", test.name, got)
			}
		}
	}
}

// The first digit of a tag tells its source, for a session and a name of
// the same text too: 0 to 7 a session's, 8 to f a name's.
func TestVisitorTagKinds(t *testing.T) {
	setDev(t, false)
	for i := range 64 {
		text := strconv.Itoa(i)
		session, name := tagOf(text, false), tagOf(text, true)
		if session != wantTag(text) || name != wantNameTag(text) || len(session) != 16 || session[1:] != name[1:] {
			t.Errorf("%s: session %q, name %q", text, session, name)
		}
	}
	if tagOf("", false) != "" || tagOf("", true) != "" {
		t.Error("no visitor has a tag")
	}
}

// Outside a page render the element names no visitor.
func TestSnapshotVisitorOutsideARender(t *testing.T) {
	var b strings.Builder
	if err := Scripts().Render(context.Background(), &b); err != nil || visitorAttr.MatchString(b.String()) {
		t.Errorf("%v %s", err, b.String())
	}
}

// Finding 1 of the audit: a page the application made shareable (its
// Cache-Control, set before the render, holds neither private nor
// no-store) carries the unknown tag "?", with or without a session: a
// shared cache must not hand one visitor's tag to everyone.
func TestSnapshotVisitorOfASharedPage(t *testing.T) {
	setDev(t, false)
	for _, test := range []struct {
		cache, cookie, want string
	}{
		{"public, max-age=600", plantedToken, "?"},
		{"public, max-age=600", "", "?"},
		{"max-age=600", plantedToken, "?"},
		{"Private, max-age=600", plantedToken, wantTag(sessionID(false, plantedToken))},
		{"no-store", plantedToken, wantTag(sessionID(false, plantedToken))},
		{"private=\"Set-Cookie\", max-age=60", plantedToken, "?"},
		{"", plantedToken, wantTag(sessionID(false, plantedToken))},
	} {
		page := Page(func(*http.Request) templ.Component { return Scripts() })
		h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if test.cache != "" {
				w.Header().Set("Cache-Control", test.cache)
			}
			page.ServeHTTP(w, r)
		})
		r := httptest.NewRequest("GET", "/", nil)
		if test.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "__Host-session", Value: test.cookie})
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		got := ""
		if m := visitorAttr.FindStringSubmatch(rw.Body.String()); m != nil {
			got = m[1]
		}
		if got != test.want {
			t.Errorf("Cache-Control %q, cookie %q: tag %q, want %q", test.cache, test.cookie, got, test.want)
		}
	}
}

// Finding 7 of the audit: in development mode a page that declares a
// snapshot, for a request with cookies but neither the framework's session
// nor a name SnapshotVisitor gave, is reported once, naming SnapshotVisitor.
func TestSnapshotVisitorWarning(t *testing.T) {
	logged := captureCallLog(t)
	for _, test := range []struct {
		name          string
		dev, snapshot bool
		cookie        *http.Cookie
		named         bool
		want          bool
	}{
		{"own session cookie", true, true, &http.Cookie{Name: "sid", Value: "x"}, false, true},
		{"no cookies", true, true, nil, false, false},
		{"the framework's session", true, true, &http.Cookie{Name: "session", Value: plantedToken}, false, false},
		{"named", true, true, &http.Cookie{Name: "sid", Value: "x"}, true, false},
		{"no snapshot", true, false, &http.Cookie{Name: "sid", Value: "x"}, false, false},
		{"not in development", false, true, &http.Cookie{Name: "sid", Value: "x"}, false, false},
	} {
		setDev(t, test.dev)
		warnedVisitor = new(sync.Once)
		logged.Reset()
		page := Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				if test.named {
					SnapshotVisitor(ctx, "s1")
				}
				if test.snapshot {
					render.From(ctx).DeclareState("s", "draft")
				}
				return Scripts().Render(ctx, w)
			})
		})
		for range 2 {
			r := httptest.NewRequest("GET", "http://localhost/", nil) // a host development mode serves
			if test.cookie != nil {
				r.AddCookie(test.cookie)
			}
			page.ServeHTTP(httptest.NewRecorder(), r)
		}
		if got := strings.Count(logged.String(), "ui.SnapshotVisitor"); got != map[bool]int{true: 1}[test.want] {
			t.Errorf("%s: reported %d times:\n%s", test.name, got, logged.String())
		}
	}
}

// Finding G2 of the live-frames audit: SnapshotVisitor's name replaces the
// framework's session as the visitor: in development mode a render with
// both is reported once, so a constant name copied into an application
// with accounts does not keep one visitor's layout across sign-ins.
func TestSnapshotVisitorOverSession(t *testing.T) {
	logged := captureCallLog(t)
	const said = "replaces the visitor of the framework's session"
	for _, test := range []struct {
		name         string
		dev, session bool
		named        bool
		want         bool
	}{
		{"a name and a session", true, true, true, true},
		{"a session alone", true, true, false, false},
		{"a name alone", true, false, true, false},
		{"not in development", false, true, true, false},
	} {
		setDev(t, test.dev)
		warnedNamedSession = new(sync.Once)
		logged.Reset()
		page := Page(func(*http.Request) templ.Component {
			return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
				if test.named {
					SnapshotVisitor(ctx, "everyone")
				}
				return Scripts().Render(ctx, w)
			})
		})
		for range 2 {
			r := httptest.NewRequest("GET", "http://localhost/", nil) // a host development mode serves
			if test.session {
				r.AddCookie(&http.Cookie{Name: "session", Value: plantedToken})
			}
			page.ServeHTTP(httptest.NewRecorder(), r)
		}
		if got := strings.Count(logged.String(), said); got != map[bool]int{true: 1}[test.want] {
			t.Errorf("%s: reported %d times:\n%s", test.name, got, logged.String())
		}
	}
}
