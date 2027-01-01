package ui

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// Cookies. Every entry of the framework installs the request record
// (render.Request) in the request's context and wraps the response writer,
// which adds the cookies set so far as Set-Cookie when the answer's header
// is written. An answer with a 5xx status carries none of them: a failure
// sends no half-done change of the visitor's state; but for a deletion of
// the session's cookie and those a kept function of OncePerRequest set,
// which no later request sets again.

const (
	// hostPrefix starts the name of every cookie that is not plain
	// (install): the browser accepts such a cookie only with Secure,
	// Path=/ and no Domain, from a secure page, so a subdomain or a plain
	// http page cannot plant or overwrite it.
	hostPrefix = "__Host-"
	// maxCookieSize bounds a cookie's name, prefix included, and encoded
	// value together: a browser drops a cookie of name and value over
	// 4096 bytes without a word.
	maxCookieSize = 4000
)

func init() { link.Install = install }

// install returns rw and r with the request record, creating it when r
// carries none: a framework entry inside another keeps the outer one's,
// so a request has one record. The record holds the form of the request's
// cookies: plain in development mode and on a request without TLS that
// PlainHTTP let through, else with the __Host- prefix and Secure. The
// context r arrived with is kept beside it (clientGone).
func install(rw http.ResponseWriter, r *http.Request) (http.ResponseWriter, *http.Request) {
	if render.RequestFrom(r.Context()) != nil {
		return rw, r
	}
	plain := plainPage(r)
	rec := render.NewRequest(r, wireName(plain, sessionCookie), plain)
	ctx := context.WithValue(render.WithRequest(r.Context(), rec), arrivedKey{}, r.Context())
	return &cookieWriter{ResponseWriter: rw, rec: rec, arrived: r}, r.WithContext(ctx)
}

// plainPage reports whether r comes from a plain HTTP page: in development
// mode, or without TLS through ui.PlainHTTP. A request without TLS
// otherwise comes through a proxy that ended it: an https page.
func plainPage(r *http.Request) bool { return render.Dev || r.TLS == nil && plainDeclared(r.Context()) }

// dropCookies, deferred with its result called, drops the cookies set
// after the call when *err is set in the end: a render that failed sends
// none of its own.
func dropCookies(r *http.Request, err *error) func() {
	rec := render.RequestFrom(r.Context())
	if rec == nil {
		return func() {}
	}
	saved := rec.Cookies()
	return func() {
		if *err != nil {
			rec.Reset(saved)
		}
	}
}

// sessionCache sets Cache-Control: private, no-store on the header of a
// page whose request read the session or got a flash (Flashed), whatever
// was set before: no shared cache may keep a page of a session or of one
// visitor's flash, and no browser cache or back-forward cache a signed-in
// page for after a sign-out.
func sessionCache(h http.Header, r *http.Request) {
	rec := render.RequestFrom(r.Context())
	if rec != nil && rec.SessionRead() {
		h.Set("Cache-Control", "private, no-store")
	}
}

// cookieWriter adds the record's cookies to the answer's header when it is
// written.
type cookieWriter struct {
	http.ResponseWriter
	rec     *render.Request
	arrived *http.Request // the request as it arrived
	told    bool          // tellVisitor ran: once, for the header sent
}

// send adds the cookies to the header written with status, the flash as
// sendFlash chooses, and, for a request that read the session or a flash,
// Cache-Control: private, no-store when the answer sets none: an
// endpoint's or a middleware's answer of a session is no more for a shared
// cache than a page is (sessionCache). The framework's own answer to a
// failure is never stored (markFailure); its status tells it from what a
// middleware answered with success in its place. An answer that changed the
// visitor of its own page tells it the new tag (tellVisitor). An
// informational status (1xx) is not the answer and sends none yet.
func (w *cookieWriter) send(status int) {
	if status < 200 {
		return
	}
	if h := w.Header(); w.rec.SessionRead() && h.Get("Cache-Control") == "" {
		h.Set("Cache-Control", "private, no-store")
	}
	cookies, flash := w.rec.Write(status < 500)
	for _, c := range cookies {
		if c.Name == newsCookie { // cx.SessionChanged
			tellChanged(w, w.arrived, true)
			continue
		}
		w.Header().Add("Set-Cookie", c.String())
	}
	if sessionChanged(w.rec, cookies) {
		w.Header().Set(liveSessionHeader, "reconnect")
		// The other connections of the session the request carried; a
		// connection's own checks end none (design decision 3 of
		// add-server-events).
		if w.rec.Path() != livePath {
			hub.sessionEnded(incomingSession(w.rec))
		}
	}
	if !w.told {
		w.told = true
		tellVisitor(w.Header(), w.arrived, w.rec, status)
	}
	sendFlash(w.Header(), status, flash, w.rec.PlainCookies())
	if status >= 400 && failureOf(w.rec).Load() {
		neverStore(w.Header())
	}
}

