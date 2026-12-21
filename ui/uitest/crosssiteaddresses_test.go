package uitest

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/refresh"
)

// siteAddress is an address of the cross-site tables: the handler that
// answers it, the target and the headers its kind of request carries.
type siteAddress struct {
	tree    http.Handler
	target  string
	headers []string
}

// send sends method to a, with the headers of a and then those of from,
// a form body and a session cookie, and returns the answer.
func (a siteAddress) send(method string, from []string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, a.target, strings.NewReader("Text=a"))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	r.AddCookie(&http.Cookie{Name: "refresh", Value: "token"})
	setPairs(r, a.headers)
	setPairs(r, from)
	rw := httptest.NewRecorder()
	a.tree.ServeHTTP(rw, r)
	return rw
}

// runtimeHeaders are the headers of a request of the browser runtime.
var runtimeHeaders = []string{"Content-Type", "application/json", "X-Templstack-Request", "1"}

// endpointAddresses are the framework's endpoints, each POST only.
func endpointAddresses() map[string]siteAddress {
	h := refresh.Handler()
	return map[string]siteAddress{
		"procedure":             {h, "/_templstack/call/nothing.here", runtimeHeaders},
		"procedure, no runtime": {h, "/_templstack/call/nothing.here", nil},
		"shard":                 {h, "/_templstack/shard/nothing.here", runtimeHeaders},
		"resource":              {h, "/_templstack/resource/nothing.here", runtimeHeaders},
		"stream":                {h, "/_templstack/stream/nothing.here", runtimeHeaders},
		"live":                  {h, "/_templstack/live", runtimeHeaders},
		"live names":            {h, "/_templstack/live/names", runtimeHeaders},
		"detach":                {h, "/_templstack/live/detach", runtimeHeaders},
	}
}

// crossSiteFiles is the file set of the tables.
var crossSiteFiles = ui.Files("/crosssite/", fstest.MapFS{"a.txt": {Data: []byte("a")}})

// fileAddresses are the addresses of files the framework serves, GET and
// HEAD only: the runtime's modules in its directory and at their plain
// path, the recover script, pages.js, exprs.js, a page's view and its
// package's code module, the stylesheet's name, the service worker and its
// build module, a file set's file at its hashed and its plain address, and
// a name of none of them, also spelled with an escape. They need
// withPageData, which serves the views.
func fileAddresses(t *testing.T) map[string]siteAddress {
	t.Helper()
	app := fixture.App()
	dir, text := pagesFile(t, New(t, app), "/")
	_, list, _ := strings.Cut(text, "export const views = ")
	var views map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSuffix(list, ";\n")), &views); err != nil || views["/data/guarded"] == "" {
		t.Fatalf("pages.js: %v\n%s", err, text)
	}
	view := dir + views["/data/guarded"]
	member := New(t, app)
	member.SetCookie("member", "1")
	code := regexp.MustCompile(`code-[0-9a-f]{24}\.js`).FindString(member.Get(view).Body)
	if code == "" {
		t.Fatalf("%s names no code module", view)
	}
	worker := refresh.ServiceWorker(refresh.Handler(), ui.Worker{})
	return map[string]siteAddress{
		"runtime module":         {app, dir + "runtime.js", nil},
		"runtime module, plain":  {app, "/_templstack/runtime.js", nil},
		"recover script":         {app, dir + "recover.js", nil},
		"pages.js":               {app, "/_templstack/pages.js", nil},
		"exprs.js":               {app, "/_templstack/exprs.js", nil},
		"view module":            {app, view, nil},
		"code module":            {app, dir + code, nil},
		"stylesheet":             {app, "/_templstack/styles.css", nil},
		"unknown file":           {app, "/_templstack/nothing.js", nil},
		"unknown file, escaped":  {app, "/_templstack/runtime%2Ejs", nil},
		"service worker":         {worker, "/_templstack/serviceWorker.js", nil},
		"service worker's build": {worker, "/_templstack/serviceWorkerBuild.js", nil},
		"file set":               {crossSiteFiles, crossSiteFiles.URL("a.txt"), nil},
		"file set, plain":        {crossSiteFiles, "/crosssite/a.txt", nil},
		"file set, unknown":      {crossSiteFiles, "/crosssite/nothing.txt", nil},
	}
}

