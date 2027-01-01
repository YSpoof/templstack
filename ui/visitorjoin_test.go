package ui

import (
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The visitor check and the runtime together, over HTTP: a tab here sends
// and reads the headers under the names browser/visitor.js and
// browser/stale.js have, and takes a new tag by their rules. What the
// runtime does with the answers is browser/test/visitor.test.mjs's.

// visitorNames are the headers' names of the runtime's sources.
type visitorNames struct{ visitor, from, page, session string }

// runtimeVisitorNames reads them, with the source of stale.js.
func runtimeVisitorNames(t *testing.T) (names visitorNames, stale string) {
	t.Helper()
	read := func(file string) string {
		source, err := os.ReadFile("../browser/" + file)
		if err != nil {
			t.Fatal(err)
		}
		return string(source)
	}
	constant := func(source, name string) string {
		m := regexp.MustCompile(`(?m)^(?:export )?const ` + name + ` = "([^"]+)";$`).FindStringSubmatch(source)
		if m == nil {
			t.Fatalf("the runtime has no constant %s", name)
		}
		return m[1]
	}
	visitor, stale := read("visitor.js"), read("stale.js")
	return visitorNames{
		visitor: constant(visitor, "visitorHeader"), from: constant(visitor, "fromHeader"),
		page: constant(stale, "pageHeader"), session: constant(stale, "sessionHeader"),
	}, stale
}

// The names, the words and the status the runtime reads are the server's.
func TestVisitorNamesInTheRuntime(t *testing.T) {
	names, stale := runtimeVisitorNames(t)
	if want := (visitorNames{visitorHeader, visitorFromHeader, pageHeader, sessionGoneHeader}); names != want {
		t.Errorf("the runtime has %+v, the server %+v", names, want)
	}
	for _, source := range []string{
		`const sessionWords = ["gone", "gone refresh", "` + sessionOther + `"];`,
		`response.status === 412 && response.headers.get(sessionHeader) === "` + sessionOther + `"`,
	} {
		if !strings.Contains(stale, source) {
			t.Errorf("stale.js has no %s", source)
		}
	}
}

// joinSite serves the framework's endpoints, a page that names its visitor
// at /, at /swap behind middleware that signs in another person, and behind
// middleware that renews the session: that page at /renew, a
// page that redirects at /moved, a guard that does at /guarded, and one that
// fails with 404 or 500 at /missing and /broken.
func joinSite(t *testing.T) *httptest.Server {
	t.Helper()
	setDev(t, false)
	page := Page(func(*http.Request) templ.Component { return then(Scripts(), text("<p>page</p>")) })
	mux := http.NewServeMux()
	mux.Handle("/_templstack/", Assets())
	for path, c := range map[string]struct {
		page  http.Handler
		chain []func(http.Handler) http.Handler
	}{
		"/renew":   {page, nil},
		"/moved":   {Page(func(*http.Request) templ.Component { return Redirect("/") }), nil},
		"/guarded": {page, []func(http.Handler) http.Handler{refusing(nil, answer303)}},
		"/missing": {Page(func(*http.Request) templ.Component { return Fail(http.StatusNotFound) }), nil},
		"/broken":  {Page(func(*http.Request) templ.Component { return Fail(http.StatusInternalServerError) }), nil},
		"/swap":    {page, []func(http.Handler) http.Handler{swaps}},
	} {
		own := append([]func(http.Handler) http.Handler{renews}, c.chain...)
		h := behind(&link.Middleware{Package: "example.com" + path, Own: own}, c.page)
		mux.HandleFunc("GET "+path, func(rw http.ResponseWriter, r *http.Request) { h.ServeHTTP(install(rw, r)) })
	}
	mux.Handle("GET /{$}", page)
	mux.Handle("POST /{$}", chained(page))
	server := httptest.NewTLSServer(mux)
	t.Cleanup(server.Close)
	return server
}

// joinBrowser returns a client with cookies of its own, whose tabs share
// them.
func joinBrowser(server *httptest.Server) *http.Client {
	client := *server.Client()
	client.Jar, _ = cookiejar.New(nil)
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &client
}

// joinTab is a tab with a page on screen: the tag it sends, those it held since
// the page was loaded, and whether it is locked: it takes no tag any more, as
// its session may have become another visitor's or it got one's content. The
// runtime sends no act of a page with such content; a tab here does, which shows
// what the server answers.
type joinTab struct {
	t      *testing.T
	client *http.Client
	url    string
	names  visitorNames
	tag    string
	held   []string
	locked bool
}

// adopt has the page send tag from now on.
func (p *joinTab) adopt(tag string) { p.tag, p.held = tag, append(p.held, tag) }

// joinAnswer is an answer read whole.
type joinAnswer struct {
	status int
	h      http.Header
	body   string
}

func openTab(t *testing.T, server *httptest.Server, client *http.Client) *joinTab {
	t.Helper()
	names, _ := runtimeVisitorNames(t)
	tab := &joinTab{t: t, client: client, url: server.URL, names: names}
	tab.load()
	return tab
}

func (p *joinTab) do(method, path, body string, headers map[string]string) joinAnswer {
	p.t.Helper()
	r, _ := http.NewRequest(method, p.url+path, strings.NewReader(body))
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	res, err := p.client.Do(r)
	if err != nil {
		p.t.Fatal(err)
	}
	defer res.Body.Close()
	text, err := io.ReadAll(res.Body)
	if err != nil {
		p.t.Fatal(err)
	}
	return joinAnswer{res.StatusCode, res.Header, string(text)}
}

// load loads the page as a document, whose tag the tab then sends.
func (p *joinTab) load() {
	p.t.Helper()
	a := p.do(http.MethodGet, "/", "", nil)
	if a.status != http.StatusOK || !strings.Contains(a.body, "<script") {
		p.t.Fatalf("the page: %d %q", a.status, a.body)
	}
	p.tag = ""
	if m := visitorAttr.FindStringSubmatch(a.body); m != nil {
		p.tag = m[1]
	}
	p.held, p.locked = []string{p.tag}, false
}

// signIn posts a form as a document: another tab's sign-in, which starts a
// session in place of the browser's.
func (p *joinTab) signIn() {
	p.t.Helper()
	a := p.do(http.MethodPost, "/?_form=uiVisitorTold.form", "What=start", map[string]string{"Content-Type": "application/x-www-form-urlencoded"})
	if a.status != http.StatusSeeOther {
		p.t.Fatalf("the sign-in: %d %q", a.status, a.body)
	}
	p.load()
}

// ask sends a request of a part of the page as staleFetch does, and takes
// the tag its answer gives.
func (p *joinTab) ask(path, kind, body string) joinAnswer {
	p.t.Helper()
	a := p.send(path, kind, body)
	p.take(p.tag, a)
	return a
}

// send is ask without taking the answer.
func (p *joinTab) send(path, kind, body string) joinAnswer {
	p.t.Helper()
	return p.do(http.MethodPost, path, body, map[string]string{"Content-Type": kind, requestHeader: "1", p.names.page: currentBuild(), p.names.visitor: p.tag})
}

// take has the page take a, the answer to a request sent with the tag asked
// (visitor.js visitorAnswered).
func (p *joinTab) take(asked string, a joinAnswer) {
	if !slices.Contains(p.held, asked) {
		return
	}
	given := a.h.Get(p.names.visitor)
	content := a.status < 300 && a.h.Get(p.names.session) == "changed"
	switch {
	case given != "" && !p.locked && (asked != "" || p.tag == ""):
		p.adopt(given)
	case p.tag != "" && (given != "" || content || a.h.Get(liveSessionHeader) == "reconnect"):
		p.locked = true
	}
}

func (p *joinTab) call(name, args string) joinAnswer {
	p.t.Helper()
	return p.ask(callPath+name, "application/json", args)
}

// prefetch fetches the page at path ahead, with the cookie header added,
// and takes the tag its answer gives for one the page held.
func (p *joinTab) prefetch(path, cookie string) joinAnswer {
	p.t.Helper()
	headers := map[string]string{navigateHeader: "1", prefetchHeader: "1"}
	if cookie != "" {
		headers["Cookie"] = cookie
	}
	a := p.do(http.MethodGet, path, "", headers)
	if given, from := a.h.Get(p.names.visitor), a.h.Values(p.names.from); given != "" && !p.locked && len(from) == 1 && slices.Contains(p.held, from[0]) {
		p.adopt(given)
	}
	return a
}

// wantAnswer checks an answer's status and its word on the session.
func (p *joinTab) wantAnswer(what string, a joinAnswer, status int, word string) {
	p.t.Helper()
	if a.status != status || a.h.Get(p.names.session) != word {
		p.t.Errorf("%s: %d, %s %q, want %d, %q: %q", what, a.status, p.names.session, a.h.Get(p.names.session), status, word, a.body)
	}
}

// wantAdopted checks that the page sends another tag than before, the one
// its document would carry now, with which its next act runs.
func (p *joinTab) wantAdopted(what, before string) {
	p.t.Helper()
	adopted := p.tag
	p.wantAnswer(what+", the next act", p.call("uiVisitorTest.proc", `["1"]`), http.StatusOK, "")
	p.load()
	if adopted == before || adopted != p.tag {
		p.t.Errorf("%s: the page sends %q after %q, its document %q", what, adopted, before, p.tag)
	}
}

// A's page calls a procedure after B signed in, in another tab: refused,
// and the function did not run. Its shard is B's, and says so.
func TestVisitorJoinAnotherSignsIn(t *testing.T) {
	server := joinSite(t)
	client := joinBrowser(server)
	a, b := openTab(t, server, client), openTab(t, server, client)
	a.signIn()
	mine := a.tag
	if mine == "" {
		t.Fatal("A's page has no tag")
	}
	a.wantAnswer("A's own act", a.call("uiVisitorTest.proc", `["1"]`), http.StatusOK, "")
	b.signIn()
	visitorRuns.Store(0)
	refused := a.call("uiVisitorTest.proc", `["1"]`)
	a.wantAnswer("A's act under B", refused, http.StatusPreconditionFailed, "changed")
	if refused.body != otherBody || refused.h.Get(a.names.page) != "" || countRuns() != 0 {
		t.Errorf("the refusal: %v %q, %d runs", refused.h, refused.body, countRuns())
	}
	shard := a.ask(shardPath+"uiVisitorTest.shard", "application/json", `{"instance":"1","args":[],"signals":{}}`)
	a.wantAnswer("A's shard under B", shard, http.StatusOK, "changed")
	if !strings.Contains(shard.body, "<p>x</p>") || countRuns() != 1 {
		t.Errorf("the shard: %q, %d runs", shard.body, countRuns())
	}
	// A renewal of B's session, by a call or a prefetch of A's page, gives
	// it nothing.
	a.wantAnswer("A's renewal under B", a.call("uiVisitorTold.proc", `["renew"]`), http.StatusPreconditionFailed, "changed")
	a.prefetch("/renew", "")
	if a.tag != mine {
		t.Errorf("A's page took the tag %q", a.tag)
	}
	a.wantAnswer("A's act after it", a.call("uiVisitorTest.proc", `["1"]`), http.StatusPreconditionFailed, "changed")
}

// A renewal of A's session is under way as B signs in, in another tab or by a
// function of A's page, and lands last: its cookie is the browser's again. A's
// page, which got B's content meanwhile, does not take the tag, so its acts
// are refused.
func TestVisitorJoinLateRenewal(t *testing.T) {
	for name, signInB := range map[string]func(a, b *joinTab){
		"another tab": func(a, b *joinTab) {
			b.signIn()
			a.wantAnswer("A's shard under B", a.ask(shardPath+"uiVisitorTest.shard", "application/json", `{"instance":"1","args":[],"signals":{}}`), http.StatusOK, "changed")
		},
		"a function of the page": func(a, _ *joinTab) {
			a.wantAnswer("the swap", a.call("uiVisitorTold.proc", `["start"]`), http.StatusOK, "")
		},
	} {
		server := joinSite(t)
		client := joinBrowser(server)
		a, b := openTab(t, server, client), openTab(t, server, client)
		a.signIn()
		mine, site := a.tag, mustURL(t, server.URL)
		// The renewal goes with A's cookie, and its answer waits.
		slow := *a
		slow.client = joinBrowser(server)
		slow.client.Jar.SetCookies(site, client.Jar.Cookies(site))
		late := slow.send(callPath+"uiVisitorTold.proc", "application/json", `["renew"]`)
		if late.h.Get(a.names.visitor) == "" {
			t.Fatalf("%s: the renewal tells no tag: %v", name, late.h)
		}
		signInB(a, b)
		client.Jar.SetCookies(site, (&http.Response{Header: late.h}).Cookies())
		a.take(mine, late)
		if a.tag != mine {
			t.Errorf("%s: A's page took the tag %q", name, a.tag)
		}
		a.wantAnswer(name+", the next act", a.call("uiVisitorTest.proc", `["1"]`), http.StatusPreconditionFailed, "changed")
		a.load()
		if a.tag != late.h.Get(a.names.visitor) {
			t.Errorf("%s: the page loaded again is of %q, not of the renewal's session", name, a.tag)
		}
	}
}

func mustURL(t *testing.T, text string) *url.URL {
	t.Helper()
	u, err := url.Parse(text)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// A page of no one whose form signs in and stays takes the tag.
func TestVisitorJoinSignInInPlace(t *testing.T) {
	server := joinSite(t)
	tab := openTab(t, server, joinBrowser(server))
	if tab.tag != "" {
		t.Fatalf("a signed-out page has the tag %q", tab.tag)
	}
	tab.wantAnswer("the sign-in", tab.ask("/?_form=uiVisitorTold.form", "application/x-www-form-urlencoded", "What=start"), http.StatusNoContent, "")
	tab.wantAdopted("the sign-in", "")
}

// A page whose function renews its session takes the new tag.
func TestVisitorJoinRenewalInAFunction(t *testing.T) {
	server := joinSite(t)
	tab := openTab(t, server, joinBrowser(server))
	tab.signIn()
	before := tab.tag
	tab.wantAnswer("the renewal", tab.call("uiVisitorTold.proc", `["renew"]`), http.StatusOK, "")
	tab.wantAdopted("the renewal", before)
}

// A function that starts a session in place of the one the page is of, as a
// sign-in as another person or a renewal not declared, runs and is told
// nothing: the page's next act is refused, its next read marked.
func TestVisitorJoinSwapInAFunction(t *testing.T) {
	server := joinSite(t)
	tab := openTab(t, server, joinBrowser(server))
	tab.signIn()
	mine := tab.tag
	swap := tab.call("uiVisitorTold.proc", `["start"]`)
	tab.wantAnswer("the swap", swap, http.StatusOK, "")
	if swap.body != `["t","start"]` || swap.h.Values(tab.names.visitor) != nil || tab.tag != mine {
		t.Errorf("the swap: %q %v, the page sends %q", swap.body, swap.h, tab.tag)
	}
	tab.wantAnswer("the next act", tab.call("uiVisitorTest.proc", `["1"]`), http.StatusPreconditionFailed, "changed")
	tab.load()
	tab.wantAnswer("an act of the page loaded again", tab.call("uiVisitorTest.proc", `["1"]`), http.StatusOK, "")
}

// The person a proxy names becomes another, and middleware signs that one in
// over A's session: whatever A's page asks first, it is told nothing, and its
// acts are refused, the first one too.
func TestVisitorJoinSwapByMiddleware(t *testing.T) {
	for first, ask := range map[string]func(p *joinTab) (joinAnswer, int, string){
		"a prefetch": func(p *joinTab) (joinAnswer, int, string) { return p.prefetch("/swap", ""), http.StatusOK, "" },
		"a shard": func(p *joinTab) (joinAnswer, int, string) {
			return p.ask(shardPath+"uiVisitorTest.shard", "application/json", `{"instance":"1","args":[],"signals":{}}`), http.StatusOK, "changed"
		},
		"an act": func(p *joinTab) (joinAnswer, int, string) {
			return p.call("uiVisitorTest.proc", `["1"]`), http.StatusPreconditionFailed, "changed"
		},
	} {
		t.Run(first, func(t *testing.T) {
			server := joinSite(t)
			tab := openTab(t, server, joinBrowser(server))
			tab.signIn()
			mine := tab.tag
			withItemChain(t, shardEndpoint.key, "uiVisitorTest.shard", swaps)
			swapping := withItemChain(t, procEndpoint.key, "uiVisitorTest.proc", swaps)
			a, status, word := ask(tab)
			tab.wantAnswer(first, a, status, word)
			startedSession(t, first, a.h)
			if a.h.Values(tab.names.visitor) != nil || a.h.Values(tab.names.from) != nil || tab.tag != mine {
				t.Errorf("%s: %v, the page sends %q", first, a.h, tab.tag)
			}
			swapping.Own = nil
			visitorRuns.Store(0)
			tab.wantAnswer(first+", the next act", tab.call("uiVisitorTest.proc", `["1"]`), http.StatusPreconditionFailed, "changed")
			if countRuns() != 0 {
				t.Errorf("%s: the next act ran", first)
			}
		})
	}
}

// A page whose session middleware renews on a prefetch takes the new tag,
// also from a prefetch declined for a flash that waits, which names no
// build.
func TestVisitorJoinRenewalOnAPrefetch(t *testing.T) {
	for name, flash := range map[string]string{"answered": "", "declined": sealed("__Host-flash", "success%3ASaved")} {
		server := joinSite(t)
		tab := openTab(t, server, joinBrowser(server))
		tab.signIn()
		before, status, build := tab.tag, http.StatusOK, currentBuild()
		if flash != "" {
			status, build = http.StatusNoContent, ""
		}
		a := tab.prefetch("/renew", flash)
		tab.wantAnswer(name, a, status, "")
		if a.h.Get(tab.names.visitor) == "" || a.h.Get(tab.names.from) != before || a.h.Get(tab.names.page) != build {
			t.Errorf("%s: %v, want the tags of a renewal of %s and the build %q", name, a.h, before, build)
		}
		tab.wantAdopted(name, before)
	}
}

// A page fetched ahead that renews the session and is none to show, a
// redirect that nobody follows or a 404, gives the page its tag too; a 500,
// which sends no cookie, tells nothing.
func TestVisitorJoinRenewalWithoutAPage(t *testing.T) {
	for path, c := range map[string]struct {
		status   int
		redirect string
	}{
		"/moved": {http.StatusNoContent, "/"}, "/guarded": {http.StatusNoContent, "/login"}, "/missing": {http.StatusNotFound, ""}, "/broken": {http.StatusInternalServerError, ""},
	} {
		server := joinSite(t)
		tab := openTab(t, server, joinBrowser(server))
		tab.signIn()
		before := tab.tag
		a := tab.prefetch(path, "")
		tab.wantAnswer(path, a, c.status, "")
		if got := a.h.Get(redirectHeader); got != c.redirect {
			t.Errorf("%s: redirects to %q, want %q", path, got, c.redirect)
		}
		if c.status < 500 {
			if a.h.Get(tab.names.visitor) == "" || a.h.Get(tab.names.from) != before {
				t.Errorf("%s: %v, want the tags of a renewal of %s", path, a.h, before)
			}
			tab.wantAdopted(path, before)
			continue
		}
		if a.h.Values(tab.names.visitor) != nil || a.h.Values(tab.names.from) != nil || a.h.Values("Set-Cookie") != nil {
			t.Errorf("%s: %v", path, a.h)
		}
		tab.wantAnswer(path+", the next act", tab.call("uiVisitorTest.proc", `["1"]`), http.StatusOK, "")
	}
}

// The refusal behind a guard that said the session is gone and handed the
// act on: the framework's 412 with the guard's word, which the runtime
// cannot tell from a function's own 412 behind that guard.
func TestVisitorJoinGuardsWord(t *testing.T) {
	server := joinSite(t)
	client := joinBrowser(server)
	a, b := openTab(t, server, client), openTab(t, server, client)
	a.signIn()
	b.signIn()
	for word, refresh := range map[string]bool{"gone": false, "gone refresh": true} {
		withItemChain(t, procEndpoint.key, "uiVisitorTest.proc", func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { SessionGone(w, refresh); next.ServeHTTP(w, r) })
		})
		refused := a.call("uiVisitorTest.proc", `["1"]`)
		a.wantAnswer(word, refused, http.StatusPreconditionFailed, word)
		if refused.body != otherBody || refused.h.Get(a.names.page) != "" {
			t.Errorf("%s: %v %q", word, refused.h, refused.body)
		}
	}
}

