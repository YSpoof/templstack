package uitest

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/refresh"
	"github.com/yspoof/templstack/ui/uitest/internal/slashed"
)

// wholeAnswer returns the status, every header but Date and the body of
// rw, as one text to compare.
func wholeAnswer(rw *httptest.ResponseRecorder) string {
	h := rw.Header().Clone()
	h.Del("Date")
	return fmt.Sprintf("%d %v %q", rw.Code, h, rw.Body)
}

// Security: a browser's request with an unsafe method from another site
// or origin gets one answer wherever it is refused, status, headers but
// Date and body alike: at every address of a route tree, with a chain
// above it or none (a page, a parameter page, the other slash form, a
// path that names nothing, a form post, an upload hook, a page data
// request, a protected endpoint, an open endpoint for a method it does
// not list), and at the framework's own endpoints (procedure, shard,
// resource, stream, live connection), with the runtime's header or
// without. So no refusal tells one kind of address from another.
func TestCrossSiteRefusalIsOneAnswer(t *testing.T) {
	withPageData(t)
	const trusted = "https://partner.trusted.example"
	if err := ui.TrustOrigin(trusted); err != nil {
		t.Fatal(err)
	}
	froms := map[string][]string{
		"cross-site":     {"Sec-Fetch-Site", "cross-site"},
		"same-site":      {"Sec-Fetch-Site", "same-site"},
		"foreign origin": {"Sec-Fetch-Site", "", "Origin", "https://evil.example"},
		"null origin":    {"Sec-Fetch-Site", "", "Origin", "null"},
		"empty, foreign": {"Sec-Fetch-Site", presentEmpty, "Origin", "https://evil.example"},
		"trusted":        {"Sec-Fetch-Site", "cross-site", "Origin", trusted},
	}
	runtime := []string{"Content-Type", "application/json", "X-Templstack-Request", "1"}
	data := append([]string{"X-Templstack-Data", "1"}, runtime...)
	type address struct {
		tree    http.Handler
		target  string
		headers []string
		post    bool // POST only: another method is no request of this kind
	}
	addresses := map[string]address{
		"page":                  {refresh.Handler(), "/", nil, false},
		"guarded page":          {refresh.Handler(), "/guarded", nil, false},
		"other slash form":      {refresh.Handler(), "/guarded/", nil, false},
		"nothing":               {refresh.Handler(), "/nothing", nil, false},
		"guarded nothing":       {refresh.Handler(), "/guarded/nothing", nil, false},
		"form post":             {refresh.Handler(), "/?_form=refresh.note", nil, false},
		"form post, runtime":    {refresh.Handler(), "/?_form=refresh.note", []string{"X-Templstack-Request", "1"}, false},
		"form post at nothing":  {refresh.Handler(), "/nothing?_form=refresh.note", nil, false},
		"upload hook":           {refresh.Handler(), "/?_form=refresh.note&_upload=start", runtime, false},
		"page data":             {refresh.Handler(), "/", data, false},
		"page data, no runtime": {refresh.Handler(), "/", []string{"X-Templstack-Data", "1"}, false},
		"protected endpoint":    {refresh.Handler(), "/submit", nil, false},
		"guarded endpoint":      {refresh.Handler(), "/guarded/export", nil, false},
		"open endpoint, PUT":    {refresh.Handler(), "/hook", nil, false},
		"no chain, page":        {slashed.Handler(), "/", nil, false},
		"no chain, parameter":   {slashed.Handler(), "/items/7", nil, false},
		"no chain, rest":        {slashed.Handler(), "/files/a/b", nil, false},
		"no chain, nothing":     {slashed.Handler(), "/nothing/here", nil, false},
		"no chain, form post":   {slashed.Handler(), "/items/7?_form=nothing.here", nil, false},
		"procedure":             {refresh.Handler(), "/_templstack/call/nothing.here", runtime, true},
		"procedure, no runtime": {refresh.Handler(), "/_templstack/call/nothing.here", nil, true},
		"shard":                 {refresh.Handler(), "/_templstack/shard/nothing.here", runtime, true},
		"resource":              {refresh.Handler(), "/_templstack/resource/nothing.here", runtime, true},
		"stream":                {refresh.Handler(), "/_templstack/stream/nothing.here", runtime, true},
		"live":                  {refresh.Handler(), "/_templstack/live", runtime, true},
	}
	var first, firstWhat string
	for fromName, from := range froms {
		for name, a := range addresses {
			for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch} {
				if a.post && method != http.MethodPost || name == "open endpoint, PUT" && method == http.MethodPost {
					continue
				}
				if fromName == "trusted" && method == http.MethodPost && strings.HasSuffix(name, "endpoint") {
					continue // admitted: TestTrustedOriginReachesOnlyEndpoints
				}
				r := httptest.NewRequest(method, a.target, strings.NewReader("Text=a"))
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				r.AddCookie(&http.Cookie{Name: "refresh", Value: "token"})
				setPairs(r, a.headers)
				setPairs(r, from)
				rw := httptest.NewRecorder()
				a.tree.ServeHTTP(rw, r)
				what := fmt.Sprintf("%s %s %s", fromName, method, name)
				got := wholeAnswer(rw)
				switch {
				case rw.Code != http.StatusForbidden:
					t.Errorf("%s: %s", what, got)
				case first == "":
					first, firstWhat = got, what
				case got != first:
					t.Errorf("%s: %s\n%s: %s", what, got, firstWhat, first)
				}
			}
		}
	}
	if !strings.Contains(first, "Cache-Control:[no-store]") {
		t.Errorf("the refusal may be stored: %s", first)
	}
}

