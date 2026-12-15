package ui

import (
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

// nextHandler stands for the handler behind the rules: it answers 200 with
// "next" and its own X-Next header.
var nextHandler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("X-Next", "1")
	fmt.Fprint(w, "next")
})

// ruleRequest returns a request for target as a server reads it from the
// request line, so escapes and raw bytes stay as written.
func ruleRequest(t *testing.T, method, target string) *http.Request {
	t.Helper()
	u, err := url.ParseRequestURI(target)
	if err != nil {
		t.Fatalf("%s: %v", target, err)
	}
	r := httptest.NewRequest(method, "/", nil)
	r.URL, r.RequestURI = u, target
	return r
}

func serveRules(t *testing.T, h http.Handler, method, target string, header ...string) *httptest.ResponseRecorder {
	t.Helper()
	r := ruleRequest(t, method, target)
	for i := 0; i+1 < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	return rec
}

// TestRuleDestinations: the destinations of testdata/rules.json, the
// requests no rule matches, those redirected to their canonical spelling
// first, and the 414 of a destination the request makes
// longer than the destination rule allows.
func TestRuleDestinations(t *testing.T) {
	var table struct {
		Admitted  []string `json:"admitted"`
		Redirects []struct {
			Pattern     string `json:"pattern"`
			Destination string `json:"destination"`
			Path        string `json:"path"`
			Query       string `json:"query"`
			Pad         int    `json:"pad"` // letters a added to the query
			Want        string `json:"want"`
			WantPad     int    `json:"wantPad"` // letters a added to want
		} `json:"redirects"`
	}
	data, err := os.ReadFile("testdata/rules.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	for _, origin := range table.Admitted {
		if err := AllowRedirect(origin); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range table.Redirects {
		h := Rules(nextHandler, Rule{Path: c.Pattern, Redirect: c.Destination, Status: http.StatusPermanentRedirect})
		target, want := c.Path, c.Want+strings.Repeat("a", c.WantPad)
		if query := c.Query + strings.Repeat("a", c.Pad); query != "" {
			target += "?" + query
		}
		rec := serveRules(t, h, http.MethodGet, target)
		got := rec.Header().Get("Location")
		switch {
		case rec.Code == http.StatusRequestURITooLong && rec.Body.String() == "414 URI Too Long\n":
			got = "414"
		case rec.Code == http.StatusOK && rec.Body.String() == "next":
			got = "no match"
		case rec.Code == http.StatusTemporaryRedirect: // to the canonical spelling, before any rule
			got = "canonical " + got
		case rec.Code != http.StatusPermanentRedirect:
			got = fmt.Sprintf("%d %q", rec.Code, rec.Body)
		}
		if got != want {
			t.Errorf("%s -> %s, GET %.80s: %.80s, want %.80s", c.Pattern, c.Destination, target, got, want)
		}
	}
}

// rulesPanic returns the panic of Rules over rules, "" for none.
func rulesPanic(rules ...Rule) (msg string) {
	defer func() {
		if v := recover(); v != nil {
			msg = fmt.Sprint(v)
		}
	}()
	Rules(nextHandler, rules...)
	return ""
}

// TestRulesRefused: every rule Rules cannot apply panics, naming the rule
// and what is wrong.
func TestRulesRefused(t *testing.T) {
	if err := AllowRedirect("https://pay.example"); err != nil {
		t.Fatal(err)
	}
	redirect := func(path, to string) Rule { return Rule{Path: path, Redirect: to, Status: 308} }
	header := func(name, value string) Rule {
		return Rule{Path: "/docs/", Header: http.Header{name: {value}}}
	}
	for _, c := range []struct {
		rules []Rule
		want  []string
	}{
		{[]Rule{{Path: "/old", Redirect: "/new"}}, []string{`rule 1 (Path "/old")`, "301, 302, 303, 307 or 308"}},
		{[]Rule{{Path: "/old", Redirect: "/new", Status: 200}}, []string{`"/old"`, "Status 200"}},
		{[]Rule{{Path: "/old", Redirect: "/new", Status: 308, Header: http.Header{"X-A": {"1"}}}}, []string{`"/old"`, "either"}},
		{[]Rule{{Path: "/old"}}, []string{`"/old"`, "either"}},
		{[]Rule{{Path: "/old", Status: 308, Header: http.Header{"X-A": {"1"}}}}, []string{`"/old"`, "Status goes with Redirect"}},
		{[]Rule{redirect("/_templstack/old", "/new")}, []string{`"/_templstack/old"`, "/_templstack/"}},
		{[]Rule{redirect("/_templstack", "/new")}, []string{`"/_templstack"`, "framework"}},
		{[]Rule{header("X-A", "1"), {Path: "/%5Ftemplstack/", Header: http.Header{"X-A": {"1"}}}}, []string{`rule 2 (Path "/%5Ftemplstack/")`, "framework"}},
		{[]Rule{redirect("GET /old", "/new")}, []string{`"GET /old"`, "without method or host"}},
		{[]Rule{redirect("example.com/old", "/new")}, []string{`"example.com/old"`, "without method or host"}},
		{[]Rule{redirect("/a/{x", "/new")}, []string{`"/a/{x"`, "bad wildcard"}},
		{[]Rule{redirect("/a/{x}", "/n"), redirect("/{y}/b", "/m")}, []string{`rule 2 (Path "/{y}/b")`, "/a/{x}", "conflicts"}},
		{[]Rule{redirect("/a", "/n"), redirect("/a", "/m")}, []string{`rule 2 (Path "/a")`, "conflicts"}},
		{[]Rule{redirect("/blog/{rest...}", "/posts/{slug}")}, []string{`"/blog/{rest...}"`, "slug"}},
		{[]Rule{redirect("/blog/{rest...}", "/posts/{rest}")}, []string{"otherwise than Path"}},
		{[]Rule{redirect("/blog/{id}", "/posts/{id...}")}, []string{"otherwise than Path"}},
		{[]Rule{redirect("/blog/{rest...}", "/posts/{rest...}/x")}, []string{"after the rest wildcard"}},
		{[]Rule{redirect("/blog/{id}", "/posts?id={id}")}, []string{"outside its path"}},
		{[]Rule{redirect("/blog/{id}", "/posts#{id}")}, []string{"outside its path"}},
		{[]Rule{redirect("/blog/{id}", "https://{id}.pay.example/")}, []string{"outside its path"}},
		{[]Rule{redirect("/blog/{id}", "https://pay.example{id}")}, []string{"outside its path"}},
		{[]Rule{redirect("/blog/{id}", "/posts/{id")}, []string{"without its }"}},
		{[]Rule{redirect("/blog/{id}", "/posts/id}")}, []string{"without its {"}},
		{[]Rule{redirect("/blog/{id}", "/posts/{$}")}, []string{"wildcard $"}},
		{[]Rule{redirect("/x/{x}", "//evil.example/{x}")}, []string{`"/x/{x}"`, "no redirect destination"}},
		{[]Rule{redirect("/x/{x}", "javascript:{x}")}, []string{`"/x/{x}"`, "no redirect destination"}},
		{[]Rule{redirect("/x/{x}", "{x}")}, []string{"no redirect destination"}},
		{[]Rule{redirect("/x/{rest...}", "{rest...}")}, []string{"no redirect destination"}},
		{[]Rule{redirect("/x", "/a b")}, []string{"no redirect destination"}},
		// A destination path in another spelling would loop through the
		// redirect to the canonical one: /a -> /%61 -> /a.
		{[]Rule{redirect("/a", "/%61")}, []string{`rule 1 (Path "/a")`, "canonical spelling", `"/a"`}},
		{[]Rule{redirect("/a/", "/a//")}, []string{`"/a/"`, "canonical spelling", `write "/a/"`}},
		{[]Rule{redirect("/x/{id}", "/caf%c3%a9/{id}?q=%c3")}, []string{"canonical spelling", `write "/caf%C3%A9/{id}?q=%c3"`}},
		{[]Rule{redirect("/x", "/a%zz")}, []string{`"/x"`, "malformed escape"}},
		{[]Rule{redirect("/x", "/a%")}, []string{"malformed escape"}},
		{[]Rule{redirect("/x/{x}", "https://other.example/{x}")}, []string{`"/x/{x}"`, "https://other.example", "ui.AllowRedirect"}},
		{[]Rule{header("Cache-Control", "public, max-age=600")}, []string{`"/docs/"`, "Cache-Control"}},
		{[]Rule{header("cache-control", "no-store")}, []string{"Cache-Control"}},
		{[]Rule{header("X-Templstack-Page", "x")}, []string{`"/docs/"`, "X-Templstack-Page"}},
		{[]Rule{header("x-templstack-navigate", "1")}, []string{"X-Templstack-Navigate"}},
		// Cache directives for CDNs (RFC 9213's targeted fields, and older
		// ones) take the place of the page's private Cache-Control there.
		{[]Rule{header("CDN-Cache-Control", "public, max-age=600")}, []string{`"/docs/"`, "Cdn-Cache-Control"}},
		{[]Rule{header("Cloudflare-CDN-Cache-Control", "max-age=600")}, []string{"Cloudflare-Cdn-Cache-Control"}},
		{[]Rule{header("ExampleCDN-Cache-Control", "max-age=600")}, []string{"Examplecdn-Cache-Control"}},
		{[]Rule{header("Surrogate-Control", "max-age=600")}, []string{"Surrogate-Control"}},
		{[]Rule{header("Edge-Control", "cache-maxage=600")}, []string{"Edge-Control"}},
		{[]Rule{header("Content-Type", "text/plain")}, []string{"Content-Type"}},
		{[]Rule{header("Content-Location", "/docs/")}, []string{"Content-Location"}},
		{[]Rule{header("ETag", `"1"`)}, []string{"Etag"}},
		{[]Rule{header("Set-Cookie", "a=1")}, []string{"Set-Cookie"}},
		{[]Rule{header("Location", "/x")}, []string{"Location"}},
		{[]Rule{header("Vary", "Cookie")}, []string{"Vary"}},
		{[]Rule{header("Transfer-Encoding", "chunked")}, []string{"Transfer-Encoding"}},
		{[]Rule{header("TE", "trailers")}, []string{"Te"}},
		{[]Rule{header("X-A", "1\r\nSet-Cookie: a=1")}, []string{`"/docs/"`, "X-A", "CR, LF or NUL"}},
		{[]Rule{header("X-A", "1\x00")}, []string{"X-A", "CR, LF or NUL"}},
		{[]Rule{header("", "1")}, []string{`header ""`}},
		{[]Rule{header("X A", "1")}, []string{`header "X A"`}},
		{[]Rule{{Path: "/docs/", Header: http.Header{"X-A": {}}}}, []string{"X-A", "no value"}},
	} {
		got := rulesPanic(c.rules...)
		if got == "" {
			t.Errorf("%+v: no panic, want %q", c.rules, c.want)
			continue
		}
		for _, want := range c.want {
			if !strings.Contains(got, want) {
				t.Errorf("%+v: panic %q, want it to hold %q", c.rules, got, want)
			}
		}
	}
	for _, rule := range []Rule{
		header("Content-Security-Policy", "default-src 'self'"),
		header("x-robots-tag", "noindex"),
		header("Strict-Transport-Security", "max-age=63072000"),
		header("Content-Language", "de"),
		header("Content-Disposition", "attachment"),
		redirect("/x/{x}", "https://pay.example/{x}?a=1#b"),
		redirect("/p/{id}/{rest...}", "/q/v{id}/{rest...}#top"),
		redirect("/x", "/caf%C3%A9"),
		redirect("/y", "/a$b/a%24b"),
		redirect("/z", "https://pay.example/%61//b"), // another origin's path is its own
		{Path: "/a", Redirect: "/b", Status: 301},
		{Path: "/a", Redirect: "/b", Status: 302},
		{Path: "/a", Redirect: "/b", Status: 303},
		{Path: "/a", Redirect: "/b", Status: 307},
	} {
		if got := rulesPanic(rule); got != "" {
			t.Errorf("%+v: panic %q", rule, got)
		}
	}
	// A header rule may share its pattern with a redirect rule or another
	// header rule.
	if got := rulesPanic(header("X-A", "1"), header("X-B", "2"), redirect("/docs/", "/manual/")); got != "" {
		t.Errorf("shared patterns: panic %q", got)
	}
}

// TestRuleLoops: a redirect that comes back to a rule it passed, followed
// from each rule's sample destination, panics naming the rules; chains and
// destinations no rule matches do not.
func TestRuleLoops(t *testing.T) {
	if err := AllowRedirect("https://pay.example"); err != nil {
		t.Fatal(err)
	}
	redirect := func(path, to string) Rule { return Rule{Path: path, Redirect: to, Status: 308} }
	for _, c := range []struct {
		rules []Rule
		want  string
	}{
		{[]Rule{redirect("/{rest...}", "/new/{rest...}")}, `redirect loop: rule 1 (Path "/{rest...}") -> rule 1`},
		{[]Rule{redirect("/old", "/old?x=1")}, `redirect loop: rule 1 (Path "/old") -> rule 1`},
		{[]Rule{redirect("/a", "/b"), redirect("/b", "/a")}, `redirect loop: rule 1 (Path "/a") -> rule 2 (Path "/b") -> rule 1`},
		{[]Rule{redirect("/a", "/b"), redirect("/b", "/c/x"), redirect("/c/{id}", "/b")}, `rule 2 (Path "/b") -> rule 3 (Path "/c/{id}") -> rule 2`},
		{[]Rule{redirect("/docs/", "/docs/intro")}, `rule 1 (Path "/docs/") -> rule 1`},
	} {
		if got := rulesPanic(c.rules...); !strings.Contains(got, c.want) {
			t.Errorf("%+v: panic %q, want it to hold %q", c.rules, got, c.want)
		}
	}
	for _, rules := range [][]Rule{
		{redirect("/a", "/b"), redirect("/b", "/c"), redirect("/c", "/d")},
		{redirect("/blog/{rest...}", "/posts/{rest...}"), redirect("/posts/latest", "/posts/3")},
		{redirect("/docs", "/docs/"), redirect("/old/{x}", "/old/{x}/")},
		{redirect("/x", "https://pay.example/x")},
	} {
		if got := rulesPanic(rules...); got != "" {
			t.Errorf("%+v: panic %q", rules, got)
		}
	}
}

// TestRulesOrder: what reaches the handler untouched, the order of header
// and redirect rules, and rules over the handler's pages.
// TestRulesBesideAFileServer: a file server beside the tree cleans a path
// with an encoded slash alone as a segment and serves the file; the header
// rules apply to it all the same.
func TestRulesBesideAFileServer(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(dir+"/x.html", []byte("file"), 0o600); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir(dir))))
	mux.Handle("/", nextHandler)
	h := Rules(mux, Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}}})
	for _, target := range []string{"/static/x.html", "/static/%2F/x.html"} {
		rec := serveRules(t, h, "GET", target)
		if rec.Code != 200 || rec.Body.String() != "file" || rec.Header().Get("X-Robots-Tag") != "noindex" {
			t.Errorf("GET %s: %d %q, X-Robots-Tag %q; want 200 file noindex", target, rec.Code, rec.Body, rec.Header().Get("X-Robots-Tag"))
		}
	}
}

