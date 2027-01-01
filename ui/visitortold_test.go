package ui

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// toldActs are what a function of these tests does to its visitor, by the
// argument that asks for it.
var toldActs = map[string]func(cx *Cx){
	"nothing":      func(cx *Cx) {},
	"start":        func(cx *Cx) { StartSession(cx, time.Hour) },
	"start twice":  func(cx *Cx) { StartSession(cx, time.Hour); StartSession(cx, time.Hour) },
	"renew":        func(cx *Cx) { renewOrStart(cx) },
	"renew twice":  func(cx *Cx) { RenewSession(cx, time.Hour); RenewSession(cx, time.Hour) },
	"renew, start": func(cx *Cx) { RenewSession(cx, time.Hour); StartSession(cx, time.Hour) },
	"start, renew": func(cx *Cx) { StartSession(cx, time.Hour); RenewSession(cx, time.Hour) },
	"end":          func(cx *Cx) { EndSession(cx) },
	"end, start":   func(cx *Cx) { EndSession(cx); StartSession(cx, time.Hour) },
	"start, end":   func(cx *Cx) { StartSession(cx, time.Hour); EndSession(cx) },
	"redirect":     func(cx *Cx) { RenewSession(cx, time.Hour); cx.Redirect("/home") },
	"refresh":      func(cx *Cx) { RenewSession(cx, time.Hour); cx.RefreshPage() },
	"fail 409":     func(cx *Cx) { RenewSession(cx, time.Hour); cx.Fail(http.StatusConflict) },
	"fail 503":     func(cx *Cx) { RenewSession(cx, time.Hour); cx.Fail(http.StatusServiceUnavailable) },
	"panic":        func(cx *Cx) { RenewSession(cx, time.Hour); panic("told") },
	"name":         func(cx *Cx) { SnapshotVisitor(cx, "new") },
	"name twice":   func(cx *Cx) { SnapshotVisitor(cx, "other"); SnapshotVisitor(cx, "new") },
	"name no one":  func(cx *Cx) { SnapshotVisitor(cx, "") },
	"name, start":  func(cx *Cx) { SnapshotVisitor(cx, "new"); StartSession(cx, time.Hour) },
	"name, 503":    func(cx *Cx) { SnapshotVisitor(cx, "new"); cx.Fail(http.StatusServiceUnavailable) },
	"name, go":     func(cx *Cx) { SnapshotVisitor(cx, "new"); cx.Redirect("/home") },
	"name, reload": func(cx *Cx) { SnapshotVisitor(cx, "new"); cx.RefreshPage() },
}

var (
	_ = NewProc1("uiVisitorTold.proc", func(cx *Cx, what string) string { toldActs[what](cx); return what })
	_ = NewStream1("uiVisitorTold.stream", func(cx *Cx, what string, send func(string) error) error { toldActs[what](cx); return send(what) })
	_ = NewStream1("uiVisitorTold.restart", func(cx *Cx, what string, send func(string) error) error { toldActs[what](cx); return send(what) }, Restart)
	_ = NewShard0("uiVisitorTold.shard", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			renewOrStart(ctx)
			_, err := io.WriteString(w, "<p>x</p>")
			return err
		})
	})
	_ = NewForm("uiVisitorTold.form", func(cx *Cx, in struct{ What string }) error { cx.Stay(); toldActs[in.What](cx); return nil })
)

// wantNewTag checks the tag an answer tells: want, "" for no header at all,
// or "session" for the session its cookie starts.
func wantNewTag(t *testing.T, what string, h http.Header, want string) {
	t.Helper()
	if want == "session" {
		want = wantTag(startedSession(t, what, h))
	}
	var values []string
	if want != "" {
		values = []string{want}
	}
	if got := h.Values(visitorHeader); !slices.Equal(got, values) {
		t.Errorf("%s: %s %q, want %q", what, visitorHeader, got, values)
	}
}

// startedSession returns the id of the session the cookie of an answer
// starts, which it must.
func startedSession(t *testing.T, what string, h http.Header) string {
	t.Helper()
	for _, c := range (&http.Response{Header: h}).Cookies() {
		if c.Name == "__Host-session" && c.Value != "" {
			return sessionID(false, c.Value)
		}
	}
	t.Errorf("%s: no session started: Set-Cookie %q", what, h.Values("Set-Cookie"))
	return ""
}

