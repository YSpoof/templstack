//go:build e2e

package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/examples/own_session/members"
)

// requestLog holds the requests of the browser and their answers, one line
// each, which a failed test prints.
type requestLog struct {
	mu    sync.Mutex
	lines []string
	lives []*liveWriter // the open live connections

	liveDown, partsDown atomic.Bool // the server answers no live connection, no shard
}

// down reports whether the server is to break the request r off unanswered,
// and logs one it does.
func (l *requestLog) down(r *http.Request) bool {
	live, part := r.URL.Path == "/_templstack/live", strings.HasPrefix(r.URL.Path, "/_templstack/shard/")
	if !(live && l.liveDown.Load() || part && l.partsDown.Load()) {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf("BROKEN %s from=%q", r.URL.Path, r.Referer()))
	return true
}

// await waits for a line since the first from that holds every one of parts.
func (l *requestLog) await(t *testing.T, from int, parts ...string) {
	t.Helper()
	for start := time.Now(); time.Since(start) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
		for _, line := range l.all()[from:] {
			if !slices.ContainsFunc(parts, func(part string) bool { return !strings.Contains(line, part) }) {
				return
			}
		}
	}
	t.Fatalf("waited 10 s for a request with %q", parts)
}

// renewLives ends every open live connection as the server does at its
// maximum age, 10 minutes: with the frame that asks for a new one.
func (l *requestLog) renewLives() {
	l.mu.Lock()
	lives := slices.Clone(l.lives)
	l.mu.Unlock()
	for _, w := range lives {
		w.renew()
	}
}

// liveWriter is the writer of a live connection, whose last frame may come
// from the test.
type liveWriter struct {
	http.ResponseWriter
	end   context.CancelFunc
	mu    sync.Mutex // the handler's writes, and renew's
	ended bool
}

func (w *liveWriter) Write(b []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ended {
		return len(b), nil
	}
	return w.ResponseWriter.Write(b)
}

func (w *liveWriter) FlushError() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.ended {
		return nil
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *liveWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// renew writes the frame and ends the connection's handler. After a
// connection that ended already it does nothing.
func (w *liveWriter) renew() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.ended {
		w.ended = true
		w.ResponseWriter.Write([]byte(`["reconnect"]` + "\n"))
		http.NewResponseController(w.ResponseWriter).Flush()
		w.end()
	}
}

// all returns the lines so far.
func (l *requestLog) all() []string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]string(nil), l.lines...)
}

// pages returns the pages asked for since the first from lines, as
// "GET /path?query STATUS".
func (l *requestLog) pages(from int) []string {
	var pages []string
	for _, line := range l.all()[from:] {
		if strings.HasPrefix(line, "GET ") && !strings.HasPrefix(line, "GET /_templstack/") {
			pages = append(pages, strings.Join(strings.Fields(line)[:3], " "))
		}
	}
	return pages
}

// loggedWriter logs the answer to r as its status is written.
type loggedWriter struct {
	http.ResponseWriter
	log     *requestLog
	r       *http.Request
	written bool
}