// TestCanonicalPathTable: canonicalPath gives the spellings of
// browser/testdata/canonical.json, which the browser's canonicalPath
// (browser/navigateRules.js) is tested against too.
func TestCanonicalPathTable(t *testing.T) {
	data, err := os.ReadFile("../browser/testdata/canonical.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Path      string `json:"path"`
		Canonical string `json:"canonical"`
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) < 20 {
		t.Fatalf("%d cases, want at least 20", len(cases))
	}
	for _, c := range cases {
		if got := canonicalPath(c.Path); got != c.Canonical {
			t.Errorf("canonicalPath(%q) = %q, want %q", c.Path, got, c.Canonical)
		}
	}
}

// TestHeaderRuleEscapedSlashEnd: a header rule for one path, {$}, also
// applies to that path followed by a segment that is an encoded slash alone,
// which the mux reads as the end of the path.
func TestHeaderRuleEscapedSlashEnd(t *testing.T) {
	h := Rules(nextHandler,
		Rule{Path: "/x/{$}", Header: http.Header{"X-Exact": {"1"}}},
		Rule{Path: "/{$}", Header: http.Header{"X-Root": {"1"}}},
		Rule{Path: "/x/", Header: http.Header{"X-Prefix": {"1"}}},
	)
	for _, c := range []struct{ target, exact, root, prefix string }{
		{"/x/", "1", "", "1"},
		{"/x/%2F", "1", "", "1"},
		{"/", "", "1", ""},
		{"/%2F", "", "1", ""},
	} {
		rec := serveRules(t, h, "GET", c.target)
		if got := [3]string{rec.Header().Get("X-Exact"), rec.Header().Get("X-Root"), rec.Header().Get("X-Prefix")}; got != [3]string{c.exact, c.root, c.prefix} {
			t.Errorf("GET %s: X-Exact, X-Root, X-Prefix %q; want %q", c.target, got, [3]string{c.exact, c.root, c.prefix})
		}
	}
}