// arriving returns an edit of a request of the session of token, "" for
// none, from a page of the tags sent.
func arriving(token string, sent ...string) func(r *http.Request) {
	return func(r *http.Request) {
		if token != "" {
			withSession(token)(r)
		}
		sentTag(sent...)(r)
	}
}

// renewOrStart renews the session that arrived, and starts one without.
func renewOrStart(ctx context.Context) {
	if Session(ctx) == "" {
		StartSession(ctx, time.Hour)
		return
	}
	RenewSession(ctx, time.Hour)
}

// renews is a middleware that renews the session, or starts one.
func renews(next http.Handler) http.Handler { return acting(renewOrStart)(next) }

// swaps is a middleware that signs in whoever a proxy says, whatever
// session arrived: another person, as far as the framework knows.
func swaps(next http.Handler) http.Handler {
	return acting(func(ctx context.Context) { StartSession(ctx, time.Hour) })(next)
}

// eachRenewal runs test with the requests of every kind (toldKinds) whose
// function renews the session, and those whose middleware does.
func eachRenewal(t *testing.T, test func(t *testing.T, by string, kinds map[string]func(edit func(r *http.Request)) (int, http.Header))) {
	t.Run("function", func(t *testing.T) { test(t, "function", toldKinds(t, true)) })
	t.Run("middleware", func(t *testing.T) { test(t, "middleware", toldKinds(t, false, renews)) })
}

