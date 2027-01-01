package ui

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// A token of the right form, as an attacker could plant it.
const plantedToken = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

var (
	tokenCookie = regexp.MustCompile(`^__Host-session=([A-Za-z0-9_-]{43}); Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Lax$`)
	hexID       = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// The procedure and shard of these tests read the session of their request.
var (
	_ = NewProc0("uiSessionTest.read", func(cx *Cx) string { return Session(cx) })
	_ = NewProc0("uiSessionTest.setAndFail", func(cx *Cx) string {
		SetCookie(cx, "theme", "dark", 0)
		panic("after the cookie")
	})
	_ = NewProc0("uiSessionTest.endAndRedirect", func(cx *Cx) string {
		EndSession(cx)
		cx.Redirect("/")
		return ""
	})
	_ = NewProc0("uiSessionTest.set", func(cx *Cx) string {
		SetCookie(cx, "theme", "dark", 0)
		return ""
	})
	_ = NewProc0("uiSessionTest.endAndFail", func(cx *Cx) string {
		SetCookie(cx, "theme", "dark", 0)
		EndSession(cx)
		panic("after the sign-out")
	})
	_ = NewProc0("uiSessionTest.startAndFail", func(cx *Cx) string {
		StartSession(cx, 0)
		panic("after the sign-in")
	})
	_ = NewShard0("uiSessionTest.shard", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, Session(ctx))
			return err
		})
	})
	_ = NewShard0("uiSessionTest.shardFails", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			SetCookie(ctx, "theme", "dark", 0)
			return errors.New("after the cookie")
		})
	})
)

func id(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func TestStartSession(t *testing.T) {
	setDev(t, false)
	r := httptest.NewRequest("POST", "/signin", nil)
	r.Header.Set("Cookie", "__Host-session="+plantedToken)
	var before, started, after string
	rw := serveRecorded(r, func(w http.ResponseWriter, r *http.Request) {
		before = Session(r.Context())
		started = StartSession(r.Context(), 30*24*time.Hour)
		after = Session(r.Context())
		w.WriteHeader(http.StatusSeeOther)
	})
	cookies := setCookies(rw)
	if len(cookies) != 1 || !tokenCookie.MatchString(cookies[0]) {
		t.Fatalf("Set-Cookie %q", cookies)
	}
	token := tokenCookie.FindStringSubmatch(cookies[0])[1]
	// Fixation: the planted token is never kept.
	if token == plantedToken || before != id(plantedToken) {
		t.Errorf("planted token: kept %v, read before as %q", token == plantedToken, before)
	}
	if !hexID.MatchString(started) || started == token || started != id(token) || after != started {
		t.Errorf("id %q, token %q, read after %q", started, token, after)
	}
	// Two starts make two tokens.
	again := serveRecorded(httptest.NewRequest("POST", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		StartSession(r.Context(), 30*24*time.Hour)
		w.WriteHeader(http.StatusOK)
	})
	if setCookies(again)[0] == cookies[0] {
		t.Error("two sessions with one token")
	}
	serveRecorded(httptest.NewRequest("POST", "/", nil), func(_ http.ResponseWriter, r *http.Request) {
		mustPanic(t, "negative maxAge", func() { StartSession(r.Context(), -1) }, "ui.StartSession: maxAge is negative")
	})
}

// A session for longer than the cap starts, for 400 days.
func TestStartSessionLong(t *testing.T) {
	setDev(t, false)
	rw := serveRecorded(httptest.NewRequest("POST", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		StartSession(r.Context(), math.MaxInt64)
		w.WriteHeader(http.StatusOK)
	})
	if got := setCookies(rw); len(got) != 1 || !strings.Contains(got[0], "; Max-Age=34560000;") {
		t.Errorf("Set-Cookie %q", got)
	}
}

func TestSessionDevelopmentName(t *testing.T) {
	setDev(t, true)
	rw := serveRecorded(httptest.NewRequest("POST", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		StartSession(r.Context(), 0)
		w.WriteHeader(http.StatusOK)
	})
	if got := setCookies(rw); len(got) != 1 || !regexp.MustCompile(`^session=[A-Za-z0-9_-]{43}; Path=/; HttpOnly; SameSite=Lax$`).MatchString(got[0]) {
		t.Errorf("Set-Cookie %q", got)
	}
}

func TestSessionRead(t *testing.T) {
	setDev(t, false)
	valid := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ" // 43, the last character's free bits zero
	for _, test := range []struct{ cookie, want string }{
		{"", ""},
		{"__Host-session=abc", ""},
		{"__Host-session=" + valid, id(valid)},
		{"__Host-session=" + valid + "x", ""}, // 44 characters
		{"__Host-session=" + strings.Replace(valid, "a", "+", 1), ""},      // not base64url
		{"__Host-session=abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPR", ""}, // free bits set
		{"session=" + valid, ""}, // a development cookie in production
	} {
		r := httptest.NewRequest("GET", "/", nil)
		if test.cookie != "" {
			r.Header.Set("Cookie", test.cookie)
		}
		got := "unset"
		serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) { got = Session(r.Context()) })
		if got != test.want {
			t.Errorf("Cookie: %q: Session %q, want %q", test.cookie, got, test.want)
		}
	}
}