// The control of TestCrossSiteRefusalIsOneAnswer: the same framework
// addresses and methods sent from the same origin keep their own answers,
// none of them the cross-site refusal, each error never stored: an
// endpoint's 405 with Allow: POST for another method, a file's 405 with
// Allow: GET, HEAD for any unsafe one (a file set's for a name it lacks
// too), 404 for a name of no file (the fixture has no stylesheet) and for
// a view or code module, which answer another method as one, and the
// 307 to the plain spelling of an escaped one. A POST to an endpoint gets
// the endpoint's own checks.
func TestSameOriginKeepsItsAnswer(t *testing.T) {
	withPageData(t)
	same := []string{"Sec-Fetch-Site", "same-origin", "Origin", "http://example.com"}
	refused := wholeAnswer(endpointAddresses()["procedure"].send(http.MethodPost, []string{"Sec-Fetch-Site", "cross-site"}))
	check := func(what string, rw *httptest.ResponseRecorder, status int, allow string) {
		t.Helper()
		got := wholeAnswer(rw)
		switch {
		case got == refused || rw.Code/100 == 2:
			t.Errorf("%s: %s", what, got)
		case status != 0 && (rw.Code != status || rw.Header().Get("Allow") != allow):
			t.Errorf("%s: %s, want %d with Allow %q", what, got, status, allow)
		case rw.Code >= 400 && rw.Header().Get("Cache-Control") != "no-store":
			t.Errorf("%s may be stored: %s", what, got)
		}
	}
	own := map[string]int{
		"stylesheet":            http.StatusNotFound,
		"view module":           http.StatusNotFound,
		"code module":           http.StatusNotFound,
		"unknown file":          http.StatusNotFound,
		"unknown file, escaped": http.StatusTemporaryRedirect,
	}
	for name, a := range endpointAddresses() {
		for _, method := range unsafeMethods {
			status := http.StatusMethodNotAllowed
			if method == http.MethodPost {
				status = 0 // the endpoint's own checks
			}
			check(fmt.Sprintf("%s %s", method, name), a.send(method, same), status, "POST")
		}
	}
	for name, a := range fileAddresses(t) {
		for _, method := range unsafeMethods {
			status, allow := http.StatusMethodNotAllowed, "GET, HEAD"
			if s, ok := own[name]; ok {
				status, allow = s, ""
			}
			check(fmt.Sprintf("%s %s", method, name), a.send(method, same), status, allow)
		}
	}
}

// A redirect rule of ui.Rules is the application's own: it answers a
// cross-site POST with its status and Location, from another site, a
// foreign Origin or a trusted origin, as it answers any request, so an
// identity provider's form post to a moved open endpoint keeps working.
// Followed, the destination runs its own check: the open endpoint serves
// it, the protected one gives the one 403 but to the trusted origin.
func TestRulesRedirectAnswersEveryRequest(t *testing.T) {
	const trusted = "https://idp.trusted.example"
	if err := ui.TrustOrigin(trusted); err != nil {
		t.Fatal(err)
	}
	h := ui.Rules(refresh.Handler(),
		ui.Rule{Path: "/sso/acs", Redirect: "/hook", Status: http.StatusPermanentRedirect},
		ui.Rule{Path: "/old/submit", Redirect: "/submit", Status: http.StatusPermanentRedirect})
	refused := wholeAnswer(siteAddress{h, "/nothing", nil}.send(http.MethodPost, []string{"Sec-Fetch-Site", "cross-site"}))
	for name, from := range map[string][]string{
		"cross-site":     {"Sec-Fetch-Site", "cross-site"},
		"foreign origin": {"Sec-Fetch-Site", "", "Origin", "https://evil.example"},
		"trusted":        {"Sec-Fetch-Site", "cross-site", "Origin", trusted},
	} {
		for old, to := range map[string]string{"/sso/acs": "/hook", "/old/submit": "/submit"} {
			rw := siteAddress{h, old, nil}.send(http.MethodPost, from)
			if rw.Code != http.StatusPermanentRedirect || rw.Header().Get("Location") != to {
				t.Errorf("%s %s: %s", name, old, wholeAnswer(rw))
				continue
			}
			rw = siteAddress{h, to, nil}.send(http.MethodPost, from)
			switch got := wholeAnswer(rw); {
			case to == "/submit" && name != "trusted":
				if got != refused {
					t.Errorf("%s %s: %s, want the one refusal %s", name, to, got, refused)
				}
			case rw.Code != http.StatusOK:
				t.Errorf("%s %s: %s, want it served", name, to, got)
			}
		}
	}
}