// TestHeaderRuleBesideMux: an application's mux beside the tree serves
// /admin/%2F through its pattern /admin/{$}; the header rule for that path
// covers the page it serves.
func TestHeaderRuleBesideMux(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/admin/{$}", func(w http.ResponseWriter, _ *http.Request) {
		fmt.Fprint(w, "admin")
	})
	h := Rules(mux, Rule{Path: "/admin/{$}", Header: http.Header{"X-Frame-Options": {"DENY"}}})
	rec := serveRules(t, h, "GET", "/admin/%2F")
	if rec.Code != http.StatusOK || rec.Body.String() != "admin" {
		t.Fatalf("GET /admin/%%2F: %d %q; want the admin page", rec.Code, rec.Body.String())
	}
	if got := rec.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Errorf("GET /admin/%%2F: X-Frame-Options %q; want DENY", got)
	}
}

// TestRulesWithoutPath: a request without a path, as CONNECT host:port,
// goes to the handler untouched: there is no spelling to redirect.
func TestRulesWithoutPath(t *testing.T) {
	h := Rules(nextHandler, Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}}})
	r := httptest.NewRequest(http.MethodConnect, "/", nil)
	r.URL, r.RequestURI = &url.URL{Host: "example.com:443"}, "example.com:443"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, r)
	if rec.Code != 200 || rec.Body.String() != "next" || rec.Header().Get("Location") != "" || rec.Header().Get("X-Robots-Tag") != "" {
		t.Errorf("CONNECT: %d %q, Location %q, X-Robots-Tag %q; want the handler's answer", rec.Code, rec.Body, rec.Header().Get("Location"), rec.Header().Get("X-Robots-Tag"))
	}
}