func TestEndSession(t *testing.T) {
	setDev(t, false)
	r := httptest.NewRequest("POST", "/signout", nil)
	r.Header.Set("Cookie", "__Host-session="+plantedToken)
	var after, restarted string
	rw := serveRecorded(r, func(w http.ResponseWriter, r *http.Request) {
		EndSession(r.Context())
		after = Session(r.Context())
		w.Header().Set("Location", "/")
		w.WriteHeader(http.StatusSeeOther)
	})
	if got := setCookies(rw); after != "" || len(got) != 1 || got[0] != "__Host-session=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax" {
		t.Errorf("after EndSession: Session %q, Set-Cookie %q", after, got)
	}
	// Start after end: the new session.
	serveRecorded(httptest.NewRequest("POST", "/", nil), func(_ http.ResponseWriter, r *http.Request) {
		EndSession(r.Context())
		restarted = StartSession(r.Context(), 0)
		if Session(r.Context()) != restarted {
			t.Error("the session started after EndSession is not read")
		}
	})
}

// sessionPage serves a page whose component runs body.
func sessionPage(body func(ctx context.Context) error) http.Handler {
	return Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if err := body(ctx); err != nil {
				return err
			}
			_, err := io.WriteString(w, "page")
			return err
		})
	})
}

func TestSessionPagesAreNotStored(t *testing.T) {
	setDev(t, false)
	reads := func(ctx context.Context) error { Session(ctx); return nil }
	for _, test := range []struct {
		name string
		h    http.Handler
		set  string // Cache-Control set before the page
		want string
	}{
		{"read", sessionPage(reads), "", "private, no-store"},
		{"not read", sessionPage(func(context.Context) error { return nil }), "", "private, no-cache"},
		// A Cache-Control set before gives way: a shared cache must never
		// keep a page of a session.
		{"set by the application", sessionPage(reads), "public, max-age=600", "private, no-store"},
		{"not read, set by the application", sessionPage(func(context.Context) error { return nil }), "public, max-age=600", "public, max-age=600"},
		{"started", sessionPage(func(ctx context.Context) error { StartSession(ctx, 0); return nil }), "", "private, no-store"},
		{"read by a failed render", sessionPage(func(ctx context.Context) error { Session(ctx); return errors.New("x") }), "", "no-store"},
		{"read and redirected", sessionPage(func(ctx context.Context) error {
			Session(ctx)
			return Redirect("/").Render(ctx, io.Discard)
		}), "", "private, no-store"},
		// A middleware that reads the session guards the page: the page is
		// the session's too.
		{"read by a middleware", behind(&link.Middleware{Own: []func(http.Handler) http.Handler{func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				Session(r.Context())
				next.ServeHTTP(w, r)
			})
		}}}, sessionPage(func(context.Context) error { return nil })), "", "private, no-store"},
	} {
		rw := httptest.NewRecorder()
		if test.set != "" {
			rw.Header().Set("Cache-Control", test.set)
		}
		h := test.h
		if test.name == "read by a middleware" {
			// The generated handler installs the record before the chain.
			h = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w, r = install(w, r)
				test.h.ServeHTTP(w, r)
			})
		}
		h.ServeHTTP(rw, htmlRequest("GET", "/"))
		if got := rw.Header().Values("Cache-Control"); len(got) != 1 || got[0] != test.want {
			t.Errorf("%s: Cache-Control %q, want %q", test.name, got, test.want)
		}
	}
}

