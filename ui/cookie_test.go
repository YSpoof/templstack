package ui

import (
	"context"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

// serveRecorded serves r through install and h, as an entry of the
// framework does, and returns the answer.
func serveRecorded(r *http.Request, h http.HandlerFunc) *httptest.ResponseRecorder {
	rw := httptest.NewRecorder()
	w, r := install(rw, r)
	h(w, r)
	return rw
}

// localRequest is a request to localhost, which development mode serves.
func localRequest(method, target string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	r.Host = "localhost"
	return r
}

// setCookies returns the Set-Cookie values of an answer.
func setCookies(rw *httptest.ResponseRecorder) []string {
	return rw.Result().Header.Values("Set-Cookie")
}

func TestCookieFlags(t *testing.T) {
	for _, test := range []struct {
		dev    bool
		maxAge time.Duration
		want   string
	}{
		{false, 0, "__Host-theme=dark; Path=/; HttpOnly; Secure; SameSite=Lax"},
		{false, 365 * 24 * time.Hour, "__Host-theme=dark; Path=/; Max-Age=31536000; HttpOnly; Secure; SameSite=Lax"},
		{false, 1500 * time.Millisecond, "__Host-theme=dark; Path=/; Max-Age=2; HttpOnly; Secure; SameSite=Lax"},
		{false, -1, "__Host-theme=; Path=/; Max-Age=0; HttpOnly; Secure; SameSite=Lax"},
		// Capped at 400 days, the browsers' own cap, without overflow.
		{false, 400 * 24 * time.Hour, "__Host-theme=dark; Path=/; Max-Age=34560000; HttpOnly; Secure; SameSite=Lax"},
		{false, 401 * 24 * time.Hour, "__Host-theme=dark; Path=/; Max-Age=34560000; HttpOnly; Secure; SameSite=Lax"},
		{false, math.MaxInt64, "__Host-theme=dark; Path=/; Max-Age=34560000; HttpOnly; Secure; SameSite=Lax"},
		{false, math.MaxInt64 - 1, "__Host-theme=dark; Path=/; Max-Age=34560000; HttpOnly; Secure; SameSite=Lax"},
		{false, time.Nanosecond, "__Host-theme=dark; Path=/; Max-Age=1; HttpOnly; Secure; SameSite=Lax"},
		{true, 0, "theme=dark; Path=/; HttpOnly; SameSite=Lax"},
		{true, -time.Hour, "theme=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax"},
	} {
		setDev(t, test.dev)
		rw := serveRecorded(httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "theme", "dark", test.maxAge)
			_, _ = io.WriteString(w, "ok")
		})
		if got := setCookies(rw); !slices.Equal(got, []string{test.want}) {
			t.Errorf("dev %v, maxAge %v: Set-Cookie %q, want %q", test.dev, test.maxAge, got, test.want)
		}
	}
}

func TestCookieRead(t *testing.T) {
	for _, test := range []struct {
		dev          bool
		header, want string
	}{
		{false, "__Host-theme=dark", "dark"},
		{false, "theme=dark", ""}, // a development cookie is never read in production
		{true, "theme=dark", "dark"},
		{true, "__Host-theme=dark", ""},
		{false, "__Host-theme=a%3B+b%3D%C3%A9", "a; b=é"},
		{false, "__Host-theme=%zz", ""},   // does not decode
		{false, "__Host-theme=a%20b", ""}, // another encoding of a value
		{false, "__Host-theme=%FF", ""},   // not UTF-8
		{false, "", ""},
	} {
		setDev(t, test.dev)
		r := httptest.NewRequest("GET", "/", nil)
		if test.header != "" {
			r.Header.Set("Cookie", test.header)
		}
		got := "unset"
		serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) { got = Cookie(r.Context(), "theme") })
		if got != test.want {
			t.Errorf("dev %v, Cookie: %q: read %q, want %q", test.dev, test.header, got, test.want)
		}
	}
}

func TestCookieAnyText(t *testing.T) {
	setDev(t, false)
	var header string
	rw := serveRecorded(httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		SetCookie(r.Context(), "theme", "a; b=é", 0)
		w.WriteHeader(http.StatusOK)
	})
	header = setCookies(rw)[0]
	value, _ := strings.CutPrefix(strings.Split(header, ";")[0], "__Host-theme=")
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Cookie", "__Host-theme="+value)
	got := ""
	serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) { got = Cookie(r.Context(), "theme") })
	if got != "a; b=é" {
		t.Errorf("Set-Cookie %q read back as %q", header, got)
	}
}