// TestRulesBesideOtherHandlers: the composition of docs/routing.md, a mux
// with a route of the application beside the tree, behind rules. Another
// spelling of the plain route's path does not reach it without the rules:
// the rules redirect it to the canonical one, which they then apply to.
func TestRulesBesideOtherHandlers(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "file") })
	mux.Handle("/", nextHandler) // the tree
	h := Rules(mux,
		Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
		Rule{Path: "/old", Redirect: "/healthz", Status: 308},
	)
	for _, c := range []struct {
		target, location, robots, body string
		status                         int
	}{
		{"/healthz", "", "noindex", "ok", 200},
		{"/%68ealthz", "/healthz", "", "", 307},
		{"/static/x.html", "", "noindex", "file", 200},
		{"/%73tatic/x.html", "/static/x.html", "", "", 307},
		{"/old", "/healthz", "noindex", "", 308},
		{"/%6Fld?q=1", "/old?q=1", "", "", 307},
	} {
		rec := serveRules(t, h, "GET", c.target)
		if rec.Code != c.status || rec.Header().Get("Location") != c.location || rec.Header().Get("X-Robots-Tag") != c.robots ||
			c.body != "" && rec.Body.String() != c.body {
			t.Errorf("GET %s: %d, Location %q, X-Robots-Tag %q, %q; want %d %q %q %q", c.target, rec.Code,
				rec.Header().Get("Location"), rec.Header().Get("X-Robots-Tag"), rec.Body, c.status, c.location, c.robots, c.body)
		}
	}
}

