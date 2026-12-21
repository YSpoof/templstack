package uitest

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"regexp"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// ViewNavigate sends the view navigation of path with reads from the page
// from on screen, as the runtime sends it for a navigation in place that
// the browser renders (browser/navigateView.js post): the page data request
// of PageData with X-Templstack-Navigate: 1 and, read from from's body as
// the runtime reads them from the document (browser/bind.js), the frame
// digest in X-Templstack-Frame, the visitor's tag in X-Templstack-Visitor
// ("" for none), the build in X-Templstack-Page and the head digest in
// X-Templstack-Head (none when from carries none, a csr=false page).
// reads are those the page's view lists for path; the runtime sends each
// set once.
//
// A destination of another head than from's answers the short answer,
// which LoadsDocument reads: the runtime loads the address as a document
// (Get). That is what the runtime gets, so it is what the test gets, also
// where an earlier version returned the page.
//
// When Viewed reports it, the answer is the frame document: the page
// rendered with its region empty, whose Item(i) reads the result of read i
// as PageData's answer does. Any other answer is the one the runtime gets
// instead: the page's answer to its navigation in place (Navigate), whole,
// when the frame digest or the visitor's tag differ from the page's, a read
// failed, a flash waits, or the page fails, redirects or places a form
// behind middleware that did not run (the answer does not say which); a
// redirect answer, which Redirect reads; a refusal as its status, such as
// a guard's 403, as the page's navigation gets it, or 412 for a page on
// screen of another build, on which the runtime reloads the page. The
// runtime takes an answer that is no redirect and does not carry the
// page's build in X-Templstack-Page as a refusal, and navigates through the
// server.
//
// It sends the request whether or not the runtime would make it, which it
// does only for a page whose view it renders (RendersInBrowser, once
// ui.ServerNavigation(false) turned views on, or a page marked ssr=false),
// from a page with a region, to the form of the address the tree answers
// without a redirect: it answers the other form itself, with the redirect
// the server sends. With the default, the page answers the request of
// another page as a POST without X-Templstack-Data. A page on screen that
// announces no build fails the test: the runtime makes no navigation in
// place from it.
func (c *Client) ViewNavigate(from *Answer, path string, reads ...PageRead) *Answer {
	c.t.Helper()
	c.checkPath("uitest.ViewNavigate", path)
	if from == nil {
		c.t.Fatalf("uitest.ViewNavigate: the page on screen is nil")
	}
	shown := shownOf(from.Body)
	if shown.build == "" {
		c.t.Fatalf("uitest.ViewNavigate: the page on screen announces no build: the runtime navigates in place from none")
	}
	body, types, err := pageDataBody(reads)
	if err != nil {
		c.t.Fatalf("uitest.ViewNavigate: %v", err)
	}
	r := c.request(http.MethodPost, path, link.CallRequest, "", body)
	r.Header.Set("X-Templstack-Navigate", "1")
	r.Header.Set("X-Templstack-Data", "1")
	r.Header.Set("X-Templstack-Frame", shown.frame)
	r.Header.Set("X-Templstack-Visitor", shown.visitor)
	r.Header.Set("X-Templstack-Page", shown.build)
	setHead(r, shown)
	a := c.serve(r)
	if !a.Viewed() {
		return a
	}
	token := link.ReadToken(a.Header, a.Body)
	a.items = make([]*Answer, len(reads))
	for i, read := range reads {
		name, key, _, _ := link.ResourceSet(read.resource, read.args) // pageDataBody checked them
		typ, value, ok := render.TableResult(a.Body, token, name, jsontext.Value(key))
		if !ok {
			c.t.Fatalf("uitest.ViewNavigate: the frame document holds no result of read %d", i+1)
		}
		item, err := json.Marshal([]any{typ, value})
		if err != nil {
			c.t.Fatalf("uitest.ViewNavigate: read %d: %v", i+1, err)
		}
		// The answer of the resource's own request that the result stands for.
		header := http.Header{"Content-Type": {"application/json"}}
		a.items[i] = &Answer{Status: http.StatusOK, Header: header, Body: string(item), t: a.t, typ: types[i], item: item, plain: a.plain, local: a.local}
	}
	return a
}

