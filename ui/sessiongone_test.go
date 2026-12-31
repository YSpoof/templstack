package ui

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// refusing returns a middleware that refuses every request: say first, nil
// for nothing, then answer.
func refusing(say func(w http.ResponseWriter), answer http.HandlerFunc) func(http.Handler) http.Handler {
	return func(http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if say != nil {
				say(w)
			}
			answer(w, r)
		})
	}
}

// What a guard of these tests says, and how it answers.
func sayGone(w http.ResponseWriter)    { SessionGone(w, false) }
func sayRefresh(w http.ResponseWriter) { SessionGone(w, true) }

func answer401(w http.ResponseWriter, _ *http.Request) {
	http.Error(w, "sign in", http.StatusUnauthorized)
}

func answer303(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

// wantGone checks the values of the header of an answer, "" for none.
func wantGone(t *testing.T, what string, h http.Header, want string) {
	t.Helper()
	var values []string
	if want != "" {
		values = []string{want}
	}
	if got := h.Values(sessionGoneHeader); !slices.Equal(got, values) {
		t.Errorf("%s: %s %q, want %q", what, sessionGoneHeader, got, values)
	}
}

// SessionGone sets its one header and writes nothing.
func TestSessionGoneHeader(t *testing.T) {
	for refresh, want := range map[bool]string{false: "gone", true: "gone refresh"} {
		rw := httptest.NewRecorder()
		SessionGone(rw, refresh)
		if got := rw.Header(); !maps.EqualFunc(got, http.Header{"X-Templstack-Session": {want}}, slices.Equal) {
			t.Errorf("refresh %v: header %v", refresh, got)
		}
		if rw.Body.Len() != 0 || rw.Result().StatusCode != http.StatusOK {
			t.Errorf("refresh %v: an answer was written", refresh)
		}
	}
}

// The live connection's answer carries what the guards of its refused live
// shards said, and of nothing else.
func TestSessionGoneLiveConnect(t *testing.T) {
	setDev(t, false)
	type guard struct {
		kind, name string
		mw         func(http.Handler) http.Handler
	}
	shard := func(name string, mw func(http.Handler) http.Handler) guard {
		return guard{shardEndpoint.key, name, mw}
	}
	const guarded, second = "uiLiveTest.guarded", "uiLiveTest.session"
	one := liveBody(guarded)
	both := liveBody(guarded, second)
	for _, c := range []struct {
		name   string
		guards []guard
		body   string
		open   string
		want   string
	}{
		{"401", []guard{shard(guarded, refusing(sayGone, answer401))}, one, `[]`, "gone"},
		{"303", []guard{shard(guarded, refusing(sayGone, answer303))}, one, `[]`, "gone"},
		{"refresh", []guard{shard(guarded, refusing(sayRefresh, answer303))}, one, `[]`, "gone refresh"},
		{"refresh first of two", []guard{shard(guarded, refusing(sayRefresh, answer401)), shard(second, refusing(sayGone, answer401))}, both, `[]`, "gone refresh"},
		{"refresh second of two", []guard{shard(guarded, refusing(sayGone, answer401)), shard(second, refusing(sayRefresh, answer401))}, both, `[]`, "gone refresh"},
		{"beside a kept shard", []guard{shard(guarded, refusing(sayGone, answer401))}, liveBody(guarded, "uiLiveTest.public"), `["uiLiveTest.public"]`, "gone"},
		{"nothing written", []guard{shard(guarded, refusing(sayRefresh, func(http.ResponseWriter, *http.Request) {}))}, one, `[]`, "gone refresh"},
		{"not said", []guard{shard(guarded, refusing(nil, answer401))}, one, `[]`, ""},
		{"handed on", []guard{shard(guarded, func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				SessionGone(w, true)
				next.ServeHTTP(w, r)
			})
		})}, one, `["uiLiveTest.guarded"]`, ""},
		{"another value", []guard{shard(guarded, refusing(func(w http.ResponseWriter) { w.Header().Set(sessionGoneHeader, "other") }, answer401))}, one, `[]`, ""},
		{"panic", []guard{shard(guarded, refusing(sayRefresh, func(http.ResponseWriter, *http.Request) { panic("middleware broke") }))}, one, `[]`, ""},
		{"500", []guard{shard(guarded, refusing(sayRefresh, func(w http.ResponseWriter, _ *http.Request) { http.Error(w, "store", http.StatusInternalServerError) }))}, one, `[]`, ""},
		{"event", []guard{{eventKey, "uiEventTest:guarded", refusing(sayRefresh, answer401)}}, eventBody("uiEventTest:guarded"), `[]`, ""},
		{"resource", []guard{{resourceEndpoint.key, "uiRunsTest.live", refusing(sayRefresh, answer401)}}, cookieConnBody(nil, []string{"uiRunsTest.live"}), `[]`, ""},
		{"unknown name", nil, liveBody("x.unknown"), `[]`, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			captureCallLog(t) // the panic's
			for _, g := range c.guards {
				withItemChain(t, g.kind, g.name, g.mw)
			}
			conn := connect(t, liveServer(t), c.body, nil)
			if line := conn.next(t, 5*time.Second); conn.res.StatusCode != http.StatusOK || !strings.HasPrefix(line, `["open",`+c.open+`,[],`) {
				t.Errorf("status %d, open frame %s", conn.res.StatusCode, line)
			}
			wantGone(t, "live connection", conn.res.Header, c.want)
		})
	}
}