// What an answer tells of what its request's own function did: the new
// session or name, when the page named the visitor the request arrived
// with, and nothing else.
func TestVisitorTold(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	own, other := wantTag(sessionID(false, plantedToken)), wantTag(sessionID(false, otherToken))
	n := wantNameTag
	for _, c := range []struct {
		name, cookie string
		chain        []func(http.Handler) http.Handler
		sent         []string
		act          string
		want         string
	}{
		{"sign-in in place", "", nil, []string{""}, "start", "session"},
		{"sign-in in place, a cookie that is no token", "short", nil, []string{""}, "start", "session"},
		{"two sessions started in place, the last", "", nil, []string{""}, "start twice", "session"},
		{"renewal in the function", plantedToken, nil, []string{own}, "renew", "session"},
		{"renewed twice, the last", plantedToken, nil, []string{own}, "renew twice", "session"},
		{"another started", plantedToken, nil, []string{own}, "start", ""},
		{"another started, twice", plantedToken, nil, []string{own}, "start twice", ""},
		{"ended and started", plantedToken, nil, []string{own}, "end, start", ""},
		{"renewed, then another started", plantedToken, nil, []string{own}, "renew, start", ""},
		{"another started, then that renewed", plantedToken, nil, []string{own}, "start, renew", ""},
		{"renewed by the chain, another started", plantedToken, []func(http.Handler) http.Handler{renews}, []string{own}, "start", ""},
		{"a failure the function chose, its cookie sent", plantedToken, nil, []string{own}, "fail 409", "session"},
		{"renewal behind a chain that names", plantedToken, []func(http.Handler) http.Handler{naming("u1")}, []string{own}, "renew", "session"},
		{"nothing changed", plantedToken, nil, []string{own}, "nothing", ""},
		{"no one, nothing changed", "", nil, []string{""}, "nothing", ""},
		{"sign-out in place", plantedToken, nil, []string{own}, "end", ""},
		{"started and ended", plantedToken, nil, []string{own}, "start, end", ""},
		{"redirect", plantedToken, nil, []string{own}, "redirect", ""},
		{"page refresh", plantedToken, nil, []string{own}, "refresh", ""},
		{"a 503", plantedToken, nil, []string{own}, "fail 503", ""},
		{"a 500", plantedToken, nil, []string{own}, "panic", ""},
		{"no header sent", plantedToken, nil, nil, "renew", ""},
		{"no header sent, no session", "", nil, nil, "start", ""},
		{"a shared page", "", nil, []string{"?"}, "start", ""},
		{"another form", plantedToken, nil, []string{own + "0"}, "renew", ""},
		{"two headers", plantedToken, nil, []string{own, own}, "renew", ""},
		{"another session's page", plantedToken, nil, []string{other}, "renew", ""},
		{"a page of no one, signed in elsewhere", plantedToken, nil, []string{""}, "renew", ""},
		{"a session's page after its end elsewhere", "", nil, []string{own}, "start", ""},

		{"another name", "", []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "name", ""},
		{"a name's page, named and started", "", []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "name, start", ""},
		{"two names in place, the last", "", nil, []string{""}, "name twice", n("new")},
		{"sign-in of a name, the chain names no one", "", []func(http.Handler) http.Handler{naming("")}, []string{""}, "name", n("new")},
		{"sign-in of a name, no chain names", "", nil, []string{""}, "name", n("new")},
		{"a page of no one, named and started", "", nil, []string{""}, "name, start", n("new")},
		{"named no one", "", []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "name no one", ""},
		{"a name, a 503", "", []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "name, 503", ""},
		{"a name, redirect", "", []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "name, go", ""},
		{"a name, page refresh", "", []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "name, reload", ""},
		{"another name's page", "", []func(http.Handler) http.Handler{naming("u2")}, []string{n("u1")}, "name", ""},
		{"a page of no one, a name arrived", "", []func(http.Handler) http.Handler{naming("u2")}, []string{""}, "name", ""},
		{"a name's page, no chain names", "", nil, []string{n("u1")}, "name", ""},
		{"a name's page, a session started", plantedToken, []func(http.Handler) http.Handler{naming("u1")}, []string{n("u1")}, "renew", ""},
		{"a session's page, a name given", plantedToken, nil, []string{own}, "name", ""},
		{"a page of no one, a session arrived, named", plantedToken, nil, []string{""}, "name", ""},
		{"a page of no one, the chain names no one, started", "", []func(http.Handler) http.Handler{naming("")}, []string{""}, "start", ""},
	} {
		edit := arriving(c.cookie, c.sent...)
		withItemChain(t, procEndpoint.key, "uiVisitorTold.proc", c.chain...)
		call := postRuntime(Assets(), callPath+"uiVisitorTold.proc", `["`+c.act+`"]`, edit)
		wantNewTag(t, c.name+", call", call.Result().Header, c.want)
		form := submit(chained(visitorPage, c.chain...), "/?_form=uiVisitorTold.form", "What="+c.act, true, edit)
		wantNewTag(t, c.name+", form", form.Result().Header, c.want)
		for kind, rw := range map[string]*httptest.ResponseRecorder{"call": call, "form": form} {
			if c.want != "" && rw.Header().Get("Cache-Control") != "no-store" {
				t.Errorf("%s, %s: Cache-Control %q", c.name, kind, rw.Header().Values("Cache-Control"))
			}
		}
	}
}

// chained returns h as a route tree serves it behind middleware.
func chained(h http.Handler, middleware ...func(http.Handler) http.Handler) http.Handler {
	inner := formPost(behind(&link.Middleware{Package: "example.com/told", Own: middleware}, h))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { inner.ServeHTTP(install(rw, r)) })
}