func TestPageCookies(t *testing.T) {
	setDev(t, true)
	setTheme := func(ctx context.Context) error { SetCookie(ctx, "theme", "dark", 365*24*time.Hour); return nil }
	for _, test := range []struct {
		name   string
		h      http.Handler
		status int
		want   []string
	}{
		{"component", sessionPage(setTheme), 200, []string{"theme=dark; Path=/; Max-Age=31536000; HttpOnly; SameSite=Lax"}},
		// A render that redirected keeps its cookies. Never a sign-out:
		// a GET page changes no state (docs/sessions.md).
		{"cookie with a redirect", sessionPage(func(ctx context.Context) error {
			_ = setTheme(ctx)
			return Redirect("/").Render(ctx, io.Discard)
		}), 303, []string{"theme=dark; Path=/; Max-Age=31536000; HttpOnly; SameSite=Lax"}},
		{"failed render", sessionPage(func(ctx context.Context) error { _ = setTheme(ctx); return errors.New("later") }), 500, nil},
		{"panicked render", sessionPage(func(ctx context.Context) error { _ = setTheme(ctx); panic("later") }), 500, nil},
		{"failed with a status", sessionPage(func(ctx context.Context) error {
			_ = setTheme(ctx)
			return Fail(http.StatusForbidden).Render(ctx, io.Discard)
		}), 403, nil},
		{"not found", sessionPage(func(ctx context.Context) error {
			_ = setTheme(ctx)
			return NotFound(nil).Render(ctx, io.Discard)
		}), 404, []string{"theme=dark; Path=/; Max-Age=31536000; HttpOnly; SameSite=Lax"}},
	} {
		captureCallLog(t)
		rw := httptest.NewRecorder()
		test.h.ServeHTTP(rw, localRequest("GET", "/"))
		if got := setCookies(rw); rw.Code != test.status || strings.Join(got, "|") != strings.Join(test.want, "|") {
			t.Errorf("%s: %d, Set-Cookie %q; want %d, %q", test.name, rw.Code, got, test.status, test.want)
		}
	}
}

func TestErrorPageCookies(t *testing.T) {
	setDev(t, true)
	captureCallLog(t)
	page := func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
			SetCookie(ctx, "page", "1", 0)
			return Fail(http.StatusForbidden).Render(ctx, io.Discard)
		})
	}
	errorPages := func(*http.Request, int) []func() templ.Component {
		return []func() templ.Component{
			func() templ.Component {
				return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
					SetCookie(ctx, "firstError", "1", 0)
					return errors.New("broken too")
				})
			},
			func() templ.Component {
				return templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
					SetCookie(ctx, "secondError", "1", 0)
					return nil
				})
			},
		}
	}
	rw := httptest.NewRecorder()
	r := localRequest("GET", "/")
	r.Header.Set("Accept", "text/html")
	servePage(page, errorPages).ServeHTTP(rw, r)
	if got := setCookies(rw); rw.Code != 403 || len(got) != 1 || !strings.HasPrefix(got[0], "secondError=1;") {
		t.Errorf("%d, Set-Cookie %q; want the cookie of the error page that rendered only", rw.Code, got)
	}
}

