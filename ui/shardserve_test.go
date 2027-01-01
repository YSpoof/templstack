package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx"
)

// postShardTo sends body to the shard name through handler, with the
// headers the browser runtime sends; edit changes the request first.
func postShardTo(handler http.Handler, name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postRuntime(handler, shardPath+name, body, edit)
}

// postShard is postShardTo through a handler with a protection of its own.
func postShard(name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postShardTo(newShardHandlerWith(http.NewCrossOriginProtection()), name, body, edit)
}

// shardRuns counts the runs of the functions of the shards below.
var shardRuns atomic.Int64

// counted returns a shard function's result after counting the run.
func counted(c templ.Component) templ.Component {
	shardRuns.Add(1)
	return c
}

// The shards of these tests, with names unique in the package's tests.
var (
	shardPlain = NewShard2("uiShardTest.plain", func(n int, label string) templ.Component {
		return counted(text(fmt.Sprintf("<li>%s %d</li>", label, n)))
	})
	shardStruct = NewShard2("uiShardTest.struct", func(f shardForm, ok bool) templ.Component {
		return counted(text(fmt.Sprintf("%s %v %v", f.Name, f.Tags, ok)))
	})
	shardNone   = NewShard0("uiShardTest.none", func() templ.Component { return counted(text("none")) })
	shardSignal = NewShard2("uiShardTest.signal", func(q rx.Signal[string], n int) templ.Component {
		return counted(text(q.Get()))
	})
	shardTwo = NewShard2("uiShardTest.two", func(a rx.Signal[string], b rx.Signal[int]) templ.Component {
		return counted(text("two"))
	})
	shardState = NewShard0("uiShardTest.state", func() templ.Component {
		return counted(templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "local "+fmt.Sprint(rx.State(ctx, 0).Get()))
			return err
		}))
	})
	shardPanic     = NewShard0("uiShardTest.panic", func() templ.Component { panic("secret detail") })
	shardRenderErr = NewShard0("uiShardTest.renderPanic", func() templ.Component {
		return templ.ComponentFunc(func(context.Context, io.Writer) error { panic("secret render") })
	})
	shardNil      = NewShard0("uiShardTest.nil", func() templ.Component { return nil })
	shardAbort    = NewShard0("uiShardTest.abort", func() templ.Component { panic(http.ErrAbortHandler) })
	shardNotFound = NewShard0("uiShardTest.notFound", func() templ.Component { return NotFound(text("gone")) })

	// What uiShardTest.request saw of its request.
	shardSeen    *http.Request
	shardRequest = NewShard0("uiShardTest.request", func() templ.Component {
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			shardSeen = Request(ctx)
			return nil
		})
	})
)