func TestRulesOrder(t *testing.T) {
	h := Rules(nextHandler,
		Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}, "X-Frame-Options": {"SAMEORIGIN"}}},
		Rule{Path: "/admin/", Header: http.Header{"X-Frame-Options": {"DENY"}}},
		Rule{Path: "/next/", Header: http.Header{"X-Next": {"rule"}}},
		Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: 308},
		Rule{Path: "/feed/", Redirect: "/all", Status: 302},
		Rule{Path: "/feed/rss", Redirect: "/rss", Status: 301},
		Rule{Path: "/about", Redirect: "/team", Status: 307},
		Rule{Path: "/docs/", Redirect: "/manual/", Status: 308},
	)
	for _, c := range []struct {
		method, target string
		status         int
		location       string
		robots         string // X-Robots-Tag
		frame          string // the values of X-Frame-Options
	}{
		{"GET", "/blog/a/b", 308, "/posts/a/b", "noindex", "SAMEORIGIN"},
		{"GET", "/feed/rss", 301, "/rss", "noindex", "SAMEORIGIN"},
		{"GET", "/feed/other", 302, "/all", "noindex", "SAMEORIGIN"},
		{"GET", "/about", 307, "/team", "noindex", "SAMEORIGIN"},
		{"GET", "/admin/users", 200, "", "noindex", "DENY"},
		{"GET", "/docs", 200, "", "noindex", "SAMEORIGIN"},
		// A path holding an encoded slash, backslash or NUL, or an escaped dot
		// segment, gets the header rules, matched on its segments, but no
		// redirect rule: a wildcard value never holds a separator the client
		// hid.
		{"GET", "/old/%2Fevil.example", 200, "", "noindex", "SAMEORIGIN"},
		{"GET", "/docs/a%2Fb", 200, "", "noindex", "SAMEORIGIN"},
		{"GET", "/blog/a%5Cb", 200, "", "noindex", "SAMEORIGIN"},
		{"GET", "/admin/a%2Fb", 200, "", "noindex", "DENY"},
		{"GET", "/admin/%2E%2E", 200, "", "noindex", "DENY"},
		{"GET", "/admin%2Fusers", 200, "", "noindex", "SAMEORIGIN"}, // one segment, not under /admin/
		{"GET", "/a/b%00c", 200, "", "noindex", "SAMEORIGIN"},
		// So does a segment that is an encoded slash alone, which the tree's
		// mux would take for the end of the path; a handler beside the tree
		// may serve it.
		{"GET", "/%2F", 200, "", "noindex", "SAMEORIGIN"},
		{"GET", "/feed/%2F/rss", 200, "", "noindex", "SAMEORIGIN"},
		// The request target * and the framework's paths go to the handler
		// untouched.
		{"OPTIONS", "*", 200, "", "", ""},
		{"GET", "/_templstack/runtime.js", 200, "", "", ""},
		{"GET", "/_templstack", 200, "", "", ""},
		// A path not in its canonical spelling, unclean ones included, is
		// redirected to it before any rule or the handler sees it, as the
		// generated handler redirects it; the canonical request then gets
		// the rules.
		{"POST", "//blog/a", 307, "/blog/a", "", ""},
		{"GET", "/blog/../about", 307, "/about", "", ""},
		{"GET", "/blog//a", 307, "/blog/a", "", ""},
		{"GET", "/%5Ftemplstack/runtime.js", 307, "/_templstack/runtime.js", "", ""},
		{"GET", "/%5ftemplstack", 307, "/_templstack", "", ""},
		{"GET", "/%61bout", 307, "/about", "", ""},
		{"GET", "/%61dmin/users?x=1", 307, "/admin/users?x=1", "", ""},
		{"GET", "/blog/%61", 307, "/blog/a", "", ""},
		{"GET", "/blog/%2e%2e/about", 307, "/blog/%2E%2E/about", "", ""},
	} {
		rec := serveRules(t, h, c.method, c.target)
		frame := strings.Join(rec.Header().Values("X-Frame-Options"), ",")
		if rec.Code != c.status || rec.Header().Get("Location") != c.location ||
			rec.Header().Get("X-Robots-Tag") != c.robots || frame != c.frame {
			t.Errorf("%s %s: %d, Location %q, X-Robots-Tag %q, X-Frame-Options %q; want %d %q %q %q",
				c.method, c.target, rec.Code, rec.Header().Get("Location"), rec.Header().Get("X-Robots-Tag"), frame,
				c.status, c.location, c.robots, c.frame)
		}
		if c.status == 200 && rec.Body.String() != "next" {
			t.Errorf("%s %s: body %q, want the handler's", c.method, c.target, rec.Body)
		}
	}
	// The handler may replace a rule's header.
	if got := serveRules(t, h, "GET", "/next/x").Header().Values("X-Next"); !slices.Equal(got, []string{"1"}) {
		t.Errorf("X-Next %q, want the handler's 1", got)
	}
}