// toldKinds sends one request of each kind, behind a chain of middleware,
// by an edit, and returns its status and header: with own those whose own
// function can start a session, which it does, else all.
func toldKinds(t *testing.T, own bool, middleware ...func(http.Handler) http.Handler) map[string]func(edit func(r *http.Request)) (int, http.Header) {
	t.Helper()
	act := "nothing"
	if own {
		act = "renew"
	}
	recorded := func(rw *httptest.ResponseRecorder) (int, http.Header) { return rw.Code, rw.Result().Header }
	server := liveServer(t)
	for item, kind := range map[string]string{
		"uiVisitorTold.proc": procEndpoint.key, "uiVisitorTold.stream": streamEndpoint.key, "uiVisitorTold.restart": streamEndpoint.key,
		"uiVisitorTold.shard": shardEndpoint.key, "uiVisitorTest.resource": resourceEndpoint.key, "uiVisitorTest.shard": shardEndpoint.key,
	} {
		withItemChain(t, kind, item, middleware...)
	}
	kinds := map[string]func(edit func(r *http.Request)) (int, http.Header){
		"call": func(edit func(r *http.Request)) (int, http.Header) {
			return recorded(postRuntime(Assets(), callPath+"uiVisitorTold.proc", `["`+act+`"]`, edit))
		},
		"stream": func(edit func(r *http.Request)) (int, http.Header) {
			return recorded(postRuntime(Assets(), streamPath+"uiVisitorTold.stream", `["`+act+`"]`, edit))
		},
		"form": func(edit func(r *http.Request)) (int, http.Header) {
			return recorded(submit(chained(visitorPage, middleware...), "/?_form=uiVisitorTold.form", "What="+act, true, edit))
		},
		"read: restarting stream": func(edit func(r *http.Request)) (int, http.Header) {
			return recorded(postRuntime(Assets(), streamPath+"uiVisitorTold.restart", `["`+act+`"]`, edit))
		},
		"read: attached stream": func(edit func(r *http.Request)) (int, http.Header) {
			_, id := openRaw(t, server, `{"shards":{}}`, func(r *http.Request) { edit(r); r.Header.Del(visitorHeader) })
			res := attachTo(t, server, "uiVisitorTold.restart", `["`+act+`"]`, id+".1", edit)
			return res.StatusCode, res.Header
		},
	}
	if own {
		kinds["read: shard"] = func(edit func(r *http.Request)) (int, http.Header) {
			return recorded(postRuntime(Assets(), shardPath+"uiVisitorTold.shard", `{"instance":"1","args":[],"signals":{}}`, edit))
		}
		return kinds
	}
	// The kinds whose own function starts no session.
	kinds["upload hook"] = func(edit func(r *http.Request)) (int, http.Header) {
		resetDirect()
		return recorded(directHookTo(chained(directPage, middleware...), "/forms/direct?_form=formsDirect&_upload=begin",
			`{"field":"Cover","name":"a.png","type":"image/png","size":3}`, edit))
	}
	kinds["read: shard"] = func(edit func(r *http.Request)) (int, http.Header) {
		return recorded(postRuntime(Assets(), shardPath+"uiVisitorTest.shard", `{"instance":"1","args":[],"signals":{}}`, edit))
	}
	kinds["read: resource"] = func(edit func(r *http.Request)) (int, http.Header) {
		return recorded(postRuntime(Assets(), resourcePath+"uiVisitorTest.resource", `[["1"]]`, edit))
	}
	kinds["read: live connection"] = func(edit func(r *http.Request)) (int, http.Header) {
		c := connect(t, server, liveBody("uiVisitorTest.shard"), edit)
		return c.res.StatusCode, c.res.Header
	}
	kinds["read: names update"] = func(edit func(r *http.Request)) (int, http.Header) {
		_, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.both"}), func(r *http.Request) { edit(r); r.Header.Del(visitorHeader) })
		res := postNames(t, server, namesBody(id, []string{"uiVisitorTest.shard"}), edit)
		if res.StatusCode == http.StatusConflict {
			return http.StatusOK, res.Header // its chain renewed the session: the page connects again
		}
		return res.StatusCode, res.Header
	}
	return kinds
}

// Every kind of request tells it, whether its function or its middleware,
// which runs before the check of the page's visitor, changed the session;
// with the page's own check passed, and never in an answer a shared cache
// keeps.
func TestVisitorToldByEveryKind(t *testing.T) {
	setDev(t, false)
	own := wantTag(sessionID(false, plantedToken))
	eachRenewal(t, func(t *testing.T, by string, kinds map[string]func(edit func(r *http.Request)) (int, http.Header)) {
		for kind, send := range kinds {
			for page, edit := range map[string]func(r *http.Request){"renewal": arriving(plantedToken, own), "sign-in": arriving("", "")} {
				what := by + ", " + kind + ", " + page
				status, h := send(edit)
				if status >= 300 {
					t.Errorf("%s: %d", what, status)
				}
				wantNewTag(t, what, h, "session")
				wantGone(t, what, h, "")
				if cache := h.Get("Cache-Control"); cache != "no-store" && (kind != "read: live connection" || cache != "no-cache, no-transform") {
					t.Errorf("%s: Cache-Control %q", what, cache)
				}
			}
		}
	})
}

