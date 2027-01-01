package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// The items of the tests of the visitor check, one of each request kind,
// which count their runs.
var (
	visitorRuns atomic.Int64

	_ = NewProc1("uiVisitorTest.proc", func(cx *Cx, n int) int { visitorRuns.Add(1); return n })
	_ = NewStream1("uiVisitorTest.stream", func(cx *Cx, n int, send func(int) error) error { visitorRuns.Add(1); return send(n) })
	_ = NewStream1("uiVisitorTest.restart", func(cx *Cx, n int, send func(int) error) error { visitorRuns.Add(1); return send(n) }, Restart)
	_ = NewShard0("uiVisitorTest.shard", func() templ.Component { visitorRuns.Add(1); return text("<p>x</p>") }, Live())
	_ = NewResource1("uiVisitorTest.resource", func(cx *Cx, n int) (int, error) { visitorRuns.Add(1); return n, nil })
	_ = NewForm("uiVisitorTest.form", func(cx *Cx, in struct{ N int }) error { visitorRuns.Add(1); cx.Stay(); return nil })

	visitorPage = Page(func(*http.Request) templ.Component { return text("<p>page</p>") })
)

// otherBody is the text of the refusal of an act of another visitor's page.
const otherBody = "412 precondition failed: the page is of another visitor; reload it\n"

// sentTag returns an edit that sends tags as the page's visitor, one header
// each.
func sentTag(tags ...string) func(r *http.Request) {
	return func(r *http.Request) {
		for _, tag := range tags {
			r.Header.Add(visitorHeader, tag)
		}
	}
}

// visitorSent are what a page may send beside the session of plantedToken,
// and whether that makes it another visitor's.
func visitorSent() map[string]struct {
	tags  []string
	other bool
} {
	same, other := wantTag(sessionID(false, plantedToken)), wantTag(sessionID(false, otherToken))
	return map[string]struct {
		tags  []string
		other bool
	}{
		"same":           {[]string{same}, false},
		"other":          {[]string{other}, true},
		"no header":      {nil, false},
		"no visitor":     {[]string{""}, false},
		"shared page":    {[]string{"?"}, false},
		"short":          {[]string{other[:15]}, false},
		"long":           {[]string{other + "0"}, false},
		"upper case":     {[]string{"0ABCDEF012345678"}, false},
		"no digits":      {[]string{"0bcdefghijklmnop"}, false},
		"a line feed":    {[]string{other + "\n"}, false},
		"two headers":    {[]string{other, other}, false},
		"a name's (mix)": {[]string{wantNameTag("u1")}, false},
	}
}

// wantOtherRefused checks that rw is the refusal of an act.
func wantOtherRefused(t *testing.T, what string, rw *httptest.ResponseRecorder) {
	t.Helper()
	h := rw.Result().Header
	if rw.Code != http.StatusPreconditionFailed || rw.Body.String() != otherBody || h.Get(pageHeader) != "" ||
		h.Get("Cache-Control") != "no-store" || h.Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Errorf("%s: %d %v %q, want the refusal", what, rw.Code, h, rw.Body)
	}
	wantGone(t, what, h, "changed")
}

// testActVisitor checks one kind of act, which send sends with a body and
// an edit: with the session of plantedToken it runs, counted by runs, for
// its own page and for one that names no one, and is refused for another
// visitor's, without a run and without decoding the body: bad, which is a
// 400 otherwise, gets the same refusal.
func testActVisitor(t *testing.T, good, bad string, runs func() int, send func(body string, edit func(r *http.Request)) *httptest.ResponseRecorder) {
	t.Helper()
	setDev(t, false)
	for name, sent := range visitorSent() {
		edit := func(r *http.Request) { withSession(plantedToken)(r); sentTag(sent.tags...)(r) }
		before := runs()
		rw, broken := send(good, edit), send(bad, edit)
		ran := runs() - before
		if sent.other {
			wantOtherRefused(t, name, rw)
			wantOtherRefused(t, name+", a body that does not decode", broken)
			if ran != 0 {
				t.Errorf("%s: %d runs", name, ran)
			}
			continue
		}
		if rw.Code >= 300 || broken.Code != http.StatusBadRequest || ran != 1 {
			t.Errorf("%s: %d %q, with a bad body %d, %d runs", name, rw.Code, rw.Body, broken.Code, ran)
		}
		wantGone(t, name, rw.Result().Header, "")
	}
}