// TestRuleAnswers: a redirect rule answers as a page that redirects, with
// the headers of the header rules of its path.
func TestRuleAnswers(t *testing.T) {
	h := Rules(nextHandler,
		Rule{Path: "/", Header: http.Header{"Strict-Transport-Security": {"max-age=63072000"}}},
		Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: 308},
	)
	navigate := []string{navigateHeader, "1"}
	for _, c := range []struct {
		method   string
		header   []string
		status   int
		location string
		redirect string
		page     string
	}{
		{"GET", nil, 308, "/posts/a", "", ""},
		{"HEAD", nil, 308, "/posts/a", "", ""},
		{"GET", navigate, 204, "", "/posts/a", currentBuild()},
		{"HEAD", navigate, 204, "", "/posts/a", currentBuild()},
		{"POST", navigate, 308, "/posts/a", "", ""},
		{"DELETE", nil, 308, "/posts/a", "", ""},
	} {
		rec := serveRules(t, h, c.method, "/blog/a", c.header...)
		got := rec.Header()
		if rec.Code != c.status || got.Get("Location") != c.location || got.Get(redirectHeader) != c.redirect ||
			got.Get(pageHeader) != c.page {
			t.Errorf("%s %v: %d %v; want %d, Location %q, redirect %q, page %q",
				c.method, c.header, rec.Code, got, c.status, c.location, c.redirect, c.page)
		}
		if got.Get("Vary") != navigateHeader || got.Get("Cache-Control") != "private, no-cache" ||
			got.Get("Strict-Transport-Security") != "max-age=63072000" || rec.Body.Len() != 0 {
			t.Errorf("%s %v: headers %v, body %q", c.method, c.header, got, rec.Body)
		}
	}
}

