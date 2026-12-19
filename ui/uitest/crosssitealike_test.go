package uitest

import (
	"fmt"
	"maps"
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

// unsafeMethods are the methods of the tables below: every unsafe method a
// browser sends, and a token of no standard method.
var unsafeMethods = []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, "PROPFIND"}

// Security: a browser's request with an unsafe method from another site
// or origin gets one answer wherever it is refused, status, headers but
// Date and body alike: at every address of a route tree, with a chain
// above it or none (a page, a parameter page, the other slash form, a
// path that names nothing, another spelling of a path, a form post, an
// upload hook, a page data request, a protected endpoint, an open endpoint
// for a method it does not list), at the framework's own endpoints
// (endpointAddresses) with the runtime's header or without, and at the
// files it serves (fileAddresses: the runtime's modules, a view, a code
// module, pages.js, exprs.js, the service worker, a file set, a name of
// none), for every unsafe method: the refusal comes before the method's
// check and before the name's. So no refusal tells one kind of address or
// method from another; TestSameOriginKeepsItsAnswer is the control. A path
// a redirect rule of ui.Rules matches is not among them: it is the
// application's rule, which answers every request
// (TestRulesRedirectAnswersEveryRequest); the 307 to another spelling,
// which the framework makes, is.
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
	data := append([]string{"X-Templstack-Data", "1"}, runtimeHeaders...)
	addresses := map[string]siteAddress{
		"page":                  {refresh.Handler(), "/", nil},
		"guarded page":          {refresh.Handler(), "/guarded", nil},
		"other slash form":      {refresh.Handler(), "/guarded/", nil},
		"other spelling":        {refresh.Handler(), "/guarded//export", nil},
		"nothing":               {refresh.Handler(), "/nothing", nil},
		"guarded nothing":       {refresh.Handler(), "/guarded/nothing", nil},
		"form post":             {refresh.Handler(), "/?_form=refresh.note", nil},
		"form post, runtime":    {refresh.Handler(), "/?_form=refresh.note", []string{"X-Templstack-Request", "1"}},
		"form post at nothing":  {refresh.Handler(), "/nothing?_form=refresh.note", nil},
		"upload hook":           {refresh.Handler(), "/?_form=refresh.note&_upload=start", runtimeHeaders},
		"page data":             {refresh.Handler(), "/", data},
		"page data, no runtime": {refresh.Handler(), "/", []string{"X-Templstack-Data", "1"}},
		"protected endpoint":    {refresh.Handler(), "/submit", nil},
		"guarded endpoint":      {refresh.Handler(), "/guarded/export", nil},
		"open endpoint, PUT":    {refresh.Handler(), "/hook", nil},
		"no chain, page":        {slashed.Handler(), "/", nil},
		"no chain, parameter":   {slashed.Handler(), "/items/7", nil},
		"no chain, rest":        {slashed.Handler(), "/files/a/b", nil},
		"no chain, nothing":     {slashed.Handler(), "/nothing/here", nil},
		"no chain, form post":   {slashed.Handler(), "/items/7?_form=nothing.here", nil},
	}
	addresses["rules, other spelling"] = siteAddress{ui.Rules(refresh.Handler()), "/guarded//export", nil}
	maps.Copy(addresses, endpointAddresses())
	maps.Copy(addresses, fileAddresses(t))
	var first, firstWhat string
	for fromName, from := range froms {
		for name, a := range addresses {
			for _, method := range unsafeMethods {
				if name == "open endpoint, PUT" && method == http.MethodPost {
					continue
				}
				if fromName == "trusted" && method == http.MethodPost && strings.HasSuffix(name, "endpoint") {
					continue // admitted: TestTrustedOriginReachesOnlyEndpoints
				}
				rw := a.send(method, from)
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