// testReadVisitor checks one kind of read, which send sends with an edit
// and whose status and header it returns: answered with status for every
// page, and marked for another visitor's alone.
func testReadVisitor(t *testing.T, status int, send func(edit func(r *http.Request)) (int, http.Header)) {
	t.Helper()
	setDev(t, false)
	for name, sent := range visitorSent() {
		if strings.Contains(strings.Join(sent.tags, ""), "\n") {
			continue // a client sends no such header
		}
		got, h := send(func(r *http.Request) { withSession(plantedToken)(r); sentTag(sent.tags...)(r) })
		if got != status {
			t.Errorf("%s: status %d, want %d", name, got, status)
		}
		want := ""
		if sent.other {
			want = "changed"
		}
		wantGone(t, name, h, want)
	}
}

// countRuns is the count of the runs of the items of these tests.
func countRuns() int { return int(visitorRuns.Load()) }

// The comparison: a session's tag with the session the cookie carried and
// the one the chain left, a name's with the name the chain gave, each kind
// with its own alone; a request of no visitor is no other's.
func TestOtherVisitor(t *testing.T) {
	setDev(t, false)
	session := func(token string) string { return wantTag(sessionID(false, token)) }
	named := func(name string) func(ctx context.Context) {
		return func(ctx context.Context) { SnapshotVisitor(ctx, name) }
	}
	start := func(ctx context.Context) { StartSession(ctx, 0) }
	renew := func(ctx context.Context) { RenewSession(ctx, 0) }
	both := func(acts ...func(ctx context.Context)) func(ctx context.Context) {
		return func(ctx context.Context) {
			for _, act := range acts {
				act(ctx)
			}
		}
	}
	for _, c := range []struct {
		name, cookie string
		chain        func(ctx context.Context)
		sent         string
		want         bool
	}{
		{"the session's own page", plantedToken, nil, session(plantedToken), false},
		{"another session's page", plantedToken, nil, session(otherToken), true},
		{"a page with a session, after a sign-out", "", nil, session(plantedToken), false},
		{"a cookie that is no token", "short", nil, session(plantedToken), false},
		{"a signed-out page, signed in elsewhere", plantedToken, nil, "", false},
		{"the chain signs in, page of no one", "", start, "", false},
		{"the chain renews the session of the page", plantedToken, renew, session(plantedToken), false},
		{"the chain renews it twice", plantedToken, both(renew, renew), session(plantedToken), false},
		{"the chain renews another's session", plantedToken, renew, session(otherToken), true},
		{"the chain starts another in place of the page's", plantedToken, start, session(plantedToken), true},
		{"the chain ends it and starts another", plantedToken, both(EndSession, start), session(plantedToken), true},
		{"the chain renews it, then starts another", plantedToken, both(renew, start), session(plantedToken), true},
		{"the chain starts another and renews that", plantedToken, both(start, renew), session(plantedToken), true},
		{"the chain renews it, then signs out", plantedToken, both(renew, EndSession), session(plantedToken), false},
		{"the chain starts a session for a page of an ended one", "", start, session(otherToken), true},
		{"the chain signs out", plantedToken, EndSession, session(plantedToken), false},
		{"the chain signs another out", plantedToken, EndSession, session(otherToken), false},
		{"the name's own page", "", named("u1"), wantNameTag("u1"), false},
		{"another name's page", "", named("u2"), wantNameTag("u1"), true},
		{"a name's page, no name given", plantedToken, nil, wantNameTag("u1"), false},
		{"a name's page, named no one", plantedToken, named(""), wantNameTag("u1"), false},
		{"a session's page, a name given", plantedToken, named("u1"), session(plantedToken), false},
		{"another session's page, a name given", plantedToken, named("u1"), session(otherToken), true},
		{"a session's page, a name and no session", "", named("u1"), session(plantedToken), false},
	} {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		if c.cookie != "" {
			withSession(c.cookie)(r)
		}
		sentTag(c.sent)(r)
		_, r = install(httptest.NewRecorder(), r)
		if c.chain != nil {
			c.chain(r.Context())
		}
		if got := otherVisitor(r); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
	r := httptest.NewRequest(http.MethodPost, "/", nil)
	sentTag(session(otherToken))(r)
	if otherVisitor(r) {
		t.Error("a request without a record is another visitor's")
	}
}

// naming returns a middleware that names the visitor and sets a cookie.
func naming(name string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			SnapshotVisitor(r.Context(), name)
			SetCookie(r.Context(), "seen", name, time.Hour)
			next.ServeHTTP(rw, r)
		})
	}
}