func TestShardRejected(t *testing.T) {
	setHeader := func(key, value string) func(r *http.Request) {
		return func(r *http.Request) { r.Header.Set(key, value) }
	}
	plain := func(instance, args, signals string) string {
		return `{"instance":` + instance + `,"args":` + args + `,"signals":` + signals + `}`
	}
	ok := plain(`"1"`, `["10","go"]`, `{}`)
	signal := func(arg string) string { return plain(`"1"`, `[`+arg+`,"10"]`, `{}`) }
	scoped := func(signals string) string { return plain(`"1"`, `["10","go"]`, signals) }
	tooMany := make([]string, maxScopedSignals+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf(`"1:%d":["i","0"]`, i)
	}
	tests := []struct {
		name, shard, body string
		edit              func(r *http.Request)
		status            int
	}{
		{"unknown name", "uiShardTest.missing", ok, nil, http.StatusNotFound},
		{"name with slash", "uiShardTest.plain/x", ok, nil, http.StatusNotFound},
		{"procedure name", "uiCallTest.count", ok, nil, http.StatusNotFound},
		{"GET", "uiShardTest.plain", ok, func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"no request header", "uiShardTest.plain", ok, func(r *http.Request) { r.Header.Del("X-Templstack-Request") }, http.StatusForbidden},
		{"wrong request header", "uiShardTest.plain", ok, setHeader("X-Templstack-Request", "true"), http.StatusForbidden},
		{"cross-site", "uiShardTest.plain", ok, setHeader("Sec-Fetch-Site", "cross-site"), http.StatusForbidden},
		{"same-site", "uiShardTest.plain", ok, setHeader("Sec-Fetch-Site", "same-site"), http.StatusForbidden},
		{"empty fetch site, foreign origin", "uiShardTest.plain", ok, func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"cross-origin without fetch site", "uiShardTest.plain", ok, func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"form body", "uiShardTest.plain", ok, setHeader("Content-Type", "application/x-www-form-urlencoded"), http.StatusUnsupportedMediaType},
		{"no content type", "uiShardTest.plain", ok, func(r *http.Request) { r.Header.Del("Content-Type") }, http.StatusUnsupportedMediaType},
		{"too large", "uiShardTest.plain", ok + strings.Repeat(" ", maxBody), nil, http.StatusRequestEntityTooLarge},

		{"not JSON", "uiShardTest.plain", `{`, nil, http.StatusBadRequest},
		{"empty body", "uiShardTest.plain", ``, nil, http.StatusBadRequest},
		{"null", "uiShardTest.plain", `null`, nil, http.StatusBadRequest},
		{"array", "uiShardTest.plain", `["10","go"]`, nil, http.StatusBadRequest},
		{"trailing data", "uiShardTest.plain", ok + ` {}`, nil, http.StatusBadRequest},
		{"invalid UTF-8", "uiShardTest.plain", plain(`"1"`, "[\"10\",\"\xff\"]", `{}`), nil, http.StatusBadRequest},
		{"unknown member", "uiShardTest.plain", `{"instance":"1","args":["10","go"],"signals":{},"extra":1}`, nil, http.StatusBadRequest},
		{"member in other case", "uiShardTest.plain", `{"Instance":"1","args":["10","go"],"signals":{}}`, nil, http.StatusBadRequest},
		{"repeated member", "uiShardTest.plain", `{"instance":"1","instance":"2","args":["10","go"],"signals":{}}`, nil, http.StatusBadRequest},
		{"repeated signal key", "uiShardTest.plain", scoped(`{"1:0":["i","1"],"1:0":["i","2"]}`), nil, http.StatusBadRequest},
		{"no instance", "uiShardTest.plain", `{"args":["10","go"],"signals":{}}`, nil, http.StatusBadRequest},
		{"no args", "uiShardTest.plain", `{"instance":"1","signals":{}}`, nil, http.StatusBadRequest},
		{"no signals", "uiShardTest.plain", `{"instance":"1","args":["10","go"]}`, nil, http.StatusBadRequest},
		{"null args", "uiShardTest.plain", plain(`"1"`, `null`, `{}`), nil, http.StatusBadRequest},
		{"null signals", "uiShardTest.plain", plain(`"1"`, `["10","go"]`, `null`), nil, http.StatusBadRequest},
		{"null instance", "uiShardTest.plain", plain(`null`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},

		{"number instance", "uiShardTest.plain", plain(`1`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"empty instance", "uiShardTest.plain", plain(`""`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance zero", "uiShardTest.plain", plain(`"0"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance leading zero", "uiShardTest.plain", plain(`"01"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance trailing dot", "uiShardTest.plain", plain(`"1."`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance two dots", "uiShardTest.plain", plain(`"1..2"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance letters", "uiShardTest.plain", plain(`"a"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance with a colon", "uiShardTest.plain", plain(`"1:0"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance nine levels", "uiShardTest.plain", plain(`"1.2.3.4.5.6.7.8.9"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},
		{"instance number too long", "uiShardTest.plain", plain(`"1234567"`, `["10","go"]`, `{}`), nil, http.StatusBadRequest},

		{"signal of another instance", "uiShardTest.plain", scoped(`{"2:0":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal of an instance with the same prefix", "uiShardTest.plain", scoped(`{"10:0":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal of the parent", "uiShardTest.plain", plain(`"1.2"`, `["10","go"]`, `{"1:0":["i","1"]}`), nil, http.StatusBadRequest},
		{"page signal in signals", "uiShardTest.plain", scoped(`{"0":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal counter with leading zero", "uiShardTest.plain", scoped(`{"1:01":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal counter letters", "uiShardTest.plain", scoped(`{"1:x":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal with two colons", "uiShardTest.plain", scoped(`{"1:0:0":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal without instance", "uiShardTest.plain", scoped(`{":0":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal key too deep", "uiShardTest.plain", scoped(`{"1` + strings.Repeat(".1", 60) + `:0":["i","1"]}`), nil, http.StatusBadRequest},
		{"signal value not a pair", "uiShardTest.plain", scoped(`{"1:0":"1"}`), nil, http.StatusBadRequest},
		{"signal value of three", "uiShardTest.plain", scoped(`{"1:0":["i","1","x"]}`), nil, http.StatusBadRequest},
		{"signal value without type", "uiShardTest.plain", scoped(`{"1:0":[1,"1"]}`), nil, http.StatusBadRequest},
		{"signal value null", "uiShardTest.plain", scoped(`{"1:0":null}`), nil, http.StatusBadRequest},
		{"too many signals", "uiShardTest.plain", scoped(`{` + strings.Join(tooMany, ",") + `}`), nil, http.StatusBadRequest},

		{"too few arguments", "uiShardTest.plain", plain(`"1"`, `["10"]`, `{}`), nil, http.StatusBadRequest},
		{"too many arguments", "uiShardTest.plain", plain(`"1"`, `["10","go","x"]`, `{}`), nil, http.StatusBadRequest},
		{"arguments for none", "uiShardTest.none", plain(`"1"`, `["10"]`, `{}`), nil, http.StatusBadRequest},
		{"text for int", "uiShardTest.plain", plain(`"1"`, `["x","go"]`, `{}`), nil, http.StatusBadRequest},
		{"JSON number for int", "uiShardTest.plain", plain(`"1"`, `[10,"go"]`, `{}`), nil, http.StatusBadRequest},
		{"null for string", "uiShardTest.plain", plain(`"1"`, `["10",null]`, `{}`), nil, http.StatusBadRequest},
		{"signal entry for a plain argument", "uiShardTest.plain", plain(`"1"`, `[[0,"i","10"],"go"]`, `{}`), nil, http.StatusBadRequest},
		{"struct with unknown field", "uiShardTest.struct", plain(`"1"`, `[{"Name":"a","Tags":[],"X":"1"},true]`, `{}`), nil, http.StatusBadRequest},
		{"struct missing field", "uiShardTest.struct", plain(`"1"`, `[{"Name":"a"},true]`, `{}`), nil, http.StatusBadRequest},

		// Scenario "Forged value", and the other forms of a signal argument.
		{"string for an int signal", "uiShardTest.two", plain(`"1"`, `[[0,"t","a"],[1,"i","x"]]`, `{}`), nil, http.StatusBadRequest},
		{"plain value for a signal", "uiShardTest.signal", signal(`"go"`), nil, http.StatusBadRequest},
		{"signal of two", "uiShardTest.signal", signal(`[0,"t"]`), nil, http.StatusBadRequest},
		{"signal of four", "uiShardTest.signal", signal(`[0,"t","go","x"]`), nil, http.StatusBadRequest},
		{"negative identity", "uiShardTest.signal", signal(`[-1,"t","go"]`), nil, http.StatusBadRequest},
		{"fraction identity", "uiShardTest.signal", signal(`[1.5,"t","go"]`), nil, http.StatusBadRequest},
		{"exponent identity", "uiShardTest.signal", signal(`[1e3,"t","go"]`), nil, http.StatusBadRequest},
		{"identity above 2^53", "uiShardTest.signal", signal(`[9007199254740992,"t","go"]`), nil, http.StatusBadRequest},
		{"identity of letters", "uiShardTest.signal", signal(`["abc","t","go"]`), nil, http.StatusBadRequest},
		{"number text identity", "uiShardTest.signal", signal(`["0","t","go"]`), nil, http.StatusBadRequest},
		{"null identity", "uiShardTest.signal", signal(`[null,"t","go"]`), nil, http.StatusBadRequest},
		{"identity of the own scope", "uiShardTest.signal", signal(`["1:0","t","go"]`), nil, http.StatusBadRequest},
		{"identity of a nested scope", "uiShardTest.signal", signal(`["1.1:0","t","go"]`), nil, http.StatusBadRequest},
		{"type of another value", "uiShardTest.signal", signal(`[0,"i","1"]`), nil, http.StatusBadRequest},
		{"signal type for the value type", "uiShardTest.signal", signal(`[0,"st","go"]`), nil, http.StatusBadRequest},
		{"type not text", "uiShardTest.signal", signal(`[0,1,"go"]`), nil, http.StatusBadRequest},
		{"value that does not decode", "uiShardTest.signal", signal(`[0,"t",5]`), nil, http.StatusBadRequest},
		{"one signal with two types", "uiShardTest.two", plain(`"1"`, `[[0,"t","a"],[0,"i","1"]]`, `{}`), nil, http.StatusBadRequest},
	}
	for _, test := range tests {
		before := shardRuns.Load()
		rw := postShard(test.shard, test.body, test.edit)
		if rw.Code != test.status {
			t.Errorf("%s: status %d, want %d (%s)", test.name, rw.Code, test.status, rw.Body)
		}
		if shardRuns.Load() != before {
			t.Errorf("%s: the function ran", test.name)
		}
		if got := rw.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control %q", test.name, got)
		}
	}
	// An empty Sec-Fetch-Site is none: without Origin the request passes,
	// as one without the header does.
	if rw := postShard("uiShardTest.plain", ok, setHeader("Sec-Fetch-Site", "")); rw.Code != http.StatusOK {
		t.Errorf("empty fetch site: status %d, want 200 (%s)", rw.Code, rw.Body)
	}
	if allow := postShard("uiShardTest.plain", ok, func(r *http.Request) { r.Method = http.MethodPut }).Header().Get("Allow"); allow != "POST" {
		t.Errorf("Allow %q, want POST", allow)
	}
}

func TestShardRenders(t *testing.T) {
	withTokens(t, false) // the token header has a test of its own
	const noArgs = `{"instance":"1","args":[],"signals":{}}`
	tests := []struct {
		name, shard, body, want string
		edit                    func(r *http.Request)
	}{
		{"plain arguments", "uiShardTest.plain", `{"instance":"1","args":["10","go"],"signals":{}}`, "<li>go 10</li>", nil},
		{"members in any order", "uiShardTest.plain", ` {"signals":{},"args":["-3","a<b"],"instance":"2.1"} `, "<li>a<b -3</li>", nil},
		{"deepest instance", "uiShardTest.plain", `{"instance":"1.2.3.4.5.6.7.999999","args":["0",""],"signals":{}}`, "<li> 0</li>", nil},
		{"struct argument", "uiShardTest.struct", `{"instance":"3","args":[{"Tags":["x","y"],"Name":"n"},false],"signals":{}}`, "n [x y] false", nil},
		{"no arguments", "uiShardTest.none", `{"instance":"1","args":[],"signals":{}}`, "none", nil},
		{"status of the render ignored", "uiShardTest.notFound", `{"instance":"1","args":[],"signals":{}}`, "gone", nil},
		{"no fetch site", "uiShardTest.none", `{"instance":"1","args":[],"signals":{}}`, "none", func(r *http.Request) { r.Header.Del("Sec-Fetch-Site") }},
		{"fetch site none", "uiShardTest.none", `{"instance":"1","args":[],"signals":{}}`, "none", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "none") }},
		{"media type parameters", "uiShardTest.none", `{"instance":"1","args":[],"signals":{}}`, "none",
			func(r *http.Request) { r.Header.Set("Content-Type", "Application/JSON; charset=utf-8") }},
		{"body of exactly 1 MiB", "uiShardTest.none", noArgs + strings.Repeat(" ", maxBody-len(noArgs)), "none", nil},
	}
	for _, test := range tests {
		rw := postShard(test.shard, test.body, test.edit)
		if rw.Code != http.StatusOK || rw.Body.String() != test.want {
			t.Errorf("%s: status %d, body %q; want 200, %q", test.name, rw.Code, rw.Body, test.want)
		}
		for key, want := range map[string]string{"Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-store", "X-Templstack-Token": ""} {
			if got := rw.Header().Get(key); got != want {
				t.Errorf("%s: %s %q, want %q", test.name, key, got, want)
			}
		}
	}
}

func TestShardRequestIsTheShardRequest(t *testing.T) {
	rw := postShard("uiShardTest.request", `{"instance":"1","args":[],"signals":{}}`, nil)
	if rw.Code != http.StatusOK || shardSeen == nil {
		t.Fatalf("status %d, request %v", rw.Code, shardSeen)
	}
	if shardSeen.Method != http.MethodPost || shardSeen.URL.Path != shardPath+"uiShardTest.request" {
		t.Errorf("the shard saw %s %s", shardSeen.Method, shardSeen.URL.Path)
	}
	if Request(shardSeen.Context()) != shardSeen {
		t.Error("the request's context does not carry the shard's render context")
	}
}

func TestShardFailures(t *testing.T) {
	for _, test := range []struct{ shard, secret string }{
		{"uiShardTest.panic", "secret detail"},
		{"uiShardTest.renderPanic", "secret render"},
		{"uiShardTest.nil", "no component"},
	} {
		log := captureShardLog(t)
		rw := postShard(test.shard, `{"instance":"1","args":[],"signals":{}}`, nil)
		if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "secret") || strings.Contains(rw.Body.String(), "component") {
			t.Errorf("%s: status %d, body %q; want 500 without detail", test.shard, rw.Code, rw.Body)
		}
		for _, want := range []string{test.shard, test.secret, "ui: shard failed"} {
			if !strings.Contains(log.String(), want) {
				t.Errorf("%s: log does not hold %q: %s", test.shard, want, log)
			}
		}
	}
}

func TestShardRepanicsAbortHandler(t *testing.T) {
	defer func() {
		if p := recover(); p != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", p)
		}
	}()
	postShard("uiShardTest.abort", `{"instance":"1","args":[],"signals":{}}`, nil)
}

// A reverse proxy rewrote Host and the browser sends no Sec-Fetch-Site: the
// request passes once the origin is trusted, as procedure calls do.
func TestShardBehindProxy(t *testing.T) {
	log := captureShardLog(t)
	behindProxy := func(r *http.Request) {
		r.Header.Del("Sec-Fetch-Site")
		r.Host = "app.internal:8080"
		r.Header.Set("Origin", "https://shop.example")
	}
	protection := http.NewCrossOriginProtection()
	shards := newShardHandlerWith(protection)
	body := `{"instance":"1","args":[],"signals":{}}`
	if rw := postShardTo(shards, "uiShardTest.none", body, behindProxy); rw.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403 before the origin is trusted", rw.Code)
	}
	if !strings.Contains(log.String(), "shard request refused") || !strings.Contains(log.String(), "shard=uiShardTest.none") {
		t.Errorf("debug log %q does not say why", log.String())
	}
	if err := protection.AddTrustedOrigin("https://shop.example"); err != nil {
		t.Fatal(err)
	}
	if rw := postShardTo(shards, "uiShardTest.none", body, behindProxy); rw.Code != http.StatusOK || rw.Body.String() != "none" {
		t.Errorf("after trusting the origin: %d %s, want 200", rw.Code, rw.Body)
	}
	if rw := postShardTo(shards, "uiShardTest.none", body, func(r *http.Request) {
		behindProxy(r)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
	}); rw.Code != http.StatusForbidden {
		t.Errorf("cross-site from a trusted origin: status %d, want 403", rw.Code)
	}
}

func TestShardEndpointIsServedByAssets(t *testing.T) {
	rw := postShardTo(Assets(), "uiShardTest.plain", `{"instance":"1","args":["21","x"],"signals":{}}`, nil)
	if rw.Code != http.StatusOK || rw.Body.String() != "<li>x 21</li>" {
		t.Fatalf("status %d, body %q", rw.Code, rw.Body)
	}
	if rw := postShardTo(Assets(), "uiShardTest.missing", `{}`, nil); rw.Code != http.StatusNotFound {
		t.Errorf("unknown shard through Assets: status %d", rw.Code)
	}
}

// The shards are used through the endpoint only; this keeps them referenced.
var _ = []any{shardPlain, shardStruct, shardNone, shardSignal, shardTwo, shardState, shardPanic,
	shardRenderErr, shardNil, shardAbort, shardNotFound, shardRequest}

// An instance that nests the shards its content places beyond the limit is
// the client's failure: 400, and no error in the log.
func TestShardInstanceTooDeep(t *testing.T) {
	name := uniqueShardName("tooDeep")
	var deep Shard1[int]
	deep = NewShard1(name, func(n int) templ.Component {
		if n == 0 {
			return text("bottom")
		}
		return deep.Component(n - 1)
	})
	log := captureShardLog(t)
	rw := postShard(name, `{"instance":"1.1.1.1.1.1.1.1","args":["1"],"signals":{}}`, nil)
	if rw.Code != http.StatusBadRequest || strings.Contains(log.String(), "level=ERROR") {
		t.Errorf("status %d, body %q, log %q; want 400 without an error in the log", rw.Code, rw.Body, log)
	}
	if rw := postShard(name, `{"instance":"1.1.1.1.1.1.1.1","args":["0"],"signals":{}}`, nil); rw.Code != http.StatusOK {
		t.Errorf("eight levels without a nested shard: status %d, body %q", rw.Code, rw.Body)
	}
}

// A shard of another visitor's page is rendered and marked.
func TestShardVisitor(t *testing.T) {
	testReadVisitor(t, http.StatusOK, func(edit func(r *http.Request)) (int, http.Header) {
		rw := postRuntime(Assets(), shardPath+"uiVisitorTest.shard", `{"instance":"1","args":[],"signals":{}}`, edit)
		return rw.Code, rw.Result().Header
	})
}