// postAssets posts a call or shard request of the runtime through Assets,
// which installs the request record, with the cookie header cookie.
func postAssets(path, body, cookie string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, r)
	return rw
}

func TestCallAndShardCookies(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	cookie := "__Host-session=" + plantedToken
	if rw := postAssets(callPath+"uiSessionTest.read", "[]", cookie); rw.Code != 200 || !strings.Contains(rw.Body.String(), id(plantedToken)) {
		t.Errorf("procedure: %d %q, want the id of its request's session", rw.Code, rw.Body)
	}
	if rw := postAssets(shardPath+"uiSessionTest.shard", `{"instance":"1","args":[],"signals":{}}`, cookie); rw.Code != 200 || rw.Body.String() != id(plantedToken) {
		t.Errorf("shard rendered again: %d %q, want the id of its request's session", rw.Code, rw.Body)
	}
	if rw := postAssets(callPath+"uiSessionTest.set", "[]", ""); rw.Code != 200 || len(setCookies(rw)) != 1 ||
		setCookies(rw)[0] != "__Host-theme=dark; Path=/; HttpOnly; Secure; SameSite=Lax" {
		t.Errorf("procedure's cookie: %d %q", rw.Code, setCookies(rw))
	}
	rw := postAssets(callPath+"uiSessionTest.endAndRedirect", "[]", cookie)
	if rw.Code != 204 || rw.Header().Get(redirectHeader) != "/" || len(setCookies(rw)) != 1 || !strings.HasPrefix(setCookies(rw)[0], "__Host-session=; Path=/; Max-Age=0;") {
		t.Errorf("redirected procedure: %d %v", rw.Code, rw.Header())
	}
	captureShardLog(t)
	for _, path := range []string{callPath + "uiSessionTest.setAndFail", shardPath + "uiSessionTest.shardFails"} {
		body := "[]"
		if strings.HasPrefix(path, shardPath) {
			body = `{"instance":"1","args":[],"signals":{}}`
		}
		if rw := postAssets(path, body, ""); rw.Code != 500 || len(setCookies(rw)) != 0 {
			t.Errorf("%s: %d, Set-Cookie %q; want 500 without", path, rw.Code, setCookies(rw))
		}
	}
}

func TestMiddlewareRedirectKeepsCookies(t *testing.T) {
	setDev(t, true)
	signIn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			EndSession(r.Context())
			http.SetCookie(w, &http.Cookie{Name: "own", Value: "1"})
			http.Redirect(w, r, "/signin", http.StatusSeeOther)
		})
	}
	h := behind(&link.Middleware{Own: []func(http.Handler) http.Handler{signIn}}, sessionPage(func(context.Context) error { return nil }))
	for _, navigate := range []bool{false, true} {
		r := localRequest("GET", "/private")
		if navigate {
			r.Header.Set(navigateHeader, "1")
		}
		rw := httptest.NewRecorder()
		w, r := install(rw, r)
		h.ServeHTTP(w, r)
		got := strings.Join(setCookies(rw), "|")
		if !strings.Contains(got, "own=1") || !strings.Contains(got, "session=; Path=/; Max-Age=0") {
			t.Errorf("navigate %v: %d, Set-Cookie %q", navigate, rw.Code, got)
		}
	}
}