// TestRuleTooLong: a destination that the request's path or query makes
// longer than the destination rule allows answers 414 with the header
// rules' headers, without a log entry: the visitor's doing, not a bug.
func TestRuleTooLong(t *testing.T) {
	log := captureCallLog(t)
	h := Rules(nextHandler,
		Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}}},
		Rule{Path: "/blog/{rest...}", Redirect: "/posts/{rest...}", Status: 308},
	)
	// 1400 two-byte letters, 2800 bytes in the path, 8400 escaped.
	for _, target := range []string{"/blog/" + strings.Repeat("\u00e9", 1400), "/blog/a?q=" + strings.Repeat("a", 4096)} {
		for _, navigate := range []string{"", "1"} {
			rec := serveRules(t, h, http.MethodGet, target, navigateHeader, navigate)
			if rec.Code != http.StatusRequestURITooLong || rec.Header().Get("Location") != "" ||
				rec.Header().Get(redirectHeader) != "" || rec.Header().Get("X-Robots-Tag") != "noindex" {
				t.Errorf("GET %.20s... navigate %q: %d %v", target, navigate, rec.Code, rec.Header())
			}
		}
	}
	if log.Len() != 0 {
		t.Errorf("logged %q", log)
	}
	// A rule whose own text is too long is refused when it is made.
	if got := rulesPanic(Rule{Path: "/old", Redirect: "/" + strings.Repeat("a", 4096), Status: 308}); !strings.Contains(got, "no redirect destination") {
		t.Errorf("a 4097-byte destination: panic %q", got)
	}
}