func TestCookieReadBackInTheRequest(t *testing.T) {
	setDev(t, false)
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Cookie", "__Host-theme=light")
	var seen []string
	rw := serveRecorded(r, func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		seen = append(seen, Cookie(ctx, "theme"))
		SetCookie(ctx, "theme", "dark", 0)
		seen = append(seen, Cookie(ctx, "theme"))
		SetCookie(ctx, "theme", "blue", 0)
		seen = append(seen, Cookie(ctx, "theme"))
		SetCookie(ctx, "theme", "", -1)
		seen = append(seen, Cookie(ctx, "theme"))
		SetCookie(ctx, "theme", "red", time.Hour)
		w.WriteHeader(http.StatusOK)
	})
	if want := []string{"light", "dark", "blue", ""}; !slices.Equal(seen, want) {
		t.Errorf("read %q, want %q", seen, want)
	}
	// Once per name, the last value.
	if got := setCookies(rw); len(got) != 1 || !strings.HasPrefix(got[0], "__Host-theme=red;") {
		t.Errorf("Set-Cookie %q, want the last value only", got)
	}
}

func TestCookieRefused(t *testing.T) {
	setDev(t, false)
	for _, test := range []struct {
		name, value, want string
	}{
		{"session", "x", `"session" is reserved`},
		{"flash", "x", `"flash" is reserved for flash messages: use ui.Flash`},
		{"a b", "x", `"a b" is not an HTTP token`},
		{"", "x", `"" is not an HTTP token`},
		{"a;b", "x", `"a;b" is not an HTTP token`},
		{"é", "x", `"é" is not an HTTP token`},
		{"__Host-x", "x", `"__Host-x" starts with a prefix`},
		{"__secure-x", "x", `"__secure-x" starts with a prefix`},
		// Name, prefix and encoded value together, as written.
		{"big", strings.Repeat("a", 3991), `cookie "big" is 4001 bytes as written (__Host-big=...), over 4000`},
		{"big", strings.Repeat(";", 1331), `cookie "big" is 4003 bytes as written`},
		{strings.Repeat("n", 50), strings.Repeat("a", 3944), `is 4001 bytes as written`},
	} {
		serveRecorded(httptest.NewRequest("GET", "/", nil), func(_ http.ResponseWriter, r *http.Request) {
			mustPanic(t, "SetCookie "+test.name, func() { SetCookie(r.Context(), test.name, test.value, 0) }, "ui.SetCookie: ", test.want)
		})
	}
	// 4000 bytes as written fit: __Host-big= is 10 bytes, without the =.
	rw := serveRecorded(httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		SetCookie(r.Context(), "big", strings.Repeat("a", 3990), 0)
		w.WriteHeader(http.StatusOK)
	})
	if len(setCookies(rw)) != 1 {
		t.Error("a value of 4000 bytes was not set")
	}
}

func TestCookieOutsideARequest(t *testing.T) {
	for name, f := range map[string]func(ctx context.Context){
		"ui.SetCookie":    func(ctx context.Context) { SetCookie(ctx, "a", "b", 0) },
		"ui.Cookie":       func(ctx context.Context) { Cookie(ctx, "a") },
		"ui.StartSession": func(ctx context.Context) { StartSession(ctx, 0) },
		"ui.Session":      func(ctx context.Context) { Session(ctx) },
		"ui.EndSession":   func(ctx context.Context) { EndSession(ctx) },
	} {
		// A render context outside HTTP carries no request either.
		for _, ctx := range []context.Context{context.Background(), NewContext(context.Background())} {
			mustPanic(t, name, func() { f(ctx) }, name+": the context belongs to no request")
		}
	}
}

func TestCookieAfterTheHeader(t *testing.T) {
	serveRecorded(httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		mustPanic(t, "late SetCookie", func() { SetCookie(r.Context(), "late", "x", 0) }, "ui.SetCookie: the answer's header is already written")
	})
}

func TestCookieAnswers(t *testing.T) {
	setDev(t, true)
	for _, test := range []struct {
		name  string
		write func(w http.ResponseWriter)
		sent  bool
	}{
		{"Write", func(w http.ResponseWriter) { _, _ = io.WriteString(w, "x") }, true},
		{"redirect", func(w http.ResponseWriter) { w.Header().Set("Location", "/"); w.WriteHeader(http.StatusSeeOther) }, true},
		{"204", func(w http.ResponseWriter) { w.WriteHeader(http.StatusNoContent) }, true},
		{"403", func(w http.ResponseWriter) { w.WriteHeader(http.StatusForbidden) }, true},
		{"500", func(w http.ResponseWriter) { http.Error(w, "500", http.StatusInternalServerError) }, false},
		{"503", func(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) }, false},
		{"Flush", func(w http.ResponseWriter) { _ = http.NewResponseController(w).Flush() }, true},
	} {
		// The flash travels with a redirect answer only (flash_test.go).
		rw := serveRecorded(httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "theme", "dark", 0)
			test.write(w)
		})
		if got := len(setCookies(rw)) == 1; got != test.sent {
			t.Errorf("%s: Set-Cookie %q, want sent %v", test.name, setCookies(rw), test.sent)
		}
		if test.name == "Flush" && !rw.Flushed {
			t.Error("Flush did not reach the writer underneath")
		}
	}
}

