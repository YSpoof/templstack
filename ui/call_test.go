package ui

import (
	"context"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// postCall sends body to the procedure name with the headers the browser
// runtime sends; edit changes the request before it is served.
func postCall(name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postCallTo(newCallHandler(), name, body, edit)
}

// postCallTo is postCall to a given call endpoint.
func postCallTo(handler http.Handler, name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postRuntime(handler, callPath+name, body, edit)
}

// postRuntime sends body to path through handler with the headers the
// browser runtime sends with a call, a shard, resource or stream request;
// edit changes the request before it is served.
func postRuntime(handler http.Handler, path, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set(requestHeader, "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	handler.ServeHTTP(rw, r)
	return rw
}

type score int

// The procedures of these tests, with names unique in the package's tests.
var (
	callRuns   atomic.Int64
	callCount  = NewProc1("uiCallTest.count", func(cx *Cx, n int) int { callRuns.Add(1); return n })
	callInt    = NewProc1("uiCallTest.int", func(cx *Cx, n int) int { return n })
	callFloat  = NewProc1("uiCallTest.float", func(cx *Cx, f float64) float64 { return f })
	callString = NewProc1("uiCallTest.string", func(cx *Cx, s string) string { return s })
	callBool   = NewProc1("uiCallTest.bool", func(cx *Cx, b bool) bool { return !b })
	callNamed  = NewProc2("uiCallTest.named", func(cx *Cx, s score, by score) score { return s * by })
	callNone   = NewProc0("uiCallTest.none", func(cx *Cx) string { return "none" })
	callMixed  = NewProc3("uiCallTest.mixed", func(cx *Cx, n int, f float64, b bool) string {
		return render.Format(n) + " " + render.Format(f) + " " + render.Format(b)
	})
	callSignZero = NewProc1("uiCallTest.signZero", func(cx *Cx, f float64) bool { return math.Signbit(f) })
	callPanic    = NewProc0("uiCallTest.panic", func(cx *Cx) int { panic("secret detail") })
	callAbort    = NewProc0("uiCallTest.abort", func(cx *Cx) int { panic(http.ErrAbortHandler) })
	callSecret   = NewProc1("uiCallTest.secret", func(cx *Cx, n int) int { panic("boom") })
	callBadText  = NewProc0("uiCallTest.badText", func(cx *Cx) string { return "\xff" })

	// What uiCallTest.context saw of its context.
	contextRequest *http.Request
	contextValue   any
	callContext    = NewProc0("uiCallTest.context", func(cx *Cx) bool {
		contextRequest, contextValue = cx.Request(), cx.Context().Value(contextKey{})
		return true
	})
)

type contextKey struct{}

func TestCallRejected(t *testing.T) {
	setHeader := func(key, value string) func(r *http.Request) {
		return func(r *http.Request) { r.Header.Set(key, value) }
	}
	tests := []struct {
		name, proc, body string
		edit             func(r *http.Request)
		status           int
	}{
		{"unknown name", "uiCallTest.missing", `["1"]`, nil, http.StatusNotFound},
		{"name with slash", "uiCallTest.count/x", `["1"]`, nil, http.StatusNotFound},
		{"GET", "uiCallTest.count", `["1"]`, func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"no request header", "uiCallTest.count", `["1"]`, func(r *http.Request) { r.Header.Del("X-Templstack-Request") }, http.StatusForbidden},
		{"wrong request header", "uiCallTest.count", `["1"]`, setHeader("X-Templstack-Request", "true"), http.StatusForbidden},
		{"cross-site", "uiCallTest.count", `["1"]`, setHeader("Sec-Fetch-Site", "cross-site"), http.StatusForbidden},
		{"same-site", "uiCallTest.count", `["1"]`, setHeader("Sec-Fetch-Site", "same-site"), http.StatusForbidden},
		{"empty fetch site, foreign origin", "uiCallTest.count", `["1"]`, func(r *http.Request) {
			r.Header.Set("Sec-Fetch-Site", "")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"cross-origin without fetch site", "uiCallTest.count", `["1"]`, func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"simple request", "uiCallTest.count", `["1"]`, func(r *http.Request) {
			r.Header.Set("Content-Type", "text/plain")
			r.Header.Del("X-Templstack-Request")
		}, http.StatusForbidden},
		{"form body", "uiCallTest.count", `["1"]`, setHeader("Content-Type", "application/x-www-form-urlencoded"), http.StatusUnsupportedMediaType},
		{"no content type", "uiCallTest.count", `["1"]`, func(r *http.Request) { r.Header.Del("Content-Type") }, http.StatusUnsupportedMediaType},
		{"too large", "uiCallTest.count", `["1"]` + strings.Repeat(" ", maxBody), nil, http.StatusRequestEntityTooLarge},
		{"not JSON", "uiCallTest.count", `[`, nil, http.StatusBadRequest},
		{"trailing data", "uiCallTest.count", `["1"] []`, nil, http.StatusBadRequest},
		{"object", "uiCallTest.count", `{"0": "1"}`, nil, http.StatusBadRequest},
		{"null", "uiCallTest.none", `null`, nil, http.StatusBadRequest},
		{"empty body", "uiCallTest.none", ``, nil, http.StatusBadRequest},
		{"too few", "uiCallTest.count", `[]`, nil, http.StatusBadRequest},
		{"too many", "uiCallTest.count", `["1", "2"]`, nil, http.StatusBadRequest},
		{"unclosed", "uiCallTest.count", `["1"`, nil, http.StatusBadRequest},
		{"unclosed empty", "uiCallTest.none", `[`, nil, http.StatusBadRequest},
		{"text for int", "uiCallTest.count", `["x"]`, nil, http.StatusBadRequest},
		{"JSON number for int", "uiCallTest.count", `[1]`, nil, http.StatusBadRequest},
		{"fraction for int", "uiCallTest.count", `["1.5"]`, nil, http.StatusBadRequest},
		{"plus sign for int", "uiCallTest.count", `["+1"]`, nil, http.StatusBadRequest},
		{"int above 64 bits", "uiCallTest.count", `["9223372036854775808"]`, nil, http.StatusBadRequest},
		{"null for int", "uiCallTest.count", `[null]`, nil, http.StatusBadRequest},
		{"text for float", "uiCallTest.float", `["abc"]`, nil, http.StatusBadRequest},
		{"Go infinity spelling", "uiCallTest.float", `["+Inf"]`, nil, http.StatusBadRequest},
		{"JSON number for float", "uiCallTest.float", `[1.5]`, nil, http.StatusBadRequest},
		{"null for string", "uiCallTest.string", `[null]`, nil, http.StatusBadRequest},
		{"number for string", "uiCallTest.string", `[1]`, nil, http.StatusBadRequest},
		{"invalid UTF-8", "uiCallTest.string", "[\"\xff\"]", nil, http.StatusBadRequest},
		{"lone surrogate", "uiCallTest.string", `["` + `\` + `ud800"]`, nil, http.StatusBadRequest},
		{"text for bool", "uiCallTest.bool", `["true"]`, nil, http.StatusBadRequest},
		{"null for bool", "uiCallTest.bool", `[null]`, nil, http.StatusBadRequest},
	}
	for _, test := range tests {
		before := callRuns.Load()
		rw := postCall(test.proc, test.body, test.edit)
		if rw.Code != test.status {
			t.Errorf("%s: status %d, want %d (%s)", test.name, rw.Code, test.status, rw.Body)
		}
		if callRuns.Load() != before {
			t.Errorf("%s: the function ran", test.name)
		}
	}
	// An empty Sec-Fetch-Site is none: without Origin the request passes,
	// as one without the header does.
	if rw := postCall("uiCallTest.count", `["1"]`, setHeader("Sec-Fetch-Site", "")); rw.Code != http.StatusOK {
		t.Errorf("empty fetch site: status %d, want 200 (%s)", rw.Code, rw.Body)
	}
	if allow := postCall("uiCallTest.count", `["1"]`, func(r *http.Request) { r.Method = http.MethodPut }).Header().Get("Allow"); allow != "POST" {
		t.Errorf("Allow %q, want POST", allow)
	}
}

func TestCallSucceeds(t *testing.T) {
	tests := []struct {
		name, proc, body, want string
		edit                   func(r *http.Request)
	}{
		{"int", "uiCallTest.count", `["-21"]`, `["i","-21"]`, nil},
		{"int above 2^53", "uiCallTest.int", `["9007199254740993"]`, `["i","9007199254740993"]`, nil},
		{"int minimum", "uiCallTest.int", `["-9223372036854775808"]`, `["i","-9223372036854775808"]`, nil},
		{"float", "uiCallTest.float", `["0.30000000000000004"]`, `["f","0.30000000000000004"]`, nil},
		{"float exponent", "uiCallTest.float", `["1e+21"]`, `["f","1e+21"]`, nil},
		{"NaN", "uiCallTest.float", `["NaN"]`, `["f","NaN"]`, nil},
		{"infinity", "uiCallTest.float", `["-Infinity"]`, `["f","-Infinity"]`, nil},
		{"negative zero", "uiCallTest.float", `["-0"]`, `["f","-0"]`, nil},
		{"negative zero arrives", "uiCallTest.signZero", `["-0"]`, `["b",true]`, nil},
		{"string", "uiCallTest.string", `["a\"b<&>"]`, `["t","a\"b<&>"]`, nil},
		{"string outside the basic plane", "uiCallTest.string", `["😀𝄞"]`, `["t","😀𝄞"]`, nil},
		{"escaped surrogate pair", "uiCallTest.string", `["` + `\` + `ud83d` + `\` + `ude00"]`, `["t","😀"]`, nil},
		{"bool", "uiCallTest.bool", `[false]`, `["b",true]`, nil},
		{"named types", "uiCallTest.named", `["6", "7"]`, `["i","42"]`, nil},
		{"no arguments", "uiCallTest.none", ` [ ] `, `["t","none"]`, nil},
		{"three arguments", "uiCallTest.mixed", `["1","2.5",true]`, `["t","1 2.5 true"]`, nil},
		{"media type parameters", "uiCallTest.none", `[]`, `["t","none"]`,
			func(r *http.Request) { r.Header.Set("Content-Type", "Application/JSON; charset=utf-8") }},
		{"no fetch site", "uiCallTest.none", `[]`, `["t","none"]`, func(r *http.Request) { r.Header.Del("Sec-Fetch-Site") }},
		{"same-origin Origin", "uiCallTest.none", `[]`, `["t","none"]`, func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "http://"+r.Host)
		}},
		{"zero", "uiCallTest.int", `["0"]`, `["i","0"]`, nil},
		{"float below one", "uiCallTest.float", `["-0.5"]`, `["f","-0.5"]`, nil},
		{"fetch site none", "uiCallTest.none", `[]`, `["t","none"]`, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "none") }},
		{"body of exactly 1 MiB", "uiCallTest.none", `[]` + strings.Repeat(" ", maxBody-2), `["t","none"]`, nil},
	}
	for _, test := range tests {
		rw := postCall(test.proc, test.body, test.edit)
		if rw.Code != http.StatusOK || rw.Body.String() != test.want {
			t.Errorf("%s: status %d, body %s; want 200, %s", test.name, rw.Code, rw.Body, test.want)
		}
		if got := rw.Header().Get("Content-Type"); got != "application/json" {
			t.Errorf("%s: Content-Type %q", test.name, got)
		}
		if got := rw.Header().Get("Cache-Control"); got != "no-store" {
			t.Errorf("%s: Cache-Control %q", test.name, got)
		}
	}
}

func TestCallContextCarriesRequest(t *testing.T) {
	var sent *http.Request
	rw := postCall("uiCallTest.context", `[]`, func(r *http.Request) {
		*r = *r.WithContext(context.WithValue(r.Context(), contextKey{}, "v"))
		sent = r
	})
	if rw.Code != http.StatusOK || contextRequest != sent || contextValue != "v" {
		t.Errorf("status %d, request %p (sent %p), context value %v", rw.Code, contextRequest, sent, contextValue)
	}
}

func TestCallPanic(t *testing.T) {
	log := captureCallLog(t)
	rw := postCall("uiCallTest.panic", `[]`, nil)
	if rw.Code != http.StatusInternalServerError || strings.Contains(rw.Body.String(), "secret") {
		t.Errorf("status %d, body %q; want 500 without the panic text", rw.Code, rw.Body)
	}
	for _, want := range []string{"uiCallTest.panic", "secret detail", "call_test.go"} {
		if !strings.Contains(log.String(), want) {
			t.Errorf("log does not hold %q: %s", want, log)
		}
	}
}

// The codec writes a result string that is not valid UTF-8 with U+FFFD in
// place of the invalid bytes.
func TestCallResultInvalidUTF8(t *testing.T) {
	if rw := postCall("uiCallTest.badText", `[]`, nil); rw.Code != http.StatusOK || rw.Body.String() != "[\"t\",\"\uFFFD\"]" {
		t.Errorf("%d %q, want 200 with U+FFFD", rw.Code, rw.Body)
	}
}

// person and reply are a struct argument and a struct result of the
// vocabulary.
type person struct {
	Name string
	Age  int
}

type reply struct {
	Greeting string
	Ids      []int
}

var callGreet = NewProc2("uiCallTest.greet", func(cx *Cx, p person, weights []float64) reply {
	sum := 0.0
	for _, w := range weights {
		sum += w
	}
	return reply{Greeting: fmt.Sprintf("hi %s (%d), %g", p.Name, p.Age, sum), Ids: []int{9007199254740993}}
})

// TestCallStructAndSlice uses the bytes the browser sends and receives:
// numbers as strings, struct fields by name, the result as [TYPE, value].
func TestCallStructAndSlice(t *testing.T) {
	rw := postCall("uiCallTest.greet", `[{"Name":"Ann","Age":"30"},["1","2.5"]]`, nil)
	want := `["{Greeting:t,Ids:[i]}",{"Greeting":"hi Ann (30), 3.5","Ids":["9007199254740993"]}]`
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("%d %s\nwant 200 %s", rw.Code, rw.Body, want)
	}
	for name, body := range map[string]string{
		"missing field":     `[{"Name":"Ann"},[]]`,
		"unknown field":     `[{"Name":"Ann","Age":"30","Extra":"1"},[]]`,
		"number not text":   `[{"Name":"Ann","Age":30},[]]`,
		"null slice":        `[{"Name":"Ann","Age":"30"},null]`,
		"element of a kind": `[{"Name":"Ann","Age":"30"},[true]]`,
	} {
		if rw := postCall("uiCallTest.greet", body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400 (%s)", name, rw.Code, rw.Body)
		}
	}
}

