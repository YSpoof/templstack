package ui

import (
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"github.com/a-h/templ"
)

// The cookies of a handler declared plain HTTP (ui.PlainHTTP): the form of
// the cookies is decided per request.

// The Set-Cookie of the cookie theme=dark in the secure and the plain form.
const (
	secureForm = "__Host-theme=dark; Path=/; HttpOnly; Secure; SameSite=Lax"
	plainForm  = "theme=dark; Path=/; HttpOnly; SameSite=Lax"
)

// wrapper is ui.Hosts or ui.PlainHTTP, or a Func form through listed.
type wrapper func(http.Handler, ...string) http.Handler

// listed returns the Func form wrap as a wrapper whose rule lets the hosts
// listed through.
func listed(wrap func(http.Handler, func(string) bool) http.Handler) wrapper {
	return func(next http.Handler, hosts ...string) http.Handler {
		return wrap(next, func(host string) bool { return slices.Contains(hosts, host) })
	}
}

// serveWrapped serves r, for Host lan.example, through wrap around an entry
// of the framework that runs h, with TLS when secure, and returns the
// answer.
func serveWrapped(wrap wrapper, secure bool, r *http.Request, h http.HandlerFunc) *httptest.ResponseRecorder {
	r.Host = "lan.example"
	if secure {
		r.TLS = &tls.ConnectionState{}
	}
	rw := httptest.NewRecorder()
	wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w, r = install(w, r)
		h(w, r)
	}), "lan.example").ServeHTTP(rw, r)
	return rw
}

func TestPlainHTTPCookieForm(t *testing.T) {
	for _, c := range []struct {
		what        string
		dev         bool
		wrap        wrapper
		tls         bool
		want, other string // the Set-Cookie, the Cookie header of the other form
	}{
		{"production", false, Hosts, false, secureForm, "theme=dark"},
		{"PlainHTTP without TLS", false, PlainHTTP, false, plainForm, "__Host-theme=dark"},
		{"PlainHTTP with TLS", false, PlainHTTP, true, secureForm, "theme=dark"},
		{"HostsFunc", false, listed(HostsFunc), false, secureForm, "theme=dark"},
		{"PlainHTTPFunc without TLS", false, listed(PlainHTTPFunc), false, plainForm, "__Host-theme=dark"},
		{"PlainHTTPFunc with TLS", false, listed(PlainHTTPFunc), true, secureForm, "theme=dark"},
		{"development", true, Hosts, false, plainForm, "__Host-theme=dark"},
		{"development, PlainHTTP with TLS", true, PlainHTTP, true, plainForm, "__Host-theme=dark"},
	} {
		setDev(t, c.dev)
		rw := serveWrapped(c.wrap, c.tls, httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
			SetCookie(r.Context(), "theme", "dark", 0)
			w.WriteHeader(http.StatusOK)
		})
		if got := setCookies(rw); !slices.Equal(got, []string{c.want}) {
			t.Errorf("%s: Set-Cookie %q, want %q", c.what, got, c.want)
		}
		for header, want := range map[string]string{strings.Split(c.want, ";")[0]: "dark", c.other: ""} {
			r := httptest.NewRequest("GET", "/", nil)
			r.Header.Set("Cookie", header)
			got := "unset"
			serveWrapped(c.wrap, c.tls, r, func(_ http.ResponseWriter, r *http.Request) { got = Cookie(r.Context(), "theme") })
			if got != want {
				t.Errorf("%s, Cookie: %s: read %q, want %q", c.what, header, got, want)
			}
		}
	}
}

func TestPlainHTTPSession(t *testing.T) {
	setDev(t, false)
	rw := serveWrapped(PlainHTTP, false, httptest.NewRequest("POST", "/signin", nil), func(w http.ResponseWriter, r *http.Request) {
		StartSession(r.Context(), 0)
		w.WriteHeader(http.StatusNoContent)
	})
	cookies := setCookies(rw)
	token, ok := strings.CutPrefix(strings.TrimSuffix(strings.Join(cookies, ""), "; Path=/; HttpOnly; SameSite=Lax"), "session=")
	if len(cookies) != 1 || !ok || len(token) != 43 {
		t.Fatalf("sign-in: Set-Cookie %q, want session=TOKEN without Secure", cookies)
	}
	// Behind Hosts the plain cookie is no session (TestPlainHTTPSessionID
	// has the id behind PlainHTTP).
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Cookie", "session="+token)
	got := "unset"
	serveWrapped(Hosts, false, r, func(_ http.ResponseWriter, r *http.Request) { got = Session(r.Context()) })
	if got != "" {
		t.Errorf("Session behind Hosts: %q, want none", got)
	}
	// A sign-out that fails after EndSession still deletes the cookie (the
	// record's kept cookie is the plain one).
	r = httptest.NewRequest("POST", "/signout", nil)
	r.Header.Set("Cookie", "session="+token)
	rw = serveWrapped(PlainHTTP, false, r, func(w http.ResponseWriter, r *http.Request) {
		EndSession(r.Context())
		SetCookie(r.Context(), "theme", "dark", 0)
		w.WriteHeader(http.StatusInternalServerError)
	})
	if got := setCookies(rw); !slices.Equal(got, []string{"session=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax"}) {
		t.Errorf("failed sign-out: Set-Cookie %q, want the deletion of session only", got)
	}
}