// A guard that says the session is gone and ends it too: the answer of the
// connect carries what it said, beside the cookie's deletion and the news
// of the changed session, with the open frame that keeps nothing. The
// connection's own checks are not another answer that ended its session.
func TestSessionGoneLiveConnectEndsSession(t *testing.T) {
	setDev(t, false)
	withChain(t, "uiLiveTest.guarded", refusing(sayRefresh, func(w http.ResponseWriter, r *http.Request) {
		EndSession(r.Context())
		answer303(w, r)
	}))
	conn := connect(t, liveServer(t), liveBody("uiLiveTest.guarded"), withSession(plantedToken))
	if line := conn.next(t, 5*time.Second); conn.res.StatusCode != http.StatusOK || !strings.HasPrefix(line, `["open",[],[],`) {
		t.Errorf("status %d, open frame %s", conn.res.StatusCode, line)
	}
	if line := conn.next(t, 5*time.Second); line != "" {
		t.Errorf("%q after the open frame", line)
	}
	wantGone(t, "live connection", conn.res.Header, "gone refresh")
	if got := conn.res.Header.Get(liveSessionHeader); got != "reconnect" {
		t.Errorf("%s %q, want reconnect", liveSessionHeader, got)
	}
	if !slices.ContainsFunc(conn.res.Cookies(), func(c *http.Cookie) bool { return c.Name == wireName(false, sessionCookie) && c.MaxAge < 0 }) {
		t.Errorf("Set-Cookie %q, want the session's deletion", conn.res.Header.Values("Set-Cookie"))
	}
}

// signInDuring returns a guard that says refresh and refuses; during its
// first run another answer replaces the session of token, as a sign-in or a
// sign-out in another tab does.
func signInDuring(t *testing.T, token string) func(http.Handler) http.Handler {
	var once sync.Once
	return refusing(sayRefresh, func(w http.ResponseWriter, r *http.Request) {
		once.Do(func() {
			if in := postCallTo(Assets(), "uiLiveTest.start", "[]", withSession(token)); in.Header().Get(liveSessionHeader) != "reconnect" {
				t.Errorf("the sign-in: %d %v", in.Code, in.Header())
			}
		})
		answer401(w, r)
	})
}

// A session another answer ended while the checks ran is no news of the
// session the browser has now: the answer says nothing, and the page, which
// connects again, is told then.
func TestSessionGoneLiveSessionReplaced(t *testing.T) {
	setDev(t, false)
	withChain(t, "uiLiveTest.guarded", signInDuring(t, plantedToken))
	server := liveServer(t)
	for _, want := range []string{"", "gone refresh"} {
		res, err := server.Client().Do(liveRequest(context.Background(), server.URL, liveBody("uiLiveTest.guarded"), withSession(plantedToken)))
		if err != nil {
			t.Fatal(err)
		}
		_, _ = io.Copy(io.Discard, res.Body)
		res.Body.Close()
		wantGone(t, "live connection", res.Header, want)
	}
}

// lateContext is a request's context that calls then once, at the first
// value read of it after the answer's header carries what the guards said:
// between the collection of what they said and the sending of the answer.
type lateContext struct {
	context.Context
	header http.Header
	then   func()
	done   bool
}