func TestCallRepanicsAbortHandler(t *testing.T) {
	defer func() {
		if p := recover(); p != http.ErrAbortHandler {
			t.Errorf("recovered %v, want http.ErrAbortHandler", p)
		}
	}()
	postCall("uiCallTest.abort", `[]`, nil)
}

var mountedDouble = NewProc1("uiCallTest.mounted", func(cx *Cx, n int) int { return n * 2 })

func TestCallEndpointIsServedByAssets(t *testing.T) {
	_ = mountedDouble
	request := httptest.NewRequest(http.MethodPost, AssetsPath+"call/uiCallTest.mounted", strings.NewReader(`["21"]`))
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("X-Templstack-Request", "1")
	response := httptest.NewRecorder()
	Assets().ServeHTTP(response, request)
	if response.Code != http.StatusOK || strings.TrimSpace(response.Body.String()) != `["i","42"]` {
		t.Fatalf("status %d, body %q", response.Code, response.Body.String())
	}
}

// countingReader counts the bytes read through it.
type countingReader struct {
	r io.Reader
	n int
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.n += n
	return n, err
}

func TestCallStopsAtFirstExtraArgument(t *testing.T) {
	body := "[" + strings.Repeat("0,", 400_000) + "0]"
	counter := &countingReader{r: strings.NewReader(body)}
	rw := postCall("uiCallTest.none", "", func(r *http.Request) { r.Body = io.NopCloser(counter) })
	if rw.Code != http.StatusBadRequest {
		t.Errorf("status %d, want 400 (%s)", rw.Code, rw.Body)
	}
	if counter.n > len(body)/10 {
		t.Errorf("read %d of %d bytes, want far fewer", counter.n, len(body))
	}
}