// The deletion of the session's cookie is sent with any answer, a 5xx and a
// failed render included: a sign-out that fails after EndSession still
// signs out. Every other cookie of the failure is dropped, a new session's
// too.
func TestSessionEndAlwaysSent(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	const deleted = "__Host-session=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax"
	cookie := "__Host-session=" + plantedToken
	if rw := postAssets(callPath+"uiSessionTest.endAndFail", "[]", cookie); rw.Code != 500 || strings.Join(setCookies(rw), "|") != deleted {
		t.Errorf("procedure: %d, Set-Cookie %q; want 500 with the deletion only", rw.Code, setCookies(rw))
	}
	if rw := postAssets(callPath+"uiSessionTest.startAndFail", "[]", cookie); rw.Code != 500 || len(setCookies(rw)) != 0 {
		t.Errorf("failed sign-in: %d, Set-Cookie %q; want 500 without", rw.Code, setCookies(rw))
	}
	for _, status := range []int{http.StatusInternalServerError, http.StatusForbidden} {
		rw := httptest.NewRecorder()
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", cookie)
		sessionPage(func(ctx context.Context) error {
			SetCookie(ctx, "theme", "dark", 0)
			EndSession(ctx)
			if status == http.StatusForbidden {
				return Fail(status).Render(ctx, io.Discard)
			}
			return errors.New("later")
		}).ServeHTTP(rw, r)
		if rw.Code != status || strings.Join(setCookies(rw), "|") != deleted {
			t.Errorf("failed render %d: %d, Set-Cookie %q; want the deletion only", status, rw.Code, setCookies(rw))
		}
	}
}

// RenewSession is StartSession over the session that arrived: another token
// and id, its cookie and expiry. Without one there is nothing to renew.
func TestRenewSession(t *testing.T) {
	setDev(t, false)
	rw := serveRecorded(requestOf(plantedToken), func(rw http.ResponseWriter, r *http.Request) {
		old := Session(r.Context())
		id := RenewSession(r.Context(), 30*24*time.Hour)
		if id == old || id != Session(r.Context()) || !hexID.MatchString(id) {
			t.Errorf("id %q after %q, Session %q", id, old, Session(r.Context()))
		}
		mustPanic(t, "negative maxAge", func() { RenewSession(r.Context(), -1) }, "ui.RenewSession: maxAge is negative")
		rw.WriteHeader(http.StatusOK)
	})
	if got := setCookies(rw); len(got) != 1 || !tokenCookie.MatchString(got[0]) || strings.Contains(got[0], plantedToken) {
		t.Errorf("Set-Cookie %q", got)
	}
	for name, c := range map[string]struct {
		token string
		act   func(ctx context.Context)
	}{
		"no session":                        {"", func(context.Context) {}},
		"a cookie that is none":             {"short", func(context.Context) {}},
		"ended in this request":             {plantedToken, EndSession},
		"started and ended in this request": {"", func(ctx context.Context) { StartSession(ctx, 0); EndSession(ctx) }},
	} {
		serveRecorded(requestOf(c.token), func(_ http.ResponseWriter, r *http.Request) {
			c.act(r.Context())
			mustPanic(t, name, func() { RenewSession(r.Context(), time.Hour) }, "ui.RenewSession: the request has no session to renew")
		})
	}
}

// A first visit: one middleware starts a session, a later one renews what
// Session returns. It is served, and the page of no one is told the last one's
// tag, as for the sign-in alone; a page of another session is told nothing.
func TestRenewSessionStartedInTheRequest(t *testing.T) {
	setDev(t, false)
	renewing := acting(func(ctx context.Context) {
		if Session(ctx) != "" {
			RenewSession(ctx, time.Hour)
		}
	})
	withItemChain(t, procEndpoint.key, "uiVisitorTest.proc", swaps, renewing)
	for name, c := range map[string]struct{ sent, want string }{
		"a page of no one":       {"", "session"},
		"another session's page": {wantTag("another"), ""},
	} {
		rw := postRuntime(Assets(), callPath+"uiVisitorTest.proc", `["1"]`, arriving("", c.sent))
		if want := map[bool]int{true: http.StatusOK, false: http.StatusPreconditionFailed}[c.sent == ""]; rw.Code != want {
			t.Errorf("%s: %d %q, want %d", name, rw.Code, rw.Body, want)
		}
		wantNewTag(t, name, rw.Result().Header, c.want)
	}
}

// requestOf is a request of the session of token, "" for none.
func requestOf(token string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	if token != "" {
		withSession(token)(r)
	}
	return r
}
