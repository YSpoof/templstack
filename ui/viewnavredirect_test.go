package ui

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/internal/link"
)

// Scenario "A directory's middleware redirects a view navigation": the
// page's chain answers with an HTTP redirect of any of 302, 303, 307 and
// 308 (http.Redirect), and the answer is the framework's redirect answer of
// a page fetched for navigation in place: 204, the destination in
// X-Templstack-Redirect, the build in X-Templstack-Page, no body and no
// Location, so the runtime follows it and fetch never does. Nothing ran
// behind the chain: not the page function, not a read. A page data request
// alone gets the same answer without the page header, as a form's
// submission does. A destination with a query goes whole; a relative one
// is the path http.Redirect resolved against the page's.
func TestViewNavigationChainRedirectAnswers(t *testing.T) {
	for _, c := range []struct{ to, want string }{
		{"/login", "/login"},
		{"/login?next=%2Fposts%2F3", "/login?next=%2Fposts%2F3"},
		{"login", "/posts/login"},
	} {
		for _, status := range []int{http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
			t.Run(c.to+" "+http.StatusText(status), func(t *testing.T) {
				vh, frame := redirectingPage(t, c.to, status)
				pages, runs := viewPageRuns.Load(), resourceRuns.Load()
				rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", redirectEdit)
				h := rw.Header()
				if rw.Code != http.StatusNoContent || h.Get(redirectHeader) != c.want || h.Get(pageHeader) != currentBuild() ||
					h.Get("Location") != "" || h.Get("Cache-Control") != "no-store" || !strings.Contains(h.Get("Vary"), navigateHeader) || rw.Body.Len() != 0 {
					t.Errorf("view navigation: %d %v %q", rw.Code, h, rw.Body)
				}
				data := postData(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, redirectEdit)
				if data.Code != http.StatusNoContent || data.Header().Get(redirectHeader) != c.want || data.Header().Get(pageHeader) != "" || data.Body.Len() != 0 {
					t.Errorf("page data request: %d %v %q", data.Code, data.Header(), data.Body)
				}
				if p, r := viewPageRuns.Load()-pages, resourceRuns.Load()-runs; p != 0 || r != 0 {
					t.Errorf("%d page calls, %d reads ran behind a chain that redirected", p, r)
				}
			})
		}
	}
}

// A destination the redirect rule refuses is never made an in-place
// redirect: not another site (an absolute URL, a scheme-relative one), not
// a path with a backslash, and not a query with one (the rule of a form's
// redirect). The answer is a plain 500, logged and told to the error hook,
// with no redirect header, no Location and no body of a page: the same
// answer as the page's GET navigation gives, for each of the four statuses;
// nothing ran behind the chain.
func TestViewNavigationChainRedirectRefused(t *testing.T) {
	for _, to := range []string{"https://evil.example/x", "//evil.example/x", `/login?next=a\b`, `/a\b`} {
		for _, status := range []int{http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
			t.Run(to+" "+http.StatusText(status), func(t *testing.T) {
				var logs bytes.Buffer
				withLog(t, &logs)
				told := recordFailures(t)
				vh, frame := redirectingPage(t, to, status)
				pages, runs := viewPageRuns.Load(), resourceRuns.Load()
				get, _ := navigation(vh, "/posts/3", redirectEdit)
				if get.Code != http.StatusInternalServerError {
					t.Fatalf("the GET navigation: %d %v", get.Code, get.Header())
				}
				rw := postView(vh, "/posts/3", `[["uiResourceTest.how",["3"]]]`, frame, "", redirectEdit)
				h := rw.Header()
				if rw.Code != http.StatusInternalServerError || rw.Body.String() != get.Body.String() ||
					h.Get(redirectHeader) != "" || h.Get("Location") != "" || h.Get(viewHeader) != "" {
					t.Errorf("view navigation: %d %v %q", rw.Code, h, rw.Body)
				}
				if n := strings.Count(logs.String(), "ui: redirect destination refused"); n != 2 {
					t.Errorf("logged %d refusals, want 2 (the GET's and the POST's):\n%s", n, &logs)
				}
				if n := len(told()); n != 2 {
					t.Errorf("told %d failures, want 2", n)
				}
				if p, r := viewPageRuns.Load()-pages, resourceRuns.Load()-runs; p != 0 || r != 0 {
					t.Errorf("%d page calls, %d reads ran behind a chain that redirected", p, r)
				}
			})
		}
	}
}

// redirectEdit marks a request for redirectingPage's chain to redirect.
func redirectEdit(r *http.Request) { r.Header.Set("X-Test", "redirect") }

// redirectingPage serves the page /posts/{id} behind a chain that answers a
// request marked by redirectEdit with http.Redirect to to, status, and
// returns it with the frame digest of the page on screen.
func redirectingPage(t *testing.T, to string, status int) (http.Handler, string) {
	t.Helper()
	redirect := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if r.Header.Get("X-Test") == "redirect" {
				http.Redirect(rw, r, to, status)
				return
			}
			next.ServeHTTP(rw, r)
		})
	}
	vh := viewNavHandler(t, &link.Middleware{Package: "test data", Own: []func(http.Handler) http.Handler{redirect}})
	_, frame := navigation(vh, "/posts/3", nil)
	return vh, frame
}