// Viewed reports whether the answer is the frame document of a view
// navigation (ViewNavigate), X-Templstack-View: 1, which the browser
// renders the page's view into.
func (a *Answer) Viewed() bool {
	a.t.Helper()
	return a.Header.Get("X-Templstack-View") == "1"
}

// LoadsDocument reports whether the answer is the short answer to a
// navigation in place (NavigateFrom, ViewNavigate) to a page
// of another head than the one on screen: 204 with the page's build in
// X-Templstack-Page and no redirect. The runtime then loads the address as
// a document, which is what c.Get(path) does. Redirect and Viewed are
// false for it, and it consumed nothing: a flash waits for that load. The
// prefetch's 204 "not fetched ahead" carries no build and answers a
// prefetch only, which uitest never sends: the two cannot be confused.
func (a *Answer) LoadsDocument() bool {
	a.t.Helper()
	return a.Status == http.StatusNoContent && a.Header.Get("X-Templstack-Page") != "" && a.Redirect() == ""
}

// shown is what the runtime reads of the page on screen for a navigation:
// its build, frame digest, visitor's tag and head digest, "" for none.
type shown struct{ build, frame, visitor, head string }

// setHead names the head digest of the page on screen in r, as the runtime
// does (browser/navigateFetch.js navigateHeaders): none when there is none.
func setHead(r *http.Request, s shown) {
	if s.head != "" {
		r.Header.Set("X-Templstack-Head", s.head)
	}
}

var (
	// runtimeTag matches the start tag of the runtime's script element.
	runtimeTag = regexp.MustCompile(render.RuntimeScriptPattern + `(?:[^>"]|"[^"]*")*>`)
	// announced matches an attribute of the framework in such a tag, as
	// the server writes it.
	announced = regexp.MustCompile(` (data-templstack-(?:build|frame|visitor|head))="([^"]*)"`)
)

// absent stands for an attribute an element does not carry: no value the
// server writes holds a NUL.
const absent = "\x00"

// shownOf returns what the runtime reads of body, a page, from its own
// script elements (browser/bind.js): the build if they all announce the
// same non-empty one (readBuild), the frame digest of the one element that
// carries the attribute (readFrame), the visitor's tag if they all announce
// the same, "" for elements without it (readVisitor), the head digest of
// the one element that carries the attribute (readHead). An element's
// attribute written twice counts once, the first, as in a browser.
func shownOf(body string) shown {
	builds, visitors := map[string]bool{}, map[string]bool{}
	var frames, heads []string
	for _, tag := range runtimeTag.FindAllString(body, -1) {
		attrs := map[string]string{}
		for _, m := range announced.FindAllStringSubmatch(tag, -1) {
			if _, twice := attrs[m[1]]; !twice {
				attrs[m[1]] = m[2]
			}
		}
		builds[valueOr(attrs, "data-templstack-build")] = true
		visitors[valueOr(attrs, "data-templstack-visitor")] = true
		if frame, ok := attrs["data-templstack-frame"]; ok {
			frames = append(frames, frame)
		}
		if head, ok := attrs["data-templstack-head"]; ok {
			heads = append(heads, head)
		}
	}
	s := shown{build: sole(builds), visitor: sole(visitors)}
	if len(frames) == 1 {
		s.frame = frames[0]
	}
	if len(heads) == 1 {
		s.head = heads[0]
	}
	return s
}

// valueOr returns the value of the attribute name in attrs, absent when
// they hold none.
func valueOr(attrs map[string]string, name string) string {
	if v, ok := attrs[name]; ok {
		return v
	}
	return absent
}

// sole returns the one value of set, "" when it holds several, none, or
// absent.
func sole(set map[string]bool) string {
	if len(set) != 1 {
		return ""
	}
	for v := range set {
		if v != absent {
			return v
		}
	}
	return ""
}
