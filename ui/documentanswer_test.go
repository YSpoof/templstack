package ui

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The short answer of a navigation to another head (answerDocument) keeps
// the cookies a middleware set before the render and those of a function
// of OncePerRequest, and drops the render's own, a session it started
// included.

// otherHeadValue is a head digest no page of these tests has.
const otherHeadValue = "0123456789abcdef01234567"

// docOnceKey is the key of the OncePerRequest function of these tests.
type docOnceKey struct{}

// cookieNamed returns the cookie of rw's Set-Cookie lines named name, with
// or without the prefix of the mode, nil for none.
func cookieNamed(rw *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range rw.Result().Cookies() {
		if strings.TrimPrefix(c.Name, "__Host-") == name {
			return c
		}
	}
	return nil
}

// cookieNames lists the names of the cookies rw sets, for a report.
func cookieNames(rw *httptest.ResponseRecorder) []string {
	var names []string
	for _, c := range rw.Result().Cookies() {
		names = append(names, c.Name)
	}
	return names
}

// docMiddleware sets the cookie mw before the page renders.
func docMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		SetCookie(r.Context(), "mw", "1", time.Hour)
		next.ServeHTTP(rw, r)
	})
}

// docPage is a page of the default mode, with a head, that sets cookies in
// its page function (own), through a function of OncePerRequest (once) and
// in its region (inRegion).
func docPage() http.Handler {
	region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		OncePerRequest(ctx, docOnceKey{}, func() int {
			SetCookie(ctx, "once", "1", time.Hour)
			return 1
		})
		SetCookie(ctx, "inRegion", "1", time.Hour)
		_, err := io.WriteString(w, "<main>items</main>")
		return err
	})
	chained := behind(&link.Middleware{Package: "test documentanswer", Own: []func(http.Handler) http.Handler{docMiddleware}},
		route(func(r *http.Request) templ.Component {
			SetCookie(r.Context(), "own", "1", time.Hour)
			return Wrap(flashLayout, region)
		}, nil))
	// The request record a middleware writes to is installed before the chain.
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		chained.ServeHTTP(rw, r)
	})
}

func TestDocumentAnswerKeepsMiddlewareAndOnceCookies(t *testing.T) {
	synctest.Test(t, testDocumentAnswerKeepsMiddlewareAndOnceCookies)
}