func (c *lateContext) Value(key any) any {
	if !c.done && c.header.Get(sessionGoneHeader) != "" {
		c.done = true
		c.then()
	}
	return c.Context.Value(key)
}

// serveEndedLate serves body with handler as a request of the session of
// token, which a sign-in in another tab replaces once the answer's header
// carries what the guards said, and returns the answer.
func serveEndedLate(t *testing.T, handler func(http.ResponseWriter, *http.Request, *http.CrossOriginProtection), path, body, token string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(requestHeader, "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	withSession(token)(r)
	rec := httptest.NewRecorder()
	rw, r := install(rec, r)
	late := &lateContext{Context: r.Context(), header: rec.Header(), then: func() {
		if in := postCallTo(Assets(), "uiLiveTest.start", "[]", withSession(token)); in.Header().Get(liveSessionHeader) != "reconnect" {
			t.Errorf("the sign-in: %d %v", in.Code, in.Header())
		}
	}}
	handler(rw, r.WithContext(late), http.NewCrossOriginProtection())
	if !late.done {
		t.Error("the header never carried what the guard said: the session was not replaced")
	}
	return rec
}

// A session another answer ends after the checks, when the answer's header
// already carries what the guards said, is no news either: the connection
// that ends without a frame, and the update refused because its connection
// ended, take it back.
func TestSessionGoneSessionReplacedLate(t *testing.T) {
	setDev(t, false)
	withChain(t, "uiLiveTest.guarded", refusing(sayRefresh, answer401))
	t.Run("connect", func(t *testing.T) {
		rec := serveEndedLate(t, serveLive, livePath, liveBody("uiLiveTest.guarded"), plantedToken)
		if rec.Code != http.StatusOK || rec.Body.Len() != 0 {
			t.Errorf("answer %d %q, want 200 without a frame", rec.Code, rec.Body)
		}
		wantGone(t, "live connection", rec.Result().Header, "")
	})
	t.Run("names", func(t *testing.T) {
		_, id := openRaw(t, liveServer(t), liveBody("uiLiveTest.public"), withSession(plantedToken))
		rec := serveEndedLate(t, serveNames, namesPath, namesBody(id, []string{"uiLiveTest.guarded"}), plantedToken)
		if rec.Code != http.StatusConflict {
			t.Errorf("update: %d, want 409", rec.Code)
		}
		wantGone(t, "update", rec.Result().Header, "")
	})
}

// The answer to an update of the connection's names carries it by the same
// rules: with the 204, and with the 409 of checks that ended the session
// themselves, whose next request carries none.
func TestSessionGoneLiveNames(t *testing.T) {
	setDev(t, false)
	ending := refusing(sayRefresh, func(w http.ResponseWriter, r *http.Request) {
		EndSession(r.Context())
		answer303(w, r)
	})
	for _, c := range []struct {
		name, kind, item string
		mw               func(http.Handler) http.Handler
		status           int
		want             string
	}{
		{"shard", shardEndpoint.key, "uiNamesTest.new", refusing(sayGone, answer401), http.StatusNoContent, "gone"},
		{"shard, refresh", shardEndpoint.key, "uiNamesTest.new", refusing(sayRefresh, answer303), http.StatusNoContent, "gone refresh"},
		{"shard, not said", shardEndpoint.key, "uiNamesTest.new", refusing(nil, answer401), http.StatusNoContent, ""},
		{"event", eventKey, "uiNamesTest:new", refusing(sayRefresh, answer401), http.StatusNoContent, ""},
		{"the guard ends the session", shardEndpoint.key, "uiNamesTest.new", ending, http.StatusConflict, "gone refresh"},
		{"another answer replaces the session", shardEndpoint.key, "uiNamesTest.new", signInDuring(t, plantedToken), http.StatusConflict, ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			withItemChain(t, c.kind, c.item, c.mw)
			server := liveServer(t)
			_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.both"}), withSession(plantedToken))
			res := postNames(t, server, namesBody(id, []string{"uiNamesTest.both", "uiNamesTest.new"}, "uiNamesTest:new"), withSession(plantedToken))
			if res.StatusCode != c.status {
				t.Errorf("update: %d, want %d", res.StatusCode, c.status)
			}
			wantGone(t, "update", res.Header, c.want)
		})
	}
}