// namedRequests sends one request of each kind but the live ones, behind a
// chain that names the visitor name, with edit, and returns the answers:
// the acts and the reads.
func namedRequests(t *testing.T, name string, edit func(r *http.Request)) (acts, reads map[string]*httptest.ResponseRecorder) {
	t.Helper()
	for item, kind := range map[string]string{
		"uiVisitorTest.proc": procEndpoint.key, "uiVisitorTest.stream": streamEndpoint.key, "uiVisitorTest.restart": streamEndpoint.key,
		"uiVisitorTest.shard": shardEndpoint.key, "uiVisitorTest.resource": resourceEndpoint.key,
	} {
		withItemChain(t, kind, item, naming(name))
	}
	inner := formPost(behind(&link.Middleware{Package: "example.com/visitor", Own: []func(http.Handler) http.Handler{naming(name)}}, visitorPage))
	page := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { inner.ServeHTTP(install(rw, r)) })
	h := Assets()
	acts = map[string]*httptest.ResponseRecorder{
		"call":   postRuntime(h, callPath+"uiVisitorTest.proc", `["1"]`, edit),
		"stream": postRuntime(h, streamPath+"uiVisitorTest.stream", `["1"]`, edit),
		"form":   submit(page, "/?_form=uiVisitorTest.form", "N=1", true, edit),
	}
	reads = map[string]*httptest.ResponseRecorder{
		"restarting stream": postRuntime(h, streamPath+"uiVisitorTest.restart", `["1"]`, edit),
		"shard":             postRuntime(h, shardPath+"uiVisitorTest.shard", `{"instance":"1","args":[],"signals":{}}`, edit),
		"resource":          postRuntime(h, resourcePath+"uiVisitorTest.resource", `[["1"]]`, edit),
	}
	return acts, reads
}

// The name the chain gives is known where the check runs, for every kind:
// a page of another name has its acts refused, the chain's cookies sent as
// with any refusal, and its reads marked; a page of the same name, or of a
// session, is served.
func TestVisitorNamedByTheChain(t *testing.T) {
	setDev(t, false)
	for name, c := range map[string]struct {
		tag   string
		other bool
	}{
		"same name":     {wantNameTag("b"), false},
		"other name":    {wantNameTag("a"), true},
		"session's tag": {wantTag("a"), false},
	} {
		visitorRuns.Store(0)
		acts, reads := namedRequests(t, "b", sentTag(c.tag))
		for kind, rw := range acts {
			switch {
			case c.other:
				wantOtherRefused(t, name+", "+kind, rw)
			case rw.Code >= 300:
				t.Errorf("%s, %s: %d %q", name, kind, rw.Code, rw.Body)
			}
			if got := setCookies(rw); len(got) != 1 || !strings.Contains(got[0], "seen=b") {
				t.Errorf("%s, %s: Set-Cookie %q, want the chain's", name, kind, got)
			}
		}
		for kind, rw := range reads {
			want := ""
			if c.other {
				want = "changed"
			}
			if rw.Code != http.StatusOK {
				t.Errorf("%s, %s: %d %q", name, kind, rw.Code, rw.Body)
			}
			wantGone(t, name+", "+kind, rw.Result().Header, want)
		}
		if want := map[bool]int{true: 3, false: 6}[c.other]; countRuns() != want {
			t.Errorf("%s: %d runs, want %d", name, countRuns(), want)
		}
	}
}