func testDocumentAnswerKeepsMiddlewareAndOnceCookies(t *testing.T) {
	setDev(t, true)
	page := docPage()
	// Control: the document load carries all four.
	doc := getWith(page, "")
	for _, name := range []string{"mw", "once", "own", "inRegion"} {
		if cookieNamed(doc, name) == nil {
			t.Fatalf("document load lacks cookie %s: %v", name, cookieNames(doc))
		}
	}
	rw := navigateWith(page, http.MethodGet, "", otherHeadValue, false)
	if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 || rw.Header().Get(pageHeader) != currentBuild() {
		t.Fatalf("not the short answer: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	for _, name := range []string{"mw", "once"} {
		if cookieNamed(rw, name) == nil {
			t.Errorf("short answer lacks cookie %s: %v", name, cookieNames(rw))
		}
	}
	for _, name := range []string{"own", "inRegion"} {
		if cookieNamed(rw, name) != nil {
			t.Errorf("short answer carries the render's cookie %s: %v", name, cookieNames(rw))
		}
	}
}

func TestDocumentAnswerDropsTheSessionTheRenderStarts(t *testing.T) {
	synctest.Test(t, testDocumentAnswerDropsTheSessionTheRenderStarts)
}

func testDocumentAnswerDropsTheSessionTheRenderStarts(t *testing.T) {
	setDev(t, true)
	page := Page(func(r *http.Request) templ.Component {
		StartSession(r.Context(), time.Hour)
		return Wrap(flashLayout, templ.Raw("<main>items</main>"))
	})
	rw := navigateWith(page, http.MethodGet, "", otherHeadValue, false)
	if rw.Code != http.StatusNoContent || rw.Body.Len() != 0 {
		t.Fatalf("not the short answer: %d %v\n%s", rw.Code, rw.Header(), rw.Body)
	}
	if c := cookieNamed(rw, "session"); c != nil || len(setCookies(rw)) != 0 {
		t.Errorf("short answer carries cookies: %v", setCookies(rw))
	}
	// The document load that follows starts it.
	doc := getWith(page, "")
	if c := cookieNamed(doc, "session"); c == nil || c.Value == "" {
		t.Errorf("document load starts no session: %v", setCookies(doc))
	}
}

// tokenAttr matches the per-request token of the script element
// (data-templstack-token), the one text that differs between any two
// identical requests: it is blanked, wherever the answer repeats it.
var tokenAttr = regexp.MustCompile(`data-templstack-token="([^"]+)"`)

// blankToken returns rw's body and headers with the request's token
// replaced by "-".
func blankToken(rw *httptest.ResponseRecorder) (string, map[string][]string) {
	body, headers := rw.Body.String(), map[string][]string{}
	token := ""
	if m := tokenAttr.FindStringSubmatch(body); m != nil {
		token = m[1]
	}
	blank := func(s string) string {
		if token == "" {
			return s
		}
		return strings.ReplaceAll(s, token, "-")
	}
	for k, v := range rw.Header() {
		headers[k] = slices.Collect(func(yield func(string) bool) {
			for _, s := range v {
				yield(blank(s))
			}
		})
	}
	return blank(body), headers
}

// Redirects, failures and a 404 are answered as without X-Templstack-Head:
// only a page rendered whole with 200 is replaced by the short answer.
func TestOtherHeadAnswersNonPagesAsWithoutIt(t *testing.T) {
	for _, c := range []struct {
		name string
		page func(*http.Request) templ.Component
	}{
		{"redirect", func(*http.Request) templ.Component { return Wrap(flashLayout, Redirect("/elsewhere")) }},
		{"redirect only", func(*http.Request) templ.Component { return Redirect("/elsewhere") }},
		{"fail 500", func(*http.Request) templ.Component { return Wrap(flashLayout, Fail(http.StatusInternalServerError)) }},
		{"fail 404", func(*http.Request) templ.Component { return Wrap(flashLayout, Fail(http.StatusNotFound)) }},
		{"not found", func(*http.Request) templ.Component {
			return Wrap(flashLayout, NotFound(templ.Raw("<main>gone</main>")))
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				setDev(t, true)
				page := Page(c.page)
				with := navigateWith(page, http.MethodGet, "", otherHeadValue, false)
				without := navigateWith(page, http.MethodGet, "", "", false)
				if with.Code == http.StatusNoContent && with.Header().Get(pageHeader) != "" && with.Header().Get("X-Templstack-Redirect") == "" {
					t.Errorf("the short answer: %d %v", with.Code, with.Header())
				}
				if with.Code != without.Code {
					t.Errorf("status %d, without the header %d", with.Code, without.Code)
				}
				bodyA, headersA := blankToken(with)
				bodyB, headersB := blankToken(without)
				if bodyA != bodyB {
					t.Errorf("body\n%s\nwithout the header\n%s", bodyA, bodyB)
				}
				if !maps.EqualFunc(headersA, headersB, slices.Equal) {
					t.Errorf("headers %v, without the header %v", headersA, headersB)
				}
			})
		})
	}
}

// A HEAD navigation that names another head is answered as the GET is
// (the short answer, no body) and consumes no flash.
func TestOtherHeadOnAHeadRequest(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		setDev(t, true)
		page := headedFlashPage()
		cookie := sealed("flash", "success%3ASaved")
		rw := navigateWith(page, http.MethodHead, cookie, otherHeadValue, false)
		t.Logf("HEAD: %d %v cookies %v", rw.Code, rw.Header(), setCookies(rw))
		if !loadsAsDocument(rw) {
			t.Errorf("HEAD with another head: %d %v cookies %v", rw.Code, rw.Header(), setCookies(rw))
		}
		if f := flashOf(rw); f != "" {
			t.Errorf("HEAD touched the flash: %q", f)
		}
		if got := getWith(page, cookie); !shownThenDeleted(got, `<p class="flash flash-success" role="status">Saved</p>`) {
			t.Errorf("document load: %d %v\n%s", got.Code, got.Header(), got.Body)
		}
	})
}