// The refusal is the shared table's, which the runtime's tests answer with.
func TestVisitorSharedAnswer(t *testing.T) {
	setDev(t, false)
	var protocol struct {
		Visitor failureRow `json:"visitor"`
	}
	readSharedLoose(t, "protocol.json", &protocol)
	row := protocol.Visitor
	acts, _ := namedRequests(t, "b", sentTag(wantNameTag("a")))
	visitorRuns.Store(0)
	acts["call of a session"] = postRuntime(Assets(), callPath+"uiVisitorTest.proc", `["1"]`, arriving(plantedToken, wantTag("another")))
	if countRuns() != 0 {
		t.Errorf("%d runs", countRuns())
	}
	for what, rw := range acts {
		if rw.Code != row.Status || rw.Body.String() != row.Body || rw.Header().Get("Content-Type") != row.Type {
			t.Errorf("%s: %d %q %q", what, rw.Code, rw.Header().Get("Content-Type"), rw.Body)
		}
		for name, value := range row.Headers {
			var want []string
			if value != nil {
				want = []string{*value}
			}
			if got := rw.Result().Header.Values(name); strings.Join(got, "|") != strings.Join(want, "|") {
				t.Errorf("%s: %s %q, want %q", what, name, got, want)
			}
		}
	}
	if len(row.Headers) != 3 || row.Failed == "" {
		t.Errorf("the table's row %+v", row)
	}
}