// A page never adopts a visitor it was not rendered for: a request of
// visitor A's page that runs with B's session, which its function or its
// middleware renews, is refused or marked, and is told nothing of B; nor
// is one of a page of no one.
func TestVisitorNeverAdoptsAnother(t *testing.T) {
	setDev(t, false)
	other := wantTag(sessionID(false, otherToken))
	eachRenewal(t, func(t *testing.T, by string, kinds map[string]func(edit func(r *http.Request)) (int, http.Header)) {
		for kind, send := range kinds {
			what := by + ", " + kind
			status, h := send(arriving(plantedToken, other))
			wantNewTag(t, what, h, "")
			wantGone(t, what, h, "changed")
			if read := strings.HasPrefix(kind, "read: "); read && status != http.StatusOK || !read && status != http.StatusPreconditionFailed {
				t.Errorf("%s: status %d", what, status)
			}
			if strings.HasPrefix(kind, "read: ") || by == "middleware" {
				startedSession(t, what, h) // B's was renewed
			}
			_, h = send(arriving(plantedToken, ""))
			wantNewTag(t, what+", a page of no one", h, "")
			startedSession(t, what+", a page of no one", h)
		}
	})
	// The person swapped by StartSession over A's session: as far as the
	// framework knows another one, so A's page is told nothing and its acts
	// are refused, the one that came with the swap too.
	t.Run("swap by middleware", func(t *testing.T) {
		for page, c := range map[string]struct {
			tag   string
			chain []func(http.Handler) http.Handler
		}{
			"a session's page": {wantTag(sessionID(false, plantedToken)), []func(http.Handler) http.Handler{swaps}},
			"a name's page":    {wantNameTag("a"), []func(http.Handler) http.Handler{swaps, naming("b")}},
		} {
			for kind, send := range toldKinds(t, false, c.chain...) {
				what := page + ", " + kind
				visitorRuns.Store(0)
				status, h := send(arriving(plantedToken, c.tag))
				wantNewTag(t, what, h, "")
				wantGone(t, what, h, "changed")
				startedSession(t, what, h)
				if read := strings.HasPrefix(kind, "read: "); read && status != http.StatusOK || !read && status != http.StatusPreconditionFailed {
					t.Errorf("%s: status %d", what, status)
				}
			}
		}
		for fetch, edit := range pageFetches {
			wantRenewed(t, fetch, fetchRenewed(visitorPage, plantedToken, edit, swaps).Result().Header, false)
		}
	})
	t.Run("name", func(t *testing.T) {
		for kind, send := range toldKinds(t, false, naming("b")) {
			_, h := send(arriving("", wantNameTag("a")))
			wantNewTag(t, kind, h, "")
			wantGone(t, kind, h, "changed")
		}
		withItemChain(t, streamEndpoint.key, "uiVisitorTold.restart", naming("b"))
		rw := postRuntime(Assets(), streamPath+"uiVisitorTold.restart", `["name"]`, arriving("", wantNameTag("a")))
		if rw.Code != http.StatusOK {
			t.Errorf("a read that names another: %d %q", rw.Code, rw.Body)
		}
		wantNewTag(t, "a read that names another", rw.Result().Header, "")
	})
}