// An item whose middleware names no one is not checked against a page that a
// name was given for: its act runs, and development mode says so once per
// item; not for a page or a middleware that names no such visitor.
func TestVisitorUncheckedWarning(t *testing.T) {
	const warning = "is not checked against the page's visitor: its middleware names none"
	send := map[string]func(edit func(r *http.Request), chain ...func(http.Handler) http.Handler) *httptest.ResponseRecorder{
		"procedure=uiVisitorTest.proc": func(edit func(r *http.Request), chain ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			withItemChain(t, procEndpoint.key, "uiVisitorTest.proc", chain...)
			return postRuntime(Assets(), callPath+"uiVisitorTest.proc", `["1"]`, edit)
		},
		"stream=uiVisitorTest.stream": func(edit func(r *http.Request), chain ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			withItemChain(t, streamEndpoint.key, "uiVisitorTest.stream", chain...)
			return postRuntime(Assets(), streamPath+"uiVisitorTest.stream", `["1"]`, edit)
		},
		"form=uiVisitorTest.form": func(edit func(r *http.Request), chain ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			return submit(chained(visitorPage, chain...), "/?_form=uiVisitorTest.form", "N=1", true, edit)
		},
		"shard=uiVisitorTest.shard": func(edit func(r *http.Request), chain ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			withItemChain(t, shardEndpoint.key, "uiVisitorTest.shard", chain...)
			return postRuntime(Assets(), shardPath+"uiVisitorTest.shard", `{"instance":"1","args":[],"signals":{}}`, edit)
		},
		"resource=uiVisitorTest.resource": func(edit func(r *http.Request), chain ...func(http.Handler) http.Handler) *httptest.ResponseRecorder {
			withItemChain(t, resourceEndpoint.key, "uiVisitorTest.resource", chain...)
			return postRuntime(Assets(), resourcePath+"uiVisitorTest.resource", `[["1"]]`, edit)
		},
	}
	sent := func(tag string) func(r *http.Request) {
		return func(r *http.Request) { r.Host = "localhost"; sentTag(tag)(r) }
	}
	for item, send := range send {
		uncheckedWarned.Clear()
		logged := captureCallLog(t)
		times := func(what string, want int) {
			t.Helper()
			if got := strings.Count(logged.String(), warning); got != want || want > 0 && !strings.Contains(logged.String(), item) {
				t.Errorf("%s, %s: %d warnings, want %d: %s", item, what, got, want, logged)
			}
		}
		setDev(t, false)
		send(sent(wantNameTag("a")))
		times("outside development", 0)
		setDev(t, true)
		send(sent(wantNameTag("a")), naming("a"))
		send(sent(wantNameTag("a")), naming(""))
		send(sent(wantTag("a")))
		send(sent(""))
		times("nothing to say", 0)
		for range 2 {
			visitorRuns.Store(0)
			if rw := send(sent(wantNameTag("a"))); rw.Code >= 300 || countRuns() != 1 {
				t.Errorf("%s: %d %q, %d runs, want it served", item, rw.Code, rw.Body, countRuns())
			}
			times("unchecked", 1)
		}
	}
}

