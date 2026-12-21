package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// prefetchWith gets /items from h as the runtime's prefetch does when
// prefetch is set, else as its navigation does, with the cookie header
// cookie.
func prefetchWith(h http.Handler, method, cookie string, prefetch bool) *httptest.ResponseRecorder {
	r := localRequest(method, "/items")
	r.Header.Set(navigateHeader, "1")
	if prefetch {
		r.Header.Set(prefetchHeader, "1")
	}
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// countedFlashPage renders what Flashed returns and counts the runs of its
// page function in runs.
func countedFlashPage(runs *int) http.Handler {
	return Page(func(*http.Request) templ.Component {
		*runs++
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			k, t := Flashed(ctx)
			_, err := io.WriteString(w, "<p>"+k+":"+t+"</p>")
			return err
		})
	})
}

// Scenarios "Prefetch with a flash waiting", "The click shows the flash",
// "Prefetch with a cookie that holds no flash" and "Prefetch without a
// flash": a prefetch whose flash cookie holds a flash gets 204 No Content,
// Cache-Control: no-store only, no body and no Set-Cookie, and the page
// function does not run; the click's fetch then shows the flash and deletes
// the cookie; with a cookie that holds no flash, or none, a prefetch is
// answered with the page.
func TestFlashPrefetchDeclined(t *testing.T) {
	setDev(t, true)
	var runs int
	page := countedFlashPage(&runs)
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		runs = 0
		rw := prefetchWith(public(page), method, "theme=dark; "+sealed("flash", "success%3ASaved"), true)
		if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || len(setCookies(rw)) != 0 || runs != 0 ||
			!slices.Equal(rw.Header().Values("Cache-Control"), []string{"no-store"}) || rw.Header().Get(pageHeader) != "" {
			t.Errorf("%s: %d runs %d, %q %v", method, rw.Code, runs, rw.Body, rw.Header())
		}
	}
	rw := prefetchWith(page, http.MethodGet, sealed("flash", "success%3ASaved"), false)
	if rw.Code != 200 || !strings.Contains(rw.Body.String(), "<p>success:Saved</p>") ||
		flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" || rw.Header().Get("Cache-Control") != "private, no-store" {
		t.Errorf("click: %d %q %q %v", rw.Code, rw.Body, setCookies(rw), rw.Header())
	}
	// A value under the flash's name that holds no flash, as another
	// program on the host may plant: rendered, and the render deletes it.
	for _, cookie := range []string{"flash=%zz", "theme=dark; flash="} {
		runs = 0
		rw := prefetchWith(page, http.MethodGet, cookie, true)
		if rw.Code != 200 || runs != 1 || !strings.Contains(rw.Body.String(), "<p>:</p>") ||
			flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" || rw.Header().Get(pageHeader) == "" {
			t.Errorf("%q: %d runs %d %q %v", cookie, rw.Code, runs, rw.Body, rw.Header())
		}
	}
	runs = 0
	rw = prefetchWith(page, http.MethodGet, "theme=dark", true)
	if rw.Code != 200 || runs != 1 || !strings.Contains(rw.Body.String(), "<p>:</p>") || len(setCookies(rw)) != 0 ||
		rw.Header().Get(pageHeader) == "" || rw.Header().Get("Cache-Control") != "private, no-cache" {
		t.Errorf("without a flash: %d runs %d %q %v", rw.Code, runs, rw.Body, rw.Header())
	}
}

// middlewareRead lists what flashedFirst read, for the test that sets it.
var middlewareRead []string

// flashedFirst is a middleware that reads the flash before the page. A
// declared function: a chain is registered once per package, and compares
// its middleware as functions.
func flashedFirst(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		kind, text := Flashed(r.Context())
		middlewareRead = append(middlewareRead, kind+":"+text)
		next.ServeHTTP(w, r)
	})
}

// A middleware of the chain that read the flash before the page: the
// declined prefetch still leaves the cookie, and the click shows it.
func TestFlashPrefetchDeclinedAfterAMiddlewareRead(t *testing.T) {
	setDev(t, true)
	middlewareRead = nil
	var runs int
	chain := behind(registerChain(nil, "example.com/hook/flashed", flashedFirst), countedFlashPage(&runs))
	// The route handler installs the record before any middleware.
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w, r = install(w, r)
		chain.ServeHTTP(w, r)
	})
	rw := prefetchWith(h, http.MethodGet, sealed("flash", "success%3ASaved"), true)
	if rw.Code != http.StatusNoContent || flashOf(rw) != "" || runs != 0 {
		t.Errorf("prefetch: %d runs %d %q", rw.Code, runs, setCookies(rw))
	}
	rw = prefetchWith(h, http.MethodGet, sealed("flash", "success%3ASaved"), false)
	if rw.Code != 200 || runs != 1 || !strings.Contains(rw.Body.String(), "<p>success:Saved</p>") ||
		flashOf(rw) != "flash=; Path=/; Max-Age=0; HttpOnly; SameSite=Lax" {
		t.Errorf("click: %d runs %d %q %q", rw.Code, runs, rw.Body, setCookies(rw))
	}
	if !slices.Equal(middlewareRead, []string{"success:Saved", "success:Saved"}) {
		t.Errorf("the middleware read %q", middlewareRead)
	}
}