// A guard that answers itself after the chain renewed the session sends the
// new cookie, so its answer tells the tag, unless it is a redirect or a
// failure of the server; a name such a chain gave tells nothing: no check
// said which one the request arrived with.
func TestVisitorToldByAGuard(t *testing.T) {
	setDev(t, false)
	own := wantTag(sessionID(false, plantedToken))
	answer := func(status int) func(http.Handler) http.Handler {
		return refusing(nil, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
	}
	for name, c := range map[string]struct {
		chain []func(http.Handler) http.Handler
		sent  string
		want  string
	}{
		"401":                   {[]func(http.Handler) http.Handler{renews, refusing(nil, answer401)}, own, "session"},
		"303":                   {[]func(http.Handler) http.Handler{renews, refusing(nil, answer303)}, own, ""},
		"500":                   {[]func(http.Handler) http.Handler{renews, answer(500)}, own, ""},
		"401, another started":  {[]func(http.Handler) http.Handler{swaps, refusing(nil, answer401)}, own, ""},
		"401, another page":     {[]func(http.Handler) http.Handler{renews, refusing(nil, answer401)}, wantTag("another"), ""},
		"401, a name":           {[]func(http.Handler) http.Handler{naming("u1"), naming("u2"), refusing(nil, answer401)}, wantNameTag("u1"), ""},
		"401, a name, no one's": {[]func(http.Handler) http.Handler{naming("u2"), refusing(nil, answer401)}, "", ""},
	} {
		withItemChain(t, procEndpoint.key, "uiVisitorTold.proc", c.chain...)
		rw := postRuntime(Assets(), callPath+"uiVisitorTold.proc", `["nothing"]`, arriving(plantedToken, c.sent))
		wantNewTag(t, name, rw.Result().Header, c.want)
	}
}

// Requests that are none of a page on screen's parts are told nothing: a
// document's form post, whose header only another client sends, and a
// document's load. A page the runtime fetches: TestVisitorRenewedByAPageFetch.
func TestVisitorToldToNoOther(t *testing.T) {
	setDev(t, false)
	own := wantTag(sessionID(false, plantedToken))
	post := submit(visitorPage, "/?_form=uiVisitorTold.form", "What=start", false, arriving(plantedToken, own))
	wantNewTag(t, "document post", post.Result().Header, "")
	startedSession(t, "document post", post.Result().Header)
	load := fetchRenewed(visitorPage, plantedToken, sentTag(own), renews)
	wantNewTag(t, "document", load.Result().Header, "")
	startedSession(t, "document", load.Result().Header)
}

var (
	toldRead = NewResource1("uiVisitorTold.read", func(cx *Cx, n int) (int, error) { return n, nil })
	_        = NewProc1("uiVisitorTold.ride", func(cx *Cx, what string) string {
		toldActs[what](cx)
		cx.Refresh(toldRead)
		return what
	}, Refreshes(toldRead))
)

// The middleware of a resource that rides in an answer names the visitor of
// the request as it arrived, after the function ran: that name is neither
// the one the answer leaves nor one a page adopts.
func TestVisitorToldBesideARide(t *testing.T) {
	setDev(t, false)
	withItemChain(t, resourceEndpoint.key, "uiVisitorTold.read", naming("u1"))
	for _, c := range []struct {
		name, act, sent, want string
		chain                 []func(http.Handler) http.Handler
	}{
		{"another name", "name", wantNameTag("u1"), "", []func(http.Handler) http.Handler{naming("u1")}},
		{"a name given in place", "name", "", wantNameTag("new"), nil},
		{"a name kept", "nothing", wantNameTag("u1"), "", []func(http.Handler) http.Handler{naming("u1")}},
		{"a page of no one, the function's chain names none", "nothing", "", "", nil},
	} {
		withItemChain(t, procEndpoint.key, "uiVisitorTold.ride", c.chain...)
		rw := postRuntime(Assets(), callPath+"uiVisitorTold.ride", `{"args":["`+c.act+`"],"resources":[["uiVisitorTold.read",["1"]]]}`, arriving("", c.sent))
		if want := `{"result":["t","` + c.act + `"],"resources":[["i","1"]]}`; rw.Body.String() != want {
			t.Errorf("%s: %q, want %s", c.name, rw.Body, want)
		}
		wantNewTag(t, c.name, rw.Result().Header, c.want)
	}
}

// A native 3xx, which the script follows without reading it, tells nothing of
// a renewal to the request of a part of the page: as a handler outside a route
// tree answers it.
func TestVisitorNotToldByANative3xx(t *testing.T) {
	setDev(t, false)
	for status, want := range map[int]string{http.StatusOK: "session", http.StatusSeeOther: ""} {
		r := httptest.NewRequest(http.MethodPost, "/", nil)
		r.Header.Set(requestHeader, "1")
		arriving(plantedToken, wantTag(sessionID(false, plantedToken)))(r)
		rw := serveRecorded(r, renews(answers(status)).ServeHTTP)
		wantNewTag(t, http.StatusText(status), rw.Result().Header, want)
	}
}
