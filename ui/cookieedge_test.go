package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// headerLog is a writer that records, for each status written, the
// Set-Cookie values of the header at that moment.
type headerLog struct {
	header http.Header
	writes []string
}

func (w *headerLog) Header() http.Header         { return w.header }
func (w *headerLog) Write(b []byte) (int, error) { return len(b), nil }
func (w *headerLog) WriteHeader(status int) {
	w.writes = append(w.writes, fmt.Sprint(status, " ", w.header.Values("Set-Cookie")))
}

// An informational status is not the answer: the cookies wait for it.
func TestCookieEarlyHints(t *testing.T) {
	setDev(t, true)
	log := &headerLog{header: http.Header{}}
	w, r := install(log, httptest.NewRequest("GET", "/", nil))
	SetCookie(r.Context(), "theme", "dark", 0)
	w.WriteHeader(http.StatusEarlyHints)
	w.WriteHeader(http.StatusOK)
	want := []string{"103 []", "200 [theme=dark; Path=/; HttpOnly; SameSite=Lax]"}
	if !slices.Equal(log.writes, want) {
		t.Errorf("writes %q, want %q", log.writes, want)
	}
}

// Each mode reads only its own session cookie name.
func TestSessionNameByMode(t *testing.T) {
	valid := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ"
	for _, test := range []struct {
		dev    bool
		cookie string
		want   string
	}{
		{true, "__Host-session=" + valid, ""},
		{true, "session=" + valid, id(valid)},
		{false, "session=" + valid, ""},
		{false, "__Host-session=" + valid, id(valid)},
	} {
		setDev(t, test.dev)
		r := httptest.NewRequest("GET", "/", nil)
		r.Header.Set("Cookie", test.cookie)
		got := "unset"
		serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) { got = Session(r.Context()) })
		if got != test.want {
			t.Errorf("dev %v, Cookie: %s: Session %q, want %q", test.dev, test.cookie, got, test.want)
		}
	}
}

// A request with two cookies of one name, in one Cookie header or in two:
// the first one wins, for Cookie and Session alike.
func TestCookieTwiceInTheRequest(t *testing.T) {
	setDev(t, false)
	first, second := "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQ", plantedToken
	for name, headers := range map[string][]string{
		"one header":  {"__Host-theme=a; __Host-session=" + first + "; __Host-theme=b; __Host-session=" + second},
		"two headers": {"__Host-theme=a; __Host-session=" + first, "__Host-theme=b; __Host-session=" + second},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		for _, h := range headers {
			r.Header.Add("Cookie", h)
		}
		var theme, session string
		serveRecorded(r, func(_ http.ResponseWriter, r *http.Request) {
			theme, session = Cookie(r.Context(), "theme"), Session(r.Context())
		})
		if theme != "a" || session != id(first) {
			t.Errorf("%s: theme %q, session %q; want the first of each", name, theme, session)
		}
	}
}

// SetCookie and Cookie from goroutines of one request: every cookie is
// sent once. (scripts/test.sh runs without the race detector; this test
// shows nothing is lost.)
func TestCookieParallel(t *testing.T) {
	setDev(t, true)
	rw := serveRecorded(httptest.NewRequest("GET", "/", nil), func(w http.ResponseWriter, r *http.Request) {
		var wg sync.WaitGroup
		for i := range 50 {
			wg.Go(func() {
				name := fmt.Sprint("c", i)
				SetCookie(r.Context(), name, "v", 0)
				if Cookie(r.Context(), name) != "v" {
					t.Errorf("%s not read back", name)
				}
			})
		}
		wg.Wait()
		w.WriteHeader(http.StatusOK)
	})
	if got := setCookies(rw); len(got) != 50 {
		t.Errorf("%d cookies sent, want 50", len(got))
	}
}

// A page fetched ahead (on hover) is a page request of the runtime: the
// cookies its render sets are sent, which is why a GET page sets nothing
// but harmless things.
func TestPrefetchedPageSetsCookies(t *testing.T) {
	setDev(t, true)
	page := sessionPage(func(ctx context.Context) error { SetCookie(ctx, "theme", "dark", 0); return nil })
	r := localRequest("GET", "/")
	r.Header.Set(navigateHeader, "1")
	rw := httptest.NewRecorder()
	page.ServeHTTP(rw, r)
	if got := setCookies(rw); rw.Code != 200 || len(got) != 1 || !strings.HasPrefix(got[0], "theme=dark;") {
		t.Errorf("%d, Set-Cookie %q", rw.Code, got)
	}
}