// Outside development mode only the cookie __Host-flash, the one Flashed
// reads, makes a prefetch declined: a plain flash cookie is no flash there.
func TestFlashPrefetchDeclinedProduction(t *testing.T) {
	setDev(t, false)
	var runs int
	page := countedFlashPage(&runs)
	for _, test := range []struct {
		cookie string
		status int
		runs   int
	}{
		{sealed("__Host-flash", "success%3ASaved"), http.StatusNoContent, 0},
		{sealed("flash", "success%3ASaved"), http.StatusOK, 1},
	} {
		runs = 0
		r := httptest.NewRequest(http.MethodGet, "/items", nil)
		r.Header.Set(navigateHeader, "1")
		r.Header.Set(prefetchHeader, "1")
		r.Header.Set("Cookie", test.cookie)
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		if rw.Code != test.status || runs != test.runs || len(setCookies(rw)) != 0 {
			t.Errorf("%s: %d runs %d %q", test.cookie, rw.Code, runs, setCookies(rw))
		}
	}
}

// A page the browser renders is fetched ahead by its view navigation's
// request, marked a prefetch: with a flash waiting it is declined as the
// GET is, 204 No Content, nothing read and the page function not run, the
// cookie left; the click's request, unmarked, shows the page with the
// flash. Without a flash the prefetch gets the frame document.
func TestFlashPrefetchDeclinedDataRequest(t *testing.T) {
	setDev(t, true)
	vh := viewNavHandler(t, nil)
	local := func(r *http.Request) { r.Host = "localhost" }
	_, frame := navigation(vh, "/posts/3", local)
	reads := `[["uiResourceTest.how",["3"]]]`
	ahead := func(cookie string) func(r *http.Request) {
		return func(r *http.Request) {
			local(r)
			r.Header.Set(prefetchHeader, "1")
			if cookie != "" {
				r.Header.Set("Cookie", cookie)
			}
		}
	}
	pages, readRuns := viewPageRuns.Load(), resourceRuns.Load()
	rw := postView(vh, "/posts/3", reads, frame, "", ahead(sealed("flash", "success%3ASaved")))
	if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || len(setCookies(rw)) != 0 || rw.Header().Get(pageHeader) != "" ||
		!slices.Equal(rw.Header().Values("Cache-Control"), []string{"no-store"}) || viewPageRuns.Load() != pages || resourceRuns.Load() != readRuns {
		t.Errorf("prefetch with a flash: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	click := func(r *http.Request) {
		local(r)
		r.Header.Set("Cookie", sealed("flash", "success%3ASaved"))
	}
	if rw := postView(vh, "/posts/3", reads, frame, "", click); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "<p>successSaved</p>") || len(setCookies(rw)) != 1 {
		t.Errorf("click: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	if rw := postView(vh, "/posts/3", reads, frame, "", ahead("")); rw.Code != http.StatusOK || rw.Header().Get(viewHeader) != "1" {
		t.Errorf("prefetch without a flash: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
}

// The decline reads the runtime's prefetch header as IsPrefetch does, with
// the navigate header or without, and only it: the browser's own prefetch
// (Sec-Purpose: prefetch) is rendered as any page request.
func TestDeclinePrefetchReadsTheRuntimeHeader(t *testing.T) {
	setDev(t, true)
	var runs int
	page := countedFlashPage(&runs)
	for _, c := range []struct {
		name   string
		header []string
		status int
	}{
		{"both headers", []string{navigateHeader, "1", prefetchHeader, "1"}, http.StatusNoContent},
		{"prefetch header alone", []string{prefetchHeader, "1"}, http.StatusNoContent},
		{"browser prefetch", []string{"Sec-Purpose", "prefetch"}, http.StatusOK},
	} {
		runs = 0
		r := localRequest(http.MethodGet, "/items")
		for i := 0; i < len(c.header); i += 2 {
			r.Header.Set(c.header[i], c.header[i+1])
		}
		r.Header.Set("Cookie", sealed("flash", "success%3ASaved"))
		rw := httptest.NewRecorder()
		page.ServeHTTP(rw, r)
		if rw.Code != c.status || runs != 0 && c.status == http.StatusNoContent || !IsPrefetch(r) {
			t.Errorf("%s: %d runs %d, IsPrefetch %t", c.name, rw.Code, runs, IsPrefetch(r))
		}
	}
}
