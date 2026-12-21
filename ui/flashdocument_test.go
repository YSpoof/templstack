package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// A navigation in place to a page the runtime cannot show in place (its
// head digest differs from the one the request names in X-Templstack-Head;
// a page marked csr=false has none) is answered, once rendered with 200,
// 204 No Content with the build and Cache-Control: no-store, and consumes
// nothing: the flash cookie stays for the document load that follows,
// which shows it.

// navigateWith gets /items from h as the runtime's navigation does, with
// the cookie header cookie and the head digest head on screen ("" for no
// header); prefetch marks it a prefetch; method is GET or HEAD.
func navigateWith(h http.Handler, method, cookie, head string, prefetch bool) *httptest.ResponseRecorder {
	r := localRequest(method, "/items")
	r.Header.Set(navigateHeader, "1")
	if prefetch {
		r.Header.Set(prefetchHeader, "1")
	}
	if head != "" {
		r.Header.Set(headHeader, head)
	}
	if cookie != "" {
		r.Header.Set("Cookie", cookie)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// loadsAsDocument reports whether rw is the answer that has the runtime
// load the address as a document: 204, the build, no-store, no body, no
// cookie, no Content-Type.
func loadsAsDocument(rw *httptest.ResponseRecorder) bool {
	return rw.Code == http.StatusNoContent && rw.Body.Len() == 0 && len(setCookies(rw)) == 0 && rw.Header().Values("Content-Type") == nil &&
		rw.Header().Get(pageHeader) == currentBuild() && slices.Equal(rw.Header().Values("Cache-Control"), []string{"no-store"})
}

// shownThenDeleted reports whether rw, a page's answer, shows the flash
// success:Saved and deletes its cookie.
func shownThenDeleted(rw *httptest.ResponseRecorder, shown string) bool {
	return rw.Code == http.StatusOK && strings.Contains(rw.Body.String(), shown) && strings.Contains(flashOf(rw), "Max-Age=0")
}

func TestFlashSurvivesNavigationToCSRFalse(t *testing.T) {
	synctest.Test(t, testFlashSurvivesNavigationToCSRFalse)
}

func testFlashSurvivesNavigationToCSRFalse(t *testing.T) {
	setDev(t, true)
	withRouteMode(t, link.CSROff)
	var runs int
	page := public(countedFlashPage(&runs))
	cookie := sealed("flash", "success%3ASaved")
	// The runtime names the head on screen; the page has none: rendered,
	// then answered short, the flash left.
	for _, method := range []string{http.MethodGet, http.MethodHead} {
		runs = 0
		if rw := navigateWith(page, method, cookie, "0123456789abcdef01234567", false); !loadsAsDocument(rw) || runs != 1 {
			t.Errorf("%s navigation: %d %v %q, %d runs", method, rw.Code, rw.Header(), rw.Body, runs)
		}
	}
	// A prefetch of it, without a flash waiting, gets the page.
	if rw := navigateWith(page, http.MethodGet, "", "0123456789abcdef01234567", true); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "<p>:</p>") {
		t.Errorf("prefetch: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	if rw := getWith(page, cookie); !shownThenDeleted(rw, "<p>success:Saved</p>") {
		t.Errorf("document load: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
}

// headedFlashPage is a page of the default mode that shows the flash in
// flashLayout, with the framework's script element and so a head digest,
// and sets the cookie seen in its render.
func headedFlashPage() http.Handler {
	region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		SetCookie(ctx, "seen", "1", time.Hour)
		_, err := io.WriteString(w, "<main>items</main>")
		return err
	})
	return Page(func(*http.Request) templ.Component { return Wrap(flashLayout, region) })
}

func TestFlashSurvivesNavigationToAnotherHead(t *testing.T) {
	synctest.Test(t, testFlashSurvivesNavigationToAnotherHead)
}

func testFlashSurvivesNavigationToAnotherHead(t *testing.T) {
	setDev(t, true)
	page := headedFlashPage()
	m := headAttr.FindStringSubmatch(getWith(page, "").Body.String())
	if m == nil {
		t.Fatal("the page announces no head digest")
	}
	digest, cookie := m[1], sealed("flash", "success%3ASaved")
	shown := `<p class="flash flash-success" role="status">Saved</p>`
	// Another head on screen: the short answer, nothing consumed, not the
	// render's cookie either.
	if rw := navigateWith(page, http.MethodGet, cookie, "0123456789abcdef01234567", false); !loadsAsDocument(rw) {
		t.Errorf("another head: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	// The same head: shown in place, the cookie deleted, as before.
	if rw := navigateWith(page, http.MethodGet, cookie, digest, false); !shownThenDeleted(rw, shown) {
		t.Errorf("the same head: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	// No claim (an older runtime, a client of its own): the page, as before.
	if rw := navigateWith(page, http.MethodGet, cookie, "", false); !shownThenDeleted(rw, shown) {
		t.Errorf("no head named: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	// A prefetch is answered with the page, which its click compares: it
	// never consumes a flash (declinePrefetch).
	if rw := navigateWith(page, http.MethodGet, "", "0123456789abcdef01234567", true); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "<main>items</main>") {
		t.Errorf("prefetch: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	if rw := getWith(page, cookie); !shownThenDeleted(rw, shown) {
		t.Errorf("document load: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
}

// A view navigation with a flash waiting is answered as its GET
// navigation: with another head on screen, the short answer.
func TestFlashSurvivesViewNavigationToAnotherHead(t *testing.T) {
	setDev(t, true)
	vh := viewNavHandler(t, nil)
	local := func(r *http.Request) { r.Host = "localhost" }
	_, frame := navigation(vh, "/posts/3", local)
	got := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", func(r *http.Request) {
		local(r)
		r.Header.Set("Cookie", sealed("flash", "success%3ASaved"))
		r.Header.Set(headHeader, "0123456789abcdef01234567")
	})
	if !loadsAsDocument(got) {
		t.Errorf("%d %v\n%s", got.Code, got.Header(), got.Body)
	}
	// Another frame on screen, no flash: the page's answer after the reads,
	// whose header was a page's, is answered short with the same headers.
	other := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, "0123456789abcdef0123456789abcdef", "", func(r *http.Request) {
		local(r)
		r.Header.Set(headHeader, "0123456789abcdef01234567")
	})
	if !loadsAsDocument(other) {
		t.Errorf("another frame: %d %v\n%s", other.Code, other.Header(), other.Body)
	}
}