// liveSessionHeader, "reconnect" on an answer that started a session or
// ended one, or that SessionChanged named for an application's own
// session, tells the page to make its live connection again: the server
// keeps the audience (Audience) a connection started with. The other
// connections of the session the request carried, in this process, are
// told ["reconnect"].
const liveSessionHeader = "X-Templstack-Live"

// sessionChanged reports whether cookies, those sent with an answer of
// rec, start a session or end one the request carried.
func sessionChanged(rec *render.Request, cookies []*http.Cookie) bool {
	wire := wireName(rec.PlainCookies(), sessionCookie)
	for _, c := range cookies {
		if c.Name == wire {
			_, carried := rec.Incoming(wire)
			return c.MaxAge >= 0 || carried
		}
	}
	return false
}

func (w *cookieWriter) WriteHeader(status int) {
	w.send(status)
	w.ResponseWriter.WriteHeader(status)
}

func (w *cookieWriter) Write(b []byte) (int, error) {
	w.send(http.StatusOK)
	return w.ResponseWriter.Write(b)
}

// FlushError writes the header, with the cookies, when it is not written
// yet, and flushes the writer underneath; http.ResponseController calls
// it.
func (w *cookieWriter) FlushError() error {
	w.send(http.StatusOK)
	return http.NewResponseController(w.ResponseWriter).Flush()
}

// Flush is FlushError for code that asserts http.Flusher.
func (w *cookieWriter) Flush() { _ = w.FlushError() }

// Hijack hands the connection over, as a WebSocket upgrade asks, through
// the writer underneath. The answer is then the handler's own: no cookie is
// sent, and a later SetCookie panics instead of being lost.
func (w *cookieWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	conn, buf, err := http.NewResponseController(w.ResponseWriter).Hijack()
	if err == nil {
		w.rec.Write(false)
	}
	return conn, buf, err
}