func TestCallPreflightRefused(t *testing.T) {
	r := httptest.NewRequest(http.MethodOptions, callPath+"uiCallTest.count", nil)
	r.Header.Set("Origin", "https://evil.example")
	r.Header.Set("Access-Control-Request-Method", "POST")
	r.Header.Set("Access-Control-Request-Headers", "x-templstack-request")
	rw := httptest.NewRecorder()
	Assets().ServeHTTP(rw, r)
	if rw.Code != http.StatusMethodNotAllowed {
		t.Errorf("status %d, want 405", rw.Code)
	}
	for key := range rw.Header() {
		if strings.HasPrefix(key, "Access-Control-Allow") {
			t.Errorf("preflight answered with %s", key)
		}
	}
}

func TestCallLogHoldsNoArguments(t *testing.T) {
	log := captureCallLog(t)
	if rw := postCall("uiCallTest.secret", `["987654321"]`, nil); rw.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, want 500", rw.Code)
	}
	text := strings.ToLower(log.String())
	for _, secret := range []string{"987654321", "3ade68b1"} {
		if strings.Contains(text, secret) {
			t.Errorf("log holds the argument as %s: %s", secret, log)
		}
	}
	for _, want := range []string{"boom", "call_test.go"} {
		if !strings.Contains(text, want) {
			t.Errorf("log does not hold %q: %s", want, log)
		}
	}
}