// Every ordinary answer passes the guard's header as written: a shard's, a
// resource's and a procedure's, whatever the guard answers with, its
// redirect translated for the runtime included; without the call none
// carries it.
func TestSessionGoneEndpoints(t *testing.T) {
	setDev(t, false)
	answers := []struct {
		name   string
		answer http.HandlerFunc
		status int
	}{
		{"http.Error", answer401, http.StatusUnauthorized},
		{"303", answer303, http.StatusNoContent}, // the runtime's redirect answer
		{"ErrorPage", func(w http.ResponseWriter, r *http.Request) { ErrorPage(w, r, http.StatusUnauthorized) }, http.StatusUnauthorized},
		{"answerError", func(w http.ResponseWriter, r *http.Request) {
			answerError(w, r, "401 unauthorized", http.StatusUnauthorized)
		}, http.StatusUnauthorized},
	}
	for _, e := range []struct{ kind, name, path string }{
		{shardEndpoint.key, "uiLiveTest.guarded", shardPath},
		{resourceEndpoint.key, "uiRunsTest.live", resourcePath},
		{procEndpoint.key, "uiCallTest.none", callPath},
	} {
		for _, a := range answers {
			for want, say := range map[string]func(http.ResponseWriter){"": nil, "gone": sayGone, "gone refresh": sayRefresh} {
				t.Run(e.kind+" "+a.name+" "+want, func(t *testing.T) {
					withItemChain(t, e.kind, e.name, refusing(say, a.answer))
					rw := postRuntime(Assets(), e.path+e.name, "[]", nil)
					if rw.Code != a.status || a.status == http.StatusNoContent && rw.Header().Get(redirectHeader) != "/login" {
						t.Errorf("answer %d %v", rw.Code, rw.Header())
					}
					wantGone(t, "answer", rw.Header(), want)
				})
			}
		}
	}
}

// A guard that says the session is gone and returns without an answer: an
// ordinary request gets what net/http makes of it, an empty 200, with the
// header; the item does not run.
func TestSessionGoneNothingWritten(t *testing.T) {
	setDev(t, false)
	withChain(t, "uiLiveTest.guarded", refusing(sayGone, func(http.ResponseWriter, *http.Request) {}))
	rw := postRuntime(Assets(), shardPath+"uiLiveTest.guarded", "[]", nil)
	if rw.Code != http.StatusOK || rw.Body.Len() != 0 {
		t.Errorf("answer %d %q, want an empty 200", rw.Code, rw.Body)
	}
	wantGone(t, "answer", rw.Header(), "gone")
}

// A page's guard: the header stands on the error page, on a document's 303
// and on the redirect answer of a navigation in place.
func TestSessionGonePages(t *testing.T) {
	setDev(t, false)
	for _, c := range []struct {
		name     string
		answer   http.HandlerFunc
		navigate bool
		status   int
	}{
		{"error page", func(w http.ResponseWriter, r *http.Request) { ErrorPage(w, r, http.StatusUnauthorized) }, false, http.StatusUnauthorized},
		{"error page in place", func(w http.ResponseWriter, r *http.Request) { ErrorPage(w, r, http.StatusUnauthorized) }, true, http.StatusUnauthorized},
		{"303", answer303, false, http.StatusSeeOther},
		{"303 in place", answer303, true, http.StatusNoContent},
	} {
		for want, say := range map[string]func(http.ResponseWriter){"": nil, "gone refresh": sayRefresh} {
			m := &link.Middleware{Package: "example.com/gone", Own: []func(http.Handler) http.Handler{refusing(say, c.answer)}, ErrorPages: errPages("gone")}
			page := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				rw, r = install(rw, r)
				behind(m, Page(func(*http.Request) templ.Component { return text("<p>page</p>") })).ServeHTTP(rw, r)
			})
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			r.Header.Set("Accept", "text/html")
			if c.navigate {
				r.Header.Set(navigateHeader, "1")
			}
			rw := httptest.NewRecorder()
			page.ServeHTTP(rw, r)
			if rw.Code != c.status || c.status == http.StatusUnauthorized && !strings.Contains(rw.Body.String(), "gone error") {
				t.Errorf("%s: %d %v\n%s", c.name, rw.Code, rw.Header(), rw.Body)
			}
			wantGone(t, c.name, rw.Header(), want)
		}
	}
}