// A guard's word stands: its refusal is the answer to an act and a read of
// another visitor's page, and what a guard that hands on said is not
// replaced, neither by the mark of a read nor by the refusal of an act.
func TestVisitorGuardsWordWins(t *testing.T) {
	setDev(t, false)
	other := sentTag(wantTag(sessionID(false, otherToken)))
	edit := func(r *http.Request) { withSession(plantedToken)(r); other(r) }
	handsOn := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { SessionGone(w, true); next.ServeHTTP(w, r) })
	}
	for _, e := range []struct {
		kind, name, path, body string
		read                   bool
	}{
		{procEndpoint.key, "uiVisitorTest.proc", callPath, `["1"]`, false},
		{streamEndpoint.key, "uiVisitorTest.restart", streamPath, `["1"]`, true},
		{shardEndpoint.key, "uiVisitorTest.shard", shardPath, `{"instance":"1","args":[],"signals":{}}`, true},
		{resourceEndpoint.key, "uiVisitorTest.resource", resourcePath, `[["1"]]`, true},
	} {
		withItemChain(t, e.kind, e.name, refusing(sayGone, answer401))
		rw := postRuntime(Assets(), e.path+e.name, e.body, edit)
		if rw.Code != http.StatusUnauthorized {
			t.Errorf("%s: %d, want the guard's 401", e.name, rw.Code)
		}
		wantGone(t, e.name, rw.Result().Header, "gone")
		withItemChain(t, e.kind, e.name, handsOn)
		rw = postRuntime(Assets(), e.path+e.name, e.body, edit)
		wantGone(t, e.name+", handed on", rw.Result().Header, "gone refresh")
		if want := map[bool]int{true: http.StatusOK, false: http.StatusPreconditionFailed}[e.read]; rw.Code != want {
			t.Errorf("%s, handed on: %d, want %d", e.name, rw.Code, want)
		}
	}
	rw := submit(chained(visitorPage, handsOn), "/?_form=uiVisitorTest.form", "N=1", true, edit)
	wantGone(t, "form, handed on", rw.Result().Header, "gone refresh")
	if rw.Code != http.StatusPreconditionFailed {
		t.Errorf("form, handed on: %d", rw.Code)
	}
	t.Run("live connection", func(t *testing.T) {
		withItemChain(t, shardEndpoint.key, "uiVisitorTest.shard", refusing(sayGone, answer401))
		server := liveServer(t)
		wantGone(t, "connect", connect(t, server, liveBody("uiVisitorTest.shard"), edit).res.Header, "gone")
		_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.both"}), withSession(plantedToken))
		wantGone(t, "names", postNames(t, server, namesBody(id, []string{"uiVisitorTest.shard"}), edit).Header, "gone")
	})
}

// A document's form post, without the runtime, names no page: it is served
// as before.
func TestVisitorDocumentPost(t *testing.T) {
	setDev(t, false)
	visitorRuns.Store(0)
	rw := submit(visitorPage, "/?_form=uiVisitorTest.form", "N=1", false, withSession(plantedToken))
	if rw.Code != http.StatusSeeOther || countRuns() != 1 {
		t.Errorf("%d %q, %d runs", rw.Code, rw.Body, countRuns())
	}
}

// A form's page that is none answers its 404, whoever's page asks.
func TestVisitorFormOfNoPage(t *testing.T) {
	setDev(t, false)
	nowhere := Page(func(*http.Request) templ.Component { return noPage })
	rw := submit(nowhere, "/?_form=uiVisitorTest.form", "N=1", true, func(r *http.Request) {
		withSession(plantedToken)(r)
		sentTag(wantTag("another"))(r)
	})
	if rw.Code != http.StatusNotFound {
		t.Errorf("%d %q", rw.Code, rw.Body)
	}
}