func TestCookieOneRecordPerRequest(t *testing.T) {
	setDev(t, true)
	// A page served by ui.Page inside a handler that installed the record
	// already, as the generated handler does: one record, one header.
	inner := Page(func(*http.Request) templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			SetCookie(ctx, "inner", "1", 0)
			return nil
		})
	})
	rw := serveRecorded(localRequest("GET", "/"), func(w http.ResponseWriter, r *http.Request) {
		SetCookie(r.Context(), "outer", "1", 0)
		if w2, r2 := install(w, r); w2 != w || r2 != r {
			t.Error("install made a second record")
		}
		inner.ServeHTTP(w, r)
	})
	if got := setCookies(rw); !slices.Equal(got, []string{"outer=1; Path=/; HttpOnly; SameSite=Lax", "inner=1; Path=/; HttpOnly; SameSite=Lax"}) {
		t.Errorf("Set-Cookie %q", got)
	}
}

func TestCxIsAContext(t *testing.T) {
	setDev(t, true)
	r := httptest.NewRequest("GET", "/", nil)
	serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithCancel(r.Context())
		cx := &Cx{ctx: ctx, request: r}
		var _ context.Context = cx
		SetCookie(cx, "theme", "dark", 0)
		if got := Cookie(cx, "theme"); got != "dark" {
			t.Errorf("Cookie(cx) = %q", got)
		}
		if cx.Err() != nil {
			t.Error("Err before cancel")
		}
		cancel()
		if cx.Err() != context.Canceled || cx.Done() == nil {
			t.Errorf("Err after cancel: %v", cx.Err())
		}
		if _, ok := cx.Deadline(); ok {
			t.Error("a deadline without one")
		}
	})
}

// An endpoint behind the cookie writer can take the connection over, as a
// WebSocket upgrade does, by assertion and through ResponseController; the
// record is then written, so a later SetCookie panics instead of being lost.
func TestCookieHijack(t *testing.T) {
	for _, way := range []string{"assertion", "ResponseController"} {
		done := make(chan string, 1)
		server := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			w, r := install(rw, r)
			SetCookie(r.Context(), "theme", "dark", 0)
			var conn net.Conn
			var err error
			if way == "assertion" {
				h, ok := w.(http.Hijacker)
				if !ok {
					done <- "no http.Hijacker"
					return
				}
				conn, _, err = h.Hijack()
			} else {
				conn, _, err = http.NewResponseController(w).Hijack()
			}
			if err != nil {
				done <- "Hijack: " + err.Error()
				return
			}
			defer conn.Close()
			_, _ = io.WriteString(conn, "HTTP/1.1 200 OK\r\nContent-Length: 2\r\nConnection: close\r\n\r\nok")
			func() {
				defer func() {
					if p := recover(); p == nil {
						done <- "SetCookie after the hijack did not panic"
					} else {
						done <- ""
					}
				}()
				SetCookie(r.Context(), "late", "x", 0)
			}()
		}))
		res, err := http.Get(server.URL)
		if err == nil {
			if got := res.Header.Values("Set-Cookie"); len(got) != 0 {
				t.Errorf("%s: Set-Cookie %q on a hijacked connection", way, got)
			}
			res.Body.Close()
		}
		if msg := <-done; msg != "" {
			t.Errorf("%s: %s", way, msg)
		}
		server.Close()
	}
}

// Cookie refuses the names SetCookie refuses: the session's token is read
// only through Session, which marks the session as read.
func TestCookieReadRefused(t *testing.T) {
	for _, dev := range []bool{false, true} {
		setDev(t, dev)
		r := localRequest("GET", "/")
		r.Header.Set("Cookie", "session="+plantedToken+"; __Host-session="+plantedToken)
		serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) {
			for name, want := range map[string]string{
				"session":        `"session" is reserved`,
				"flash":          `"flash" is reserved for flash messages: use ui.Flash`,
				"__Host-session": `"__Host-session" starts with a prefix`,
				"__Secure-x":     `"__Secure-x" starts with a prefix`,
				"a b":            `"a b" is not an HTTP token`,
			} {
				mustPanic(t, "Cookie "+name, func() { Cookie(r.Context(), name) }, "ui.Cookie: ", want)
			}
		})
	}
}