// Unwrap returns the writer underneath, for http.ResponseController.
func (w *cookieWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// record returns the request record in ctx, and panics with a message that
// names caller when there is none.
func record(ctx context.Context, caller string) *render.Request {
	rec := render.RequestFrom(ctx)
	if rec == nil {
		panic(caller + ": the context belongs to no request the framework serves; " +
			"pass the ctx of a component, the *ui.Cx of a procedure or form, or the request context of a handler behind a generated route handler, ui.Page or ui.Assets")
	}
	return rec
}

// wireName returns the name a cookie has in the browser: name for plain
// cookies, else with the __Host- prefix.
func wireName(plain bool, name string) string {
	if plain {
		return name
	}
	return hostPrefix + name
}

// Cookie returns the value of the request's cookie name, as SetCookie set
// it, or "" when the request carries none or its value does not decode. A
// cookie set earlier in the same request is read instead, "" when it was
// deleted. The cookie read has the name SetCookie writes for the request,
// __Host-name or name. A cookie of the other name is never read, so one of
// development mode or of plain HTTP never passes for a secure one. ctx is
// the ctx of a component, the *ui.Cx of a procedure or form, or the
// request context of a handler the framework serves; with another it
// panics. It panics for the names SetCookie refuses, the session's among
// them: its token is read only through Session.
func Cookie(ctx context.Context, name string) string {
	rec := record(ctx, "ui.Cookie")
	checkCookieName("ui.Cookie", name)
	wire := wireName(rec.PlainCookies(), name)
	raw, _ := rec.Incoming(wire)
	if c := rec.Lookup(wire); c != nil { // set in this request
		if c.MaxAge < 0 {
			return ""
		}
		raw = c.Value
	}
	value, _ := decodeCookie(raw)
	return value
}

// decodeCookie decodes a value SetCookie wrote (url.QueryEscape). Anything
// else, a value another encoding gives too or one that is not UTF-8, reads
// as none.
func decodeCookie(raw string) (string, bool) {
	value, err := url.QueryUnescape(raw)
	if err != nil || !utf8.ValidString(value) || url.QueryEscape(value) != raw {
		return "", false
	}
	return value, true
}

// SetCookie sets the cookie name to value on the answer of the request ctx
// belongs to: a page, a redirect, a procedure's result, a shard's content,
// a form's answer or an endpoint's own. The last value set for a name in a
// request is sent, once. maxAge 0 makes a cookie that ends with the
// browser session, a negative maxAge deletes the cookie, a positive one
// keeps it that long, rounded up to whole seconds, at most 400 days (the
// browsers' own cap).
//
// The flags are not options: Path=/, HttpOnly, SameSite=Lax and no
// Domain. Outside development mode (TEMPLSTACK_DEV=1) the cookie is also
// Secure and named __Host-name, which a browser takes only from a secure
// page. A request without TLS behind PlainHTTP is the exception: its
// cookie is plain, as in development mode. value is any text; it is
// percent-encoded. A cookie set during a page render that fails, or on an
// answer with a 5xx status, is not sent, unless a kept fn of
// OncePerRequest set it.
//
// SetCookie panics, naming the cookie, for a name that is not an HTTP
// token, that starts with __Host- or __Secure- in any case, or that is
// reserved (session, flash, templstack-news), for a name (with the prefix
// of the mode) and encoded value over 4000 bytes together, when the
// answer's header is already written, and in a resource's function, which
// only reads. ctx is as for Cookie.
func SetCookie(ctx context.Context, name, value string, maxAge time.Duration) {
	rec := writeRecord(ctx, "ui.SetCookie")
	checkCookieName("ui.SetCookie", name)
	wire, encoded := wireName(rec.PlainCookies(), name), url.QueryEscape(value)
	if size := len(wire) + len(encoded); size > maxCookieSize {
		panic(fmt.Sprintf("ui.SetCookie: cookie %q is %d bytes as written (%s=...), over %d", name, size, wire, maxCookieSize))
	}
	setCookie(rec, "ui.SetCookie", wire, encoded, maxAge)
}

// checkCookieName panics, naming caller, for a name Cookie and SetCookie
// refuse: not an HTTP token, a prefix the framework adds by mode, the
// session's, whose token only Session reads, the flash's, which only Flash
// and Flashed use, or the news mark's, which only SessionChanged sets.
func checkCookieName(caller, name string) {
	if problem := cookieNameProblem(name); problem != "" {
		panic(caller + ": " + problem)
	}
	switch name {
	case sessionCookie:
		panic(fmt.Sprintf("%s: the cookie name %q is reserved for the session: use ui.StartSession, ui.Session and ui.EndSession", caller, name))
	case flashCookie:
		panic(fmt.Sprintf("%s: the cookie name %q is reserved for flash messages: use ui.Flash and ui.Flashed", caller, name))
	case newsCookie:
		panic(fmt.Sprintf("%s: the cookie name %q is reserved for the news of a session change: use ui.SessionChanged", caller, name))
	}
}

// cookieNameProblem says why name is no cookie name of the application's
// whatever the mode, "" when it is one: not an HTTP token, or a prefix the
// framework adds by mode.
func cookieNameProblem(name string) string {
	lower := strings.ToLower(name)
	if strings.HasPrefix(lower, "__host-") || strings.HasPrefix(lower, "__secure-") {
		return fmt.Sprintf("the cookie name %q starts with a prefix the framework adds by mode", name)
	}
	if !httpToken(name) {
		return fmt.Sprintf("the cookie name %q is not an HTTP token", name)
	}
	return ""
}

// httpToken reports whether s is an HTTP token (RFC 9110), as a cookie's
// name and a header's are: one or more letters, digits and
// !#$%&'*+-.^_`|~.
func httpToken(s string) bool {
	return s != "" && strings.Trim(s, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!#$%&'*+-.^_`|~") == ""
}

// setCookie records the cookie wire with the framework's flags. caller
// names the function in the panic of a header already written.
func setCookie(rec *render.Request, caller, wire, encoded string, maxAge time.Duration) {
	if !rec.Set(newCookie(wire, encoded, maxAge)) {
		panic(caller + ": the answer's header is already written, so the cookie " + wire + " cannot be sent")
	}
}

// newCookie returns the cookie wire with the framework's flags, Secure when
// wire has the __Host- prefix, which needs it; a negative maxAge makes its
// deletion.
func newCookie(wire, encoded string, maxAge time.Duration) *http.Cookie {
	c := &http.Cookie{Name: wire, Value: encoded, Path: "/", HttpOnly: true, Secure: strings.HasPrefix(wire, hostPrefix), SameSite: http.SameSiteLaxMode}
	switch {
	case maxAge < 0:
		c.Value, c.MaxAge = "", -1
	case maxAge > 0:
		c.MaxAge = maxAgeSeconds(maxAge)
	}
	return c
}

// maxCookieAge is the browsers' own cap of a cookie's life, 400 days.
const maxCookieAge = 400 * 24 * time.Hour

// maxAgeSeconds returns a positive maxAge in whole seconds, rounded up,
// at most maxCookieAge, without overflow.
func maxAgeSeconds(maxAge time.Duration) int {
	if maxAge >= maxCookieAge {
		return int(maxCookieAge / time.Second)
	}
	seconds := maxAge / time.Second
	if maxAge%time.Second != 0 {
		seconds++
	}
	return int(seconds)
}

// Cx is a context.Context: that of the request, so ui.Session(cx) and
// ui.SetCookie(cx, ...) work in a procedure or a form's function.

// Deadline is the request context's.
func (cx *Cx) Deadline() (time.Time, bool) { return cx.ctx.Deadline() }

// Done is the request context's.
func (cx *Cx) Done() <-chan struct{} { return cx.ctx.Done() }

// Err is the request context's.
func (cx *Cx) Err() error { return cx.ctx.Err() }

// Value is the request context's.
func (cx *Cx) Value(key any) any { return cx.ctx.Value(key) }