func (w *loggedWriter) WriteHeader(status int) {
	if !w.written && status >= 200 {
		w.written = true
		sent := "-"
		if _, err := w.r.Cookie("sid"); err == nil {
			sent = "sid"
		}
		h := w.Header()
		w.log.mu.Lock()
		w.log.lines = append(w.log.lines, fmt.Sprintf("%s %s %d sent=%s navigate=%q session=%q live=%q to=%q from=%q", w.r.Method, w.r.URL.RequestURI(), status, sent,
			w.r.Header.Get("X-Templstack-Navigate"), h.Get("X-Templstack-Session"), h.Get("X-Templstack-Live"), h.Get("Location")+h.Get("X-Templstack-Redirect"), w.r.Referer()))
		w.log.mu.Unlock()
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *loggedWriter) Write(b []byte) (int, error) {
	if !w.written {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *loggedWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// serve serves the application and logs its requests.
func serve(t *testing.T) (*httptest.Server, *requestLog) {
	t.Helper()
	log := &requestLog{}
	app := App()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if log.down(r) {
			panic(http.ErrAbortHandler) // the browser gets no answer
		}
		logged := &loggedWriter{ResponseWriter: w, log: log, r: r}
		if r.URL.Path != "/_templstack/live" {
			app.ServeHTTP(logged, r)
			return
		}
		ctx, cancel := context.WithCancel(r.Context())
		live := &liveWriter{ResponseWriter: logged, end: cancel}
		log.mu.Lock()
		log.lives = append(log.lives, live)
		log.mu.Unlock()
		defer func() {
			cancel()
			live.mu.Lock()
			live.ended = true
			live.mu.Unlock()
			log.mu.Lock()
			log.lives = slices.DeleteFunc(log.lives, func(w *liveWriter) bool { return w == live })
			log.mu.Unlock()
		}()
		app.ServeHTTP(live, r.WithContext(ctx))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() {
		if t.Failed() {
			t.Log("requests:\n" + strings.Join(log.all(), "\n"))
		}
	})
	return srv, log
}

const (
	connected = `document.documentElement.dataset.templstackLive === "open"`
	// told is a page marked as one whose session is gone.
	told = `document.documentElement.dataset.templstackSession === "gone"`
)

// shows is the condition of a page whose inbox is that of account.
func shows(account string) string {
	return `document.querySelector(".messages").textContent.startsWith(` + quote(account+": ") + `)`
}

// twoWindows opens two windows of one browser at path, signed in as ann in
// the first. The second, opened last, has heard no news: it knows its
// page's visitor, whose session both have.
func twoWindows(t *testing.T, url, path string) (one, two *tab) {
	t.Helper()
	browser := startChrome(t)
	one = browser.open(url+"/login", true)
	one.click(".ann")
	one.waitFor(shows("ann") + " && " + connected)
	two = browser.open(url+path, true)
	two.waitFor(shows("ann") + " && " + connected)
	// Lost when another document loads.
	two.evaluate(`window.untouched = true`)
	return one, two
}

// closeOther closes w, one of two windows, and waits until the server has
// seen its connection end: closing a window takes a moment, in which it would
// still act.
func (w *tab) closeOther(log *requestLog) {
	w.t.Helper()
	w.close()
	for start := time.Now(); ; time.Sleep(10 * time.Millisecond) {
		log.mu.Lock()
		open := len(log.lives)
		log.mu.Unlock()
		if open == 1 {
			return
		}
		if time.Since(start) > 10*time.Second {
			w.t.Fatalf("%d live connections 10 s after a window closed, want the other's", open)
		}
	}
}

// lastWindow is the second of twoWindows, at /?from=mail, once the first is
// closed.
func lastWindow(t *testing.T, url string, log *requestLog) *tab {
	t.Helper()
	one, two := twoWindows(t, url, "/?from=mail")
	one.closeOther(log)
	return two
}

// stays fails the test when w leaves its document, its address or ann's
// inbox within a second and a half.
func (w *tab) stays(address string) {
	w.t.Helper()
	time.Sleep(1500 * time.Millisecond)
	if got := w.evaluate(`[window.untouched === true, location.href, ` + shows("ann") + `].join(" ")`); got != quote("true "+address+" true") {
		w.t.Errorf("the untouched window: %s, want it still at %s with ann's inbox", got, address)
	}
}

// leadsToLogin waits until w, at /?from=mail, shows the login by a refresh of
// its own, and fails the test unless it did so once, with the page to return
// to; from is the first line of log to count.
func (w *tab) leadsToLogin(log *requestLog, from int) {
	w.t.Helper()
	w.waitFor(`location.pathname === "/login" && document.documentElement.dataset.templstack === "ready"`)
	time.Sleep(1500 * time.Millisecond) // a second navigation would come now
	if got := w.evaluate(`location.pathname + location.search`); got != quote("/login?next=%2F%3Ffrom%3Dmail") {
		w.t.Errorf("at %s", got)
	}
	if got := w.evaluate(told); got != "false" {
		w.t.Error("the login is marked as a page whose session is gone")
	}
	asked, shown := 0, 0
	for _, page := range log.pages(from) {
		switch page {
		case "GET /?from=mail 204":
			asked++
		case "GET /login?next=%2F%3Ffrom%3Dmail 200":
			shown++
		default:
			w.t.Errorf("a page asked for: %s", page)
		}
	}
	if asked != 1 || shown != 1 {
		w.t.Errorf("the page fetched itself %d times and the login came %d times, want once each", asked, shown)
	}
}

// TestSignOutMarksTheOtherWindow: a sign-out by the plain form in one window
// marks the other, which nobody touches, and does not navigate it: the
// guard says gone without a refresh, as the browser sends no session. A
// sign-in in the first takes the mark away.
func TestSignOutMarksTheOtherWindow(t *testing.T) {
	srv, log := serve(t)
	one, two := twoWindows(t, srv.URL, "/")
	from := len(log.all())
	one.click(".switch")
	one.waitFor(`location.pathname === "/login" && document.documentElement.dataset.templstack === "ready"`)
	two.waitFor(told + ` && getComputedStyle(document.querySelector(".gone")).display === "block"`)
	two.stays(srv.URL + "/")
	if got := log.pages(from); len(got) != 1 || got[0] != "GET /login 200" {
		t.Errorf("pages asked for after the sign-out: %q, want the first window's /login alone", got)
	}
	one.click(".ann")
	two.waitFor(`!(` + told + `) && ` + connected)
	two.stays(srv.URL + "/")
}

// TestSignInShowsInTheOtherWindow: a sign-in as another account in one
// window, by the plain form, shows that account's inbox in the other, which
// nobody touches and which stays at its page.
func TestSignInShowsInTheOtherWindow(t *testing.T) {
	srv, log := serve(t)
	one, two := twoWindows(t, srv.URL, "/")
	one.call("Page.navigate", map[string]any{"url": srv.URL + "/login"})
	one.waitFor(`location.pathname === "/login" && document.documentElement.dataset.templstack === "ready"`)
	from := len(log.all())
	one.click(".bob")
	one.waitFor(shows("bob"))
	two.waitFor(shows("bob"))
	if got := two.evaluate(`[window.untouched === true, location.href, ` + told + `].join(" ")`); got != quote("true "+srv.URL+"/ false") {
		t.Errorf("the untouched window: %s", got)
	}
	if got := log.pages(from); len(got) != 1 || got[0] != "GET / 200" {
		t.Errorf("pages asked for after the sign-in: %q, want the first window's inbox alone", got)
	}
	if got := one.evaluate(`document.cookie`); got != `""` {
		t.Errorf("the mark of the change is still there: %s", got)
	}
}

// TestForgottenSessionLeadsToTheLogin: the program forgets its sessions and
// cuts its connections, as a restart does. The page connects again after the
// loss, still sending its session, and the guard's word makes it fetch
// itself: one navigation to the login, with the page to return to.
func TestForgottenSessionLeadsToTheLogin(t *testing.T) {
	srv, log := serve(t)
	two := lastWindow(t, srv.URL, log)
	members.Forget()
	from := len(log.all())
	srv.CloseClientConnections()
	two.leadsToLogin(log, from)
	two.click(".ann")
	two.waitFor(`location.pathname + location.search === "/?from=mail" && ` + shows("ann"))
}

// TestForgottenSessionAfterAnotherWindow: the window that signed in by the
// plain form, whose first page took the mark of the change, hears another
// window open a page of the same session. It asks its inbox again for that,
// which counts as no news of another session: after a restart it goes to the
// login by its own refresh, once, with the page to return to.
func TestForgottenSessionAfterAnotherWindow(t *testing.T) {
	srv, log := serve(t)
	browser := startChrome(t)
	one := browser.open(srv.URL+"/?from=mail", true)
	one.click(".ann")
	one.waitFor(`location.pathname + location.search === "/?from=mail" && ` + shows("ann") + " && " + connected)
	if got := one.evaluate(`document.cookie`); got != `""` {
		t.Fatalf("the first page left the mark: %s", got)
	}
	// Opened after the runtime's channel, so it hears each message after it.
	one.evaluate(`(() => {
		window.heard = [];
		new BroadcastChannel("templstack:session").addEventListener("message", ({ data }) => heard.push(data[2].tag));
	})()`)
	from := len(log.all())
	other := browser.open(srv.URL+"/", true)
	other.waitFor(shows("ann") + " && " + connected)
	one.waitFor(`heard.length > 0`)
	if got := one.evaluate(`heard.length === 1 && heard[0] === document.querySelector("script[data-templstack-visitor]").dataset.templstackVisitor`); got != "true" {
		t.Fatalf("the first window heard %s, want its own page's tag alone", one.evaluate(`heard`))
	}
	log.await(t, from, "POST /_templstack/live 200", "/?from=mail")
	log.await(t, from, "POST /_templstack/shard/ownSession.inbox 200", "/?from=mail")
	one.waitFor(connected)
	other.closeOther(log)
	members.Forget()
	from = len(log.all())
	srv.CloseClientConnections()
	one.leadsToLogin(log, from)
}

// TestForgottenSessionAtARenewal: the sessions are forgotten while the
// connections stay, and the page notices as the server renews its
// connection, which a sign-out in another window looks like: the page is
// marked and stays, until the visitor acts.
func TestForgottenSessionAtARenewal(t *testing.T) {
	srv, log := serve(t)
	two := lastWindow(t, srv.URL, log)
	members.Forget()
	from := len(log.all())
	log.renewLives()
	two.waitFor(told)
	two.stays(srv.URL + "/?from=mail")
	if got := log.pages(from); len(got) != 0 {
		t.Errorf("pages asked for after the renewal: %q, want none", got)
	}
	if got := log.all()[from:]; len(got) != 1 || !strings.Contains(got[0], `/_templstack/live 200 sent=sid`) || !strings.Contains(got[0], `session="gone refresh"`) {
		t.Errorf("requests after the renewal: %q, want the new connection alone, told gone refresh", got)
	}
	// The visitor's act: the guard's 401 to the procedure asks for a refresh.
	two.click(".send")
	two.leadsToLogin(log, from)
}

// lose cuts the live connections and breaks new ones off, and the shards'
// requests, until two, at /?from=mail, has asked for its inbox on its own: a
// page does so when its first attempt after a loss fails, and again for about
// three seconds. The requests from here on are the lines from the one it
// returns.
func lose(t *testing.T, srv *httptest.Server, log *requestLog) int {
	t.Helper()
	log.liveDown.Store(true)
	log.partsDown.Store(true)
	from := len(log.all())
	srv.CloseClientConnections()
	log.await(t, from, "BROKEN /_templstack/shard/", "/?from=mail")
	return from
}

// TestShardAsksAfterASignOut: the server is away as the visitor signs out in
// another window, and the untouched window's shard, which retries on its own,
// is the first to meet the guard. Its answer is no redirect: the window is
// marked and stays.
func TestShardAsksAfterASignOut(t *testing.T) {
	srv, log := serve(t)
	one, two := twoWindows(t, srv.URL, "/?from=mail")
	from := lose(t, srv, log)
	one.click(".signOut")
	one.waitFor(`location.pathname === "/signedout"`)
	log.partsDown.Store(false)
	log.await(t, from, "POST /_templstack/shard/ownSession.inbox 401 sent=-", `session="gone"`, "/?from=mail")
	two.waitFor(told)
	two.stays(srv.URL + "/?from=mail")
	if got := log.pages(from); len(got) != 1 || got[0] != "GET /signedout 200" {
		t.Errorf("pages asked for after the sign-out: %q, want /signedout alone", got)
	}
}

// TestForgottenSessionFoundByAShard: after a restart the shard's own retry
// meets the guard before the live connection does. The page still goes to
// the login by its own refresh, once, with the page to return to.
func TestForgottenSessionFoundByAShard(t *testing.T) {
	srv, log := serve(t)
	two := lastWindow(t, srv.URL, log)
	members.Forget()
	from := lose(t, srv, log)
	log.partsDown.Store(false)
	log.await(t, from, "POST /_templstack/shard/ownSession.inbox 401 sent=sid", `session="gone refresh"`)
	two.leadsToLogin(log, from)
}

// TestSignOutOnAPageWithoutTheRuntime: the sign-out lands on /signedout,
// which has no runtime; its script (ui.SessionNewsScript) takes the mark and
// tells the other window.
func TestSignOutOnAPageWithoutTheRuntime(t *testing.T) {
	srv, log := serve(t)
	one, two := twoWindows(t, srv.URL, "/")
	from := len(log.all())
	one.click(".signOut")
	one.waitFor(`location.pathname === "/signedout" && document.readyState === "complete"`)
	two.waitFor(told)
	two.stays(srv.URL + "/")
	if got := one.evaluate(`JSON.stringify([document.documentElement.dataset.templstack ?? null, document.cookie])`); got != quote(`[null,""]`) {
		t.Errorf("the page without the runtime: runtime and cookies %s", got)
	}
	if got := log.pages(from); len(got) != 1 || got[0] != "GET /signedout 200" {
		t.Errorf("pages asked for after the sign-out: %q, want /signedout alone", got)
	}
}
