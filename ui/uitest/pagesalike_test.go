package uitest

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden/admin"
	"github.com/yspoof/templstack/ui/uitest/internal/hidden/kit"
	"github.com/yspoof/templstack/ui/uitest/internal/slasherr"
)

// alikeKind is a kind of request to a page's URL: its method, query, body
// type and body, and headers as pairs.
type alikeKind struct {
	name, method, query, kind, body string
	headers                         []string
}

// alikeKinds are every kind of request a page's URL answers, and the ones
// it does not take.
var alikeKinds = []alikeKind{
	{"document load", http.MethodGet, "", "", "", nil},
	{"HEAD", http.MethodHead, "", "", "", nil},
	{"navigation in place", http.MethodGet, "", "", "", []string{"X-Templstack-Navigate", "1", "X-Templstack-Request", "1"}},
	{"page data request", http.MethodPost, "", "application/json", "[]", []string{"X-Templstack-Data", "1", "X-Templstack-Request", "1"}},
	{"view navigation", http.MethodPost, "", "application/json", "[]", []string{"X-Templstack-Data", "1", "X-Templstack-Request", "1", "X-Templstack-Navigate", "1", "X-Templstack-Frame", "frame"}},
	{"form post", http.MethodPost, "?_form=adminPosts.create", "application/x-www-form-urlencoded", "Title=a", nil},
	{"form post of the runtime", http.MethodPost, "?_form=adminPosts.create", "application/x-www-form-urlencoded", "Title=a", []string{"X-Templstack-Request", "1"}},
	{"upload hook", http.MethodPost, "?_form=adminPosts.create&_upload=begin", "application/json", `{"field":"Cover","name":"a.png","type":"image/png","size":3}`, []string{"X-Templstack-Request", "1"}},
	{"plain POST", http.MethodPost, "", "application/x-www-form-urlencoded", "a=1", nil},
	{"PUT", http.MethodPut, "", "application/x-www-form-urlencoded", "a=1", nil},
	{"DELETE", http.MethodDelete, "", "", "", nil},
	{"PATCH", http.MethodPatch, "", "application/x-www-form-urlencoded", "a=1", nil},
	{"OPTIONS", http.MethodOptions, "", "", "", nil},
	{"a method token in lower case", "get", "", "", "", nil},
}