// TestPlainHTTPSessionID binds a session's id to the form of its cookie
// outside development mode: a token sent in clear on a PlainHTTP listener
// is no session of a TLS listener that shares the store.
func TestPlainHTTPSessionID(t *testing.T) {
	const token = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
	digest := func(s string) string {
		sum := sha256.Sum256([]byte(s))
		return hex.EncodeToString(sum[:])
	}
	for _, c := range []struct {
		what   string
		dev    bool
		wrap   wrapper
		tls    bool
		cookie string // the session's cookie as the browser sends it
		want   string // the id of token
	}{
		{"Hosts with TLS", false, Hosts, true, "__Host-session=", digest(token)},
		{"PlainHTTP without TLS", false, PlainHTTP, false, "session=", digest("plain:" + token)},
		{"PlainHTTP with TLS", false, PlainHTTP, true, "__Host-session=", digest(token)},
		{"development, Hosts", true, Hosts, true, "session=", digest(token)},
		{"development, PlainHTTP", true, PlainHTTP, false, "session=", digest(token)},
	} {
		setDev(t, c.dev)
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", c.cookie+token)
		got := "unset"
		serveWrapped(c.wrap, c.tls, r, func(_ http.ResponseWriter, r *http.Request) { got = Session(r.Context()) })
		if got != c.want {
			t.Errorf("%s: Session of the token: %q, want %q", c.what, got, c.want)
		}
		// The id StartSession returns is the one Session reads next.
		var started string
		rw := serveWrapped(c.wrap, c.tls, httptest.NewRequest("POST", "/signin", nil), func(w http.ResponseWriter, r *http.Request) {
			started = StartSession(r.Context(), 0)
			w.WriteHeader(http.StatusNoContent)
		})
		r = httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", strings.Split(strings.Join(setCookies(rw), ""), ";")[0])
		got = "unset"
		serveWrapped(c.wrap, c.tls, r, func(_ http.ResponseWriter, r *http.Request) { got = Session(r.Context()) })
		if started == "" || got != started {
			t.Errorf("%s: StartSession gave %q, Session on the next request %q", c.what, started, got)
		}
	}
}

func TestPlainHTTPFlashOverARedirect(t *testing.T) { synctest.Test(t, testPlainHTTPFlashOverARedirect) }

func testPlainHTTPFlashOverARedirect(t *testing.T) {
	setDev(t, false)
	rw := serveWrapped(PlainHTTP, false, httptest.NewRequest("POST", "/save", nil), func(w http.ResponseWriter, r *http.Request) {
		Flash(r.Context(), "success", "Saved")
		w.Header().Set("Location", "/items")
		w.WriteHeader(http.StatusSeeOther)
	})
	carried := sealed("flash", "success%3ASaved")
	if got := setCookies(rw); !slices.Equal(got, []string{carried + "; Path=/; Max-Age=60; HttpOnly; SameSite=Lax"}) {
		t.Fatalf("redirect: Set-Cookie %q", got)
	}
	r := httptest.NewRequest("GET", "/items", nil)
	r.Header.Set("Cookie", carried)
	var kind, message string
	rw = serveWrapped(PlainHTTP, false, r, func(w http.ResponseWriter, r *http.Request) {
		kind, message = Flashed(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	if got := setCookies(rw); kind != "success" || message != "Saved" || !slices.Equal(got, []string{"flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax"}) {
		t.Errorf("destination: flash %q %q, Set-Cookie %q", kind, message, got)
	}
	// The prefetch of a page while the plain cookie waits is declined; a
	// secure handler does not read that cookie and renders the page.
	page := Page(func(*http.Request) templ.Component { return text("<p>items</p>") })
	for _, c := range []struct {
		wrap wrapper
		want int
	}{{PlainHTTP, http.StatusNoContent}, {Hosts, http.StatusOK}} {
		r := httptest.NewRequest("GET", "/items", nil)
		r.Host = "lan.example"
		r.Header.Set("Cookie", carried)
		r.Header.Set(navigateHeader, "1")
		r.Header.Set(prefetchHeader, "1")
		rw := httptest.NewRecorder()
		c.wrap(page, "lan.example").ServeHTTP(rw, r)
		if rw.Code != c.want {
			t.Errorf("prefetch with a plain flash cookie: %d, want %d", rw.Code, c.want)
		}
	}
}

// TestPlainHTTPBesideHosts serves a secure handler and a plain one in one
// process at once: each request keeps the form of its own handler.
func TestPlainHTTPBesideHosts(t *testing.T) {
	setDev(t, false)
	var wg sync.WaitGroup
	for i := range 40 {
		wg.Go(func() {
			wrap, tls, want := wrapper(Hosts), i%3 == 0, secureForm
			if i%2 == 1 {
				wrap, want = PlainHTTP, plainForm
				if tls {
					want = secureForm
				}
			}
			rw := serveWrapped(wrap, tls, httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
				SetCookie(r.Context(), "theme", "dark", 0)
				w.WriteHeader(http.StatusOK)
			})
			if got := setCookies(rw); !slices.Equal(got, []string{want}) {
				t.Errorf("request %d: Set-Cookie %q, want %q", i, got, want)
			}
		})
	}
	wg.Wait()
}