// TestRulePolicyDigest: a header rule's Content-Security-Policy or
// X-Frame-Options counts in the head digest of the pages it covers, so a
// page under another policy loads as a document.
func TestRulePolicyDigest(t *testing.T) {
	page := Page(func(*http.Request) templ.Component { return layoutPage("A", "one") })
	for _, name := range []string{"Content-Security-Policy", "X-Frame-Options"} {
		h := Rules(page, Rule{Path: "/admin/", Header: http.Header{name: {"DENY"}}})
		digest := func(target string) string {
			t.Helper()
			rec := serveRules(t, h, "GET", target)
			m := headAttr.FindStringSubmatch(rec.Body.String())
			want := "DENY"
			if target == "/" {
				want = ""
			}
			if m == nil || rec.Header().Get(name) != want {
				t.Fatalf("%s %s: %v, no digest or header in %q", name, target, rec.Header(), rec.Body)
			}
			return m[1]
		}
		if home, admin := digest("/"), digest("/admin/users"); home == admin {
			t.Errorf("%s: digest %s for both pages, want the policy in /admin/users's", name, home)
		}
		if digest("/admin/users") != digest("/admin/") {
			t.Errorf("%s: two pages under one policy have different digests", name)
		}
	}
}

// TestRuleHeaderOnHandlerAnswers: a header rule's header is on every answer
// of the wrapped handler for its paths: its 404 and its own redirect to a
// path with a trailing slash.
func TestRuleHeaderOnHandlerAnswers(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("/docs/", nextHandler)
	h := Rules(mux, Rule{Path: "/", Header: http.Header{"X-Robots-Tag": {"noindex"}}})
	for _, c := range []struct {
		target   string
		status   int
		location string
	}{
		{"/nothing", 404, ""},
		{"/docs", 307, "/docs/"},
		{"/docs/intro", 200, ""},
	} {
		rec := serveRules(t, h, "GET", c.target)
		if rec.Code != c.status || rec.Header().Get("Location") != c.location || rec.Header().Get("X-Robots-Tag") != "noindex" {
			t.Errorf("%s: %d %v, want %d to %q with X-Robots-Tag", c.target, rec.Code, rec.Header(), c.status, c.location)
		}
	}
}