// emptyFetchSiteAddresses are the addresses of the tests below, each with
// the headers its kind of request carries: a page, a path that names
// nothing, a protected endpoint, an open one, a form post, an upload hook
// and a procedure call.
var emptyFetchSiteAddresses = []struct {
	name, target string
	headers      []string
}{
	{"page", "/", nil},
	{"nothing", "/nothing", nil},
	{"protected endpoint", "/submit", nil},
	{"open endpoint", "/hook", nil},
	{"form post", "/?_form=refresh.note", nil},
	{"upload hook", "/?_form=refresh.note&_upload=start", []string{"Content-Type", "application/json", "X-Templstack-Request", "1"}},
	{"procedure", "/_templstack/call/nothing.here", []string{"Content-Type", "application/json", "X-Templstack-Request", "1"}},
}

// An unsafe request whose Sec-Fetch-Site is present but empty, which no
// browser sends, is one without the header, as http.CrossOriginProtection
// takes it: at every address, with an Origin equal to the Host or none, it
// gets exactly the answer of a client that sends neither header
// (TestNonBrowserClientsPassTheCrossOriginCheck). With a foreign Origin
// the Origin decides: the one 403 everywhere, but at the open endpoint,
// which admits other sites.
func TestEmptyFetchSiteIsNone(t *testing.T) {
	refused, _, _ := crossSend(http.MethodPost, "/", false, "Sec-Fetch-Site", "cross-site")
	want := wholeAnswer(refused)
	for _, a := range emptyFetchSiteAddresses {
		none, noneChain, noneEndpoint := crossSend(http.MethodPost, a.target, false, append(append([]string{}, a.headers...), "Sec-Fetch-Site", "", "Origin", "")...)
		for _, origin := range []string{"http://example.com", ""} {
			rw, chain, endpoint := crossSend(http.MethodPost, a.target, false, append(append([]string{}, a.headers...), "Sec-Fetch-Site", presentEmpty, "Origin", origin)...)
			if got := wholeAnswer(rw); got != wholeAnswer(none) || chain != noneChain || endpoint != noneEndpoint {
				t.Errorf("%s, Origin %q: %s, the chain ran %t, an endpoint %t\nwithout the header: %s, %t, %t", a.name, origin, got, chain, endpoint, wholeAnswer(none), noneChain, noneEndpoint)
			}
		}
		rw, chain, endpoint := crossSend(http.MethodPost, a.target, false, append(append([]string{}, a.headers...), "Sec-Fetch-Site", presentEmpty, "Origin", "https://evil.example")...)
		if a.name == "open endpoint" {
			if rw.Code != http.StatusOK || !chain || !endpoint {
				t.Errorf("%s, a foreign Origin: %d %q, the chain ran %t, the endpoint %t", a.name, rw.Code, rw.Body, chain, endpoint)
			}
			continue
		}
		if got := wholeAnswer(rw); got != want || chain || endpoint {
			t.Errorf("%s, a foreign Origin: %s, the chain ran %t, an endpoint %t\nwant %s", a.name, got, chain, endpoint, want)
		}
	}
}

// A client that is no browser, sending neither Sec-Fetch-Site nor Origin,
// as an API client, passes the cross-origin check at every address: each
// answers what a same-origin request gets.
func TestNonBrowserClientsPassTheCrossOriginCheck(t *testing.T) {
	want := map[string]struct {
		status        int
		chain, served bool
	}{
		"page":               {http.StatusMethodNotAllowed, true, false},
		"nothing":            {http.StatusNotFound, true, false},
		"protected endpoint": {http.StatusOK, true, true},
		"open endpoint":      {http.StatusOK, true, true},
		"form post":          {http.StatusSeeOther, true, false},
		"upload hook":        {http.StatusBadRequest, false, false}, // the hook's own check, past the 403
		"procedure":          {http.StatusNotFound, false, false},
	}
	for _, a := range emptyFetchSiteAddresses {
		pairs := append(append([]string{}, a.headers...), "Sec-Fetch-Site", "", "Origin", "")
		rw, chain, endpoint := crossSend(http.MethodPost, a.target, false, pairs...)
		if w := want[a.name]; rw.Code != w.status || chain != w.chain || endpoint != w.served {
			t.Errorf("%s: %d %q, the chain ran %t, an endpoint %t, want %+v", a.name, rw.Code, rw.Body, chain, endpoint, w)
		}
	}
}