// The refusal as a client gets it, behind a chain that renews the session:
// the header, the chain's cookie and nothing of the build's 412.
func TestVisitorRefusalOnTheWire(t *testing.T) {
	setDev(t, false)
	withItemChain(t, procEndpoint.key, "uiVisitorTest.proc", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Cache-Control", "public, max-age=60")
			StartSession(r.Context(), time.Hour)
			next.ServeHTTP(rw, r)
		})
	})
	visitorRuns.Store(0)
	server := liveServer(t)
	r, _ := http.NewRequest(http.MethodPost, server.URL+callPath+"uiVisitorTest.proc", strings.NewReader(`["1"]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(requestHeader, "1")
	withSession(plantedToken)(r)
	sentTag(wantTag(sessionID(false, otherToken)))(r)
	res, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusPreconditionFailed || string(body) != otherBody || res.Header.Get(pageHeader) != "" || countRuns() != 0 {
		t.Errorf("%d %v %q, %d runs", res.StatusCode, res.Header, body, countRuns())
	}
	if got := res.Header.Values("Cache-Control"); len(got) != 1 || got[0] != "no-store" {
		t.Errorf("Cache-Control %q", got)
	}
	if len(res.Cookies()) != 1 || res.Cookies()[0].Name != "__Host-session" {
		t.Errorf("Set-Cookie %q, want the renewed session", res.Header.Values("Set-Cookie"))
	}
	wantGone(t, "refusal", res.Header, "changed")
}

// An update of a live connection's names of another visitor's page changes
// them and is marked.
func TestLiveNamesVisitor(t *testing.T) {
	server := liveServer(t)
	testReadVisitor(t, http.StatusNoContent, func(edit func(r *http.Request)) (int, http.Header) {
		_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.old"}), withSession(plantedToken))
		res := postNames(t, server, namesBody(id, []string{"uiNamesTest.new"}), edit)
		return res.StatusCode, res.Header
	})
}

// An update whose checks renewed the session is answered 409, and the page
// of another visitor is told so there too.
func TestLiveNamesVisitorConflict(t *testing.T) {
	setDev(t, false)
	withItemChain(t, shardEndpoint.key, "uiVisitorTest.shard", renews)
	server := liveServer(t)
	for name, c := range map[string]struct{ tag, want string }{
		"same":  {wantTag(sessionID(false, plantedToken)), ""},
		"other": {wantTag(sessionID(false, otherToken)), "changed"},
	} {
		_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.old"}), withSession(plantedToken))
		res := postNames(t, server, namesBody(id, []string{"uiVisitorTest.shard"}), arriving(plantedToken, c.tag))
		if res.StatusCode != http.StatusConflict {
			t.Errorf("%s: %d, want 409", name, res.StatusCode)
		}
		wantGone(t, name, res.Header, c.want)
	}
}

// The live connection and an update of its names are several items' chains at
// once: where none of them names the visitor, a named page is warned of
// neither.
func TestVisitorLiveNotWarned(t *testing.T) {
	setDev(t, true)
	uncheckedWarned.Clear()
	logged := captureCallLog(t)
	server := liveServer(t)
	named := func(r *http.Request) { r.Host = "localhost"; sentTag(wantNameTag("a"))(r) }
	_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.old"}), named)
	if res := postNames(t, server, namesBody(id, []string{"uiNamesTest.new"}), named); res.StatusCode != http.StatusNoContent {
		t.Fatalf("names: %d", res.StatusCode)
	}
	if got := logged.String(); strings.Contains(got, "its middleware names none") {
		t.Errorf("warned: %s", got)
	}
}

// A session of another visitor's page that ends while the live connection's
// request is checked: the mark goes where the answer tells the page only to
// connect again, and stays where the connection is answered with what it kept.
func TestLiveVisitorMarkOfAnEndedSession(t *testing.T) {
	setDev(t, false)
	token := tokenFrom("V")
	edit := arriving(token, wantTag(sessionID(false, otherToken)))
	var during func(w http.ResponseWriter, r *http.Request)
	var refuses bool
	withChain(t, "uiVisitorTest.shard", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if during != nil {
				during(rw, r)
			}
			if refuses {
				answer401(rw, r)
				return
			}
			next.ServeHTTP(rw, r)
		})
	})
	end := func(http.ResponseWriter, *http.Request) { EndSessions(sessionID(false, token)) }
	server := liveServer(t)

	during, refuses = end, true
	c := connect(t, server, liveBody("uiVisitorTest.shard"), edit)
	wantGone(t, "ended, nothing kept", c.res.Header, "")
	if line := c.next(t, 5*time.Second); line != "" {
		t.Errorf("ended, nothing kept: %q, want no frame", line)
	}

	during, refuses = end, false
	c, _ = openRaw(t, server, liveBody("uiVisitorTest.shard"), edit)
	wantGone(t, "ended, kept", c.res.Header, "changed")
	wantReconnect(t, "ended, kept", c)

	during = SessionChanged
	c, _ = openRaw(t, server, liveBody("uiVisitorTest.shard"), edit)
	wantGone(t, "SessionChanged", c.res.Header, "changed")

	during = nil
	_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.old"}), withSession(token))
	during = end
	res := postNames(t, server, namesBody(id, []string{"uiVisitorTest.shard"}), edit)
	if res.StatusCode != http.StatusConflict {
		t.Errorf("names, ended: %d, want 409", res.StatusCode)
	}
	wantGone(t, "names, ended", res.Header, "")
}