// Scenario "Behind a proxy": a reverse proxy rewrote Host, and the browser
// sends no Sec-Fetch-Site, so the Origin check refuses the call until the
// application trusts the origin the browser sees.
func TestCallBehindProxy(t *testing.T) {
	log := captureShardLog(t)

	behindProxy := func(r *http.Request) {
		r.Header.Del("Sec-Fetch-Site")
		r.Host = "app.internal:8080"
		r.Header.Set("Origin", "https://shop.example")
	}
	// An endpoint with a protection of its own, so the test leaves the
	// program's trusted origins alone and can run again in one process.
	protection := http.NewCrossOriginProtection()
	calls := newCallHandlerWith(protection)
	if rw := postCallTo(calls, "uiCallTest.none", `[]`, behindProxy); rw.Code != http.StatusForbidden {
		t.Fatalf("status %d, want 403 before the origin is trusted", rw.Code)
	}
	if !strings.Contains(log.String(), "procedure call refused") || !strings.Contains(log.String(), "cross-origin") {
		t.Errorf("debug log %q does not say why", log.String())
	}
	if err := protection.AddTrustedOrigin("https://shop.example"); err != nil {
		t.Fatal(err)
	}
	if rw := postCallTo(calls, "uiCallTest.none", `[]`, behindProxy); rw.Code != http.StatusOK || rw.Body.String() != `["t","none"]` {
		t.Errorf("after trusting the origin: %d %s, want 200", rw.Code, rw.Body)
	}
	// Trust covers the proxy's case only: a call the browser marks as
	// cross-site stays refused.
	if rw := postCallTo(calls, "uiCallTest.none", `[]`, func(r *http.Request) {
		behindProxy(r)
		r.Header.Set("Sec-Fetch-Site", "cross-site")
	}); rw.Code != http.StatusForbidden {
		t.Errorf("cross-site from a trusted origin: status %d, want 403", rw.Code)
	}
	// TrustOrigin forwards to the program's protection. Trusting the same
	// origin again is harmless, so this part also runs repeatedly.
	if err := TrustOrigin("https://trusted.example"); err != nil {
		t.Fatal(err)
	}
	if rw := postCall("uiCallTest.none", `[]`, func(r *http.Request) {
		behindProxy(r)
		r.Header.Set("Origin", "https://trusted.example")
	}); rw.Code != http.StatusOK {
		t.Errorf("after TrustOrigin: status %d, want 200", rw.Code)
	}
	if err := TrustOrigin("not an origin"); err == nil {
		t.Error("TrustOrigin accepted a malformed origin")
	}
}