// alikeFlaws change a well-formed request into a malformed one.
var alikeFlaws = []struct {
	name   string
	change func(r *http.Request, body *string)
}{
	{"well formed", func(*http.Request, *string) {}},
	{"wrong content type", func(r *http.Request, _ *string) { r.Header.Set("Content-Type", "text/plain") }},
	{"empty body", func(_ *http.Request, body *string) { *body = "" }},
	{"body over 1 MiB", func(_ *http.Request, body *string) { *body += "&b=" + strings.Repeat("x", 1<<20) }},
	{"foreign Origin", func(r *http.Request, _ *string) {
		r.Header.Del("Sec-Fetch-Site")
		r.Header.Set("Origin", "https://evil.example")
	}},
	{"cross-site", func(r *http.Request, _ *string) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
	{"no X-Templstack-Request", func(r *http.Request, _ *string) { r.Header.Del("X-Templstack-Request") }},
	{"another build", func(r *http.Request, _ *string) { r.Header.Set("X-Templstack-Page", "another") }},
}

// alikeSend answers the request of kind k to target, with flaw, as h
// answers an anonymous visitor: its status, body and every header but
// Date, each occurrence of from replaced by to, so that the address a
// redirect names compares.
func alikeSend(h http.Handler, k alikeKind, target string, flaw func(*http.Request, *string), refuse, from, to string) (int, string, http.Header) {
	body := k.body
	r := httptest.NewRequest(k.method, target+k.query, nil)
	if k.kind != "" {
		r.Header.Set("Content-Type", k.kind)
	}
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	for i := 0; i < len(k.headers); i += 2 {
		r.Header.Set(k.headers[i], k.headers[i+1])
	}
	if refuse != "" {
		r.Header.Set("X-Refuse", refuse)
	}
	flaw(r, &body)
	r.Body = httptest.NewRequest(k.method, "/", strings.NewReader(body)).Body
	r.ContentLength = int64(len(body))
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	header := rw.Result().Header.Clone()
	header.Del("Date")
	for name, values := range header {
		for i, v := range values {
			values[i] = alikeSwap(v, from, to)
		}
		header[name] = values
	}
	return rw.Code, alikeDrawn.ReplaceAllString(alikeSwap(rw.Body.String(), from, to), "drawn"), header
}

// alikeSwap returns s with each from replaced by to; no from, s.
func alikeSwap(s, from, to string) string {
	if from == "" {
		return s
	}
	return strings.ReplaceAll(s, from, to)
}

// alikeDrawn is what each render of a page draws anew: its token, the
// markers of its regions.
var alikeDrawn = regexp.MustCompile(`\b[A-Z2-7]{26}\b`)

// Security: under a directory whose guard answers an anonymous visitor
// with ui.ErrorPage and 404, a page's address answers as an address that
// names no page, for every kind of request, well formed or not, and for
// every way to write it: the status, the body and every header but Date
// are the same, so no answer tells which addresses are pages. The same
// holds under a guard that redirects to a sign-in page or answers 401
// (hidden's X-Guard). The tree hidden ends its addresses without a slash,
// slasherr with one.
func TestGuardedPageAnswersAsNoPage(t *testing.T) {
	t.Cleanup(func() { ui.ServerNavigation(true) })
	for _, pair := range []struct {
		tree          string
		h             http.Handler
		refuse        string
		page, nothing string
		from, to      string
	}{
		{"hidden", hidden.Handler(), "", "/admin/posts/new", "/admin/nothing", "posts/new", "nothing"},
		{"hidden", hidden.Handler(), "", "/admin/posts/123", "/admin/posts/123/x", "", ""},
		{"hidden", hidden.Handler(), "", "/admin/posts/new/", "/admin/nothing/", "posts/new", "nothing"},
		{"hidden", hidden.Handler(), "", "/admin/%70osts/new", "/admin/%6Eothing", "posts/new", "nothing"},
		{"hidden", hidden.Handler(), "", "/admin/./posts/new", "/admin/./nothing", "posts/new", "nothing"},
		{"hidden", hidden.Handler(), "", "/admin/Posts/new", "/admin/Nothing", "Posts/new", "Nothing"},
		{"hidden", hidden.Handler(), "", "/report", "/nothing", "report", "nothing"},
		{"hidden", hidden.Handler(), "", "/report/", "/nothing/", "report", "nothing"},
		{"hidden", hidden.Handler(), "", "/outer/inner", "/outer/inner/nothing", "inner", "inner/nothing"},
		{"hidden", hidden.Handler(), "", "/outer/inner/", "/outer/inner/nothing/", "inner", "inner/nothing"},
		{"hidden", hidden.Handler(), "", "/teams/x", "/teams/x/nothing", "teams/x", "teams/x/nothing"},
		{"hidden", hidden.Handler(), "", "/teams/x/", "/teams/x/nothing/", "teams/x", "teams/x/nothing"},
		{"hidden", hidden.Handler(), "", "/admin/export", "/admin/nothing", "export", "nothing"},
		{"hidden", hidden.Handler(), "", "/admin/export/", "/admin/nothing/", "export", "nothing"},
		{"slasherr", slasherr.Handler(), "admin", "/admin/", "/admin/nothing/", "", ""},
		{"slasherr", slasherr.Handler(), "admin", "/admin", "/admin/nothing", "", ""},
	} {
		guards := []string{""}
		// /report is a group's page beside the root's paths, which no guard
		// covers: only a guard that answers 404 answers it as nothing there.
		if pair.tree == "hidden" && !strings.HasPrefix(pair.page, "/report") {
			guards = append(guards, "redirect", "401")
		}
		for _, served := range []bool{true, false} {
			ui.ServerNavigation(served)
			for _, guard := range guards {
				for _, k := range alikeKinds {
					for _, flaw := range alikeFlaws {
						change := func(r *http.Request, body *string) {
							if guard != "" {
								r.Header.Set("X-Guard", guard)
							}
							flaw.change(r, body)
						}
						s, b, h := alikeSend(pair.h, k, pair.page, change, pair.refuse, pair.from, pair.to)
						ws, wb, wh := alikeSend(pair.h, k, pair.nothing, change, pair.refuse, "", "")
						if s != ws || b != wb || !maps.EqualFunc(h, wh, slices.Equal) {
							at := alikeFrom(b, wb)
							t.Errorf("%s %s, ServerNavigation(%t), guard %q, %s, %s: %d %v %.80q\nno page %s: %d %v %.80q", pair.tree, pair.page, served, guard, k.name, flaw.name, s, h, b[at:], pair.nothing, ws, wh, wb[at:])
						}
					}
				}
			}
		}
	}
}

// A guard's redirect answers a view navigation with the redirect answer the
// runtime follows in place, with this build's page header, at a page and
// at a path that names no page alike.
func TestRedirectingGuardAnswersAViewNavigation(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	view := alikeKinds[slices.IndexFunc(alikeKinds, func(k alikeKind) bool { return k.name == "view navigation" })]
	guard := func(r *http.Request, _ *string) { r.Header.Set("X-Guard", "redirect") }
	for _, target := range []string{"/admin/posts/new", "/admin/nothing", "/teams/x/nothing"} {
		s, _, h := alikeSend(hidden.Handler(), view, target, guard, "", "", "")
		if s != http.StatusNoContent || h.Get("X-Templstack-Redirect") != "/login" || h.Get("X-Templstack-Page") == "" || !strings.Contains(strings.Join(h.Values("Vary"), ","), "X-Templstack-Navigate") {
			t.Errorf("%s: %d %v", target, s, h)
		}
	}
}

// Only a request whose headers make it a view navigation gets the page's
// redirect answer from a guard; a page data request, with
// X-Templstack-Navigate but no frame or without either, gets the redirect
// answer of a submission, without the page header, at a page and at a path
// that names no page alike.
func TestRedirectingGuardAnswersADataRequest(t *testing.T) {
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	data := alikeKinds[slices.IndexFunc(alikeKinds, func(k alikeKind) bool { return k.name == "page data request" })]
	for _, navigate := range []bool{false, true} {
		change := func(r *http.Request, _ *string) {
			r.Header.Set("X-Guard", "redirect")
			if navigate {
				r.Header.Set("X-Templstack-Navigate", "1")
			}
		}
		for _, target := range []string{"/admin/posts/new", "/admin/nothing"} {
			s, _, h := alikeSend(hidden.Handler(), data, target, change, "", "", "")
			if s != http.StatusNoContent || h.Get("X-Templstack-Redirect") != "/login" || h.Get("X-Templstack-Page") != "" || strings.Contains(h.Get("Vary"), "X-Templstack-Navigate") {
				t.Errorf("%s, navigate %t: %d %v", target, navigate, s, h)
			}
		}
	}
}

// alikeFrom returns where a and b start to differ, a little before.
func alikeFrom(a, b string) int {
	i := 0
	for i < len(a) && i < len(b) && a[i] == b[i] {
		i++
	}
	return max(0, i-20)
}

// What a page's address answers stays for a visitor the guard admits: the
// page, the 405 of a method it does not take, the 308 of its other form,
// passed as written to a submission of the runtime, the checks of a form
// post first; a path that names no page gets the error page, and the plain
// 404 for a well-formed form post, which reads no page. The 405 and the 308 come behind the page's own
// chain, in a group, a nested and a parameter directory too, with the
// request's method, the page's pattern and its path values; an endpoint's
// cross-origin refusal before its chain, its function not run.
func TestGuardedPageForAVisitor(t *testing.T) {
	h := hidden.Handler()
	form := []string{"Content-Type", "application/x-www-form-urlencoded"}
	cross := []string{"Sec-Fetch-Site", "cross-site"}
	exported := admin.Exported.Load()
	for _, c := range []struct {
		method, target string
		header         []string
		status         int
		allow, to      string
		// dir is the directory whose middleware saw the request with
		// method, pattern and the path value of name; "" for none checked.
		dir, name, seenMethod, pattern, value string
	}{
		{http.MethodGet, "/admin/posts/new", nil, http.StatusOK, "", "", "admin", "", "GET", "GET /admin/posts/new", ""},
		{http.MethodPut, "/admin/posts/new", nil, http.StatusMethodNotAllowed, "GET, HEAD, POST", "", "admin", "", "PUT", "GET /admin/posts/new", ""},
		{http.MethodPost, "/admin/posts/new", form, http.StatusMethodNotAllowed, "GET, HEAD", "", "admin", "", "POST", "POST /admin/posts/new", ""},
		{http.MethodGet, "/admin/posts/new/", nil, http.StatusPermanentRedirect, "", "/admin/posts/new", "admin", "", "GET", "GET /admin/posts/new", ""},
		{http.MethodPost, "/admin/posts/new/?_form=adminPosts.create", append([]string{"X-Templstack-Request", "1"}, form...), http.StatusPermanentRedirect, "", "/admin/posts/new?_form=adminPosts.create", "admin", "", "POST", "POST /admin/posts/new", ""},
		{http.MethodGet, "/admin/%70osts/new/", nil, http.StatusTemporaryRedirect, "", "/admin/posts/new/", "", "", "", "", ""},
		{http.MethodPost, "/admin/posts/new?_form=adminPosts.create", []string{"Content-Type", "text/plain"}, http.StatusUnsupportedMediaType, "", "", "", "", "", "", ""},
		{http.MethodPost, "/admin/posts/new?_form=adminPosts.create", form, http.StatusSeeOther, "", "/admin/posts/new", "", "", "", "", ""},
		{http.MethodPost, "/admin/nothing?_form=adminPosts.create", form, http.StatusNotFound, "", "", "", "", "", "", ""},
		{http.MethodGet, "/admin/nothing", nil, http.StatusNotFound, "", "", "", "", "", "", ""},
		// A parameter page: the path values are set for the 405 and the 308.
		{http.MethodGet, "/admin/posts/7", nil, http.StatusOK, "", "", "admin", "id", "GET", "GET /admin/posts/{id}", "7"},
		{http.MethodPut, "/admin/posts/7", nil, http.StatusMethodNotAllowed, "GET, HEAD, POST", "", "admin", "id", "PUT", "GET /admin/posts/{id}", "7"},
		{http.MethodGet, "/admin/posts/7/", nil, http.StatusPermanentRedirect, "", "/admin/posts/7", "admin", "id", "GET", "GET /admin/posts/{id}", "7"},
		{http.MethodDelete, "/teams/x", nil, http.StatusMethodNotAllowed, "GET, HEAD, POST", "", "team", "team", "DELETE", "GET /teams/{team}", "x"},
		{http.MethodGet, "/teams/x/", nil, http.StatusPermanentRedirect, "", "/teams/x", "team", "team", "GET", "GET /teams/{team}", "x"},
		// A group and a nested directory: their own chains.
		{http.MethodPut, "/report", nil, http.StatusMethodNotAllowed, "GET, HEAD, POST", "", "staff", "", "PUT", "GET /report", ""},
		{http.MethodGet, "/report/", nil, http.StatusPermanentRedirect, "", "/report", "staff", "", "GET", "GET /report", ""},
		{http.MethodPatch, "/outer/inner", nil, http.StatusMethodNotAllowed, "GET, HEAD, POST", "", "inner", "", "PATCH", "GET /outer/inner", ""},
		{http.MethodGet, "/outer/inner/", nil, http.StatusPermanentRedirect, "", "/outer/inner", "outer", "", "GET", "GET /outer/inner", ""},
		// An endpoint: its cross-origin refusal before its chain.
		{http.MethodGet, "/admin/nothing", nil, http.StatusNotFound, "", "", "admin", "", "GET", "", ""},
		{http.MethodPost, "/admin/export", cross, http.StatusForbidden, "", "", "admin", "", "", "", ""},
		{http.MethodGet, "/admin/export", nil, http.StatusMethodNotAllowed, "POST", "", "admin", "", "GET", "POST /admin/export", ""},
	} {
		r := httptest.NewRequest(c.method, c.target, strings.NewReader("Title=a"))
		r.AddCookie(&http.Cookie{Name: "user", Value: "ann"})
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("Accept", "text/html") // a browser's: a 404 shows the error page
		for i := 0; i < len(c.header); i += 2 {
			r.Header.Set(c.header[i], c.header[i+1])
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		if rw.Code != c.status || rw.Header().Get("Allow") != c.allow || rw.Header().Get("Location") != c.to {
			t.Errorf("%s %s: %d %v", c.method, c.target, rw.Code, rw.Header())
		}
		if c.status == http.StatusNotFound && c.method == http.MethodGet && !strings.Contains(rw.Body.String(), "<p>error 404</p>") {
			t.Errorf("%s %s: no error page\n%s", c.method, c.target, rw.Body)
		}
		if c.dir == "" {
			continue
		}
		if method, pattern, value := kit.Seen(c.dir, c.name); method != c.seenMethod || pattern != c.pattern || value != c.value {
			t.Errorf("%s %s: %s's middleware saw %s %q %s=%q", c.method, c.target, c.dir, method, pattern, c.name, value)
		}
	}
	if n := admin.Exported.Load() - exported; n != 0 {
		t.Errorf("the endpoint ran %d times", n)
	}
}

// A form post in another spelling and the other form takes two redirects,
// each keeping the method, the body and the query, then is served; the
// checks before the chain hold on the second hop.
func TestFormPostThroughBothRedirects(t *testing.T) {
	h := hidden.Handler()
	post := func(target string, header ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, target, strings.NewReader("Title=a"))
		r.AddCookie(&http.Cookie{Name: "user", Value: "ann"})
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		for i := 0; i < len(header); i += 2 {
			r.Header.Set(header[i], header[i+1])
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	target := "/admin/%70osts/new/?_form=adminPosts.create&x=1"
	for i, want := range []int{http.StatusTemporaryRedirect, http.StatusPermanentRedirect, http.StatusSeeOther} {
		rw := post(target)
		if rw.Code != want {
			t.Fatalf("hop %d, %s: %d %v", i, target, rw.Code, rw.Header())
		}
		target = rw.Header().Get("Location")
	}
	if target != "/admin/posts/new?x=1" {
		t.Errorf("served, to %q", target)
	}
	if rw := post("/admin/posts/new/?_form=adminPosts.create", "Sec-Fetch-Site", "cross-site"); rw.Code != http.StatusForbidden {
		t.Errorf("the second hop, cross-site: %d", rw.Code)
	}
}
