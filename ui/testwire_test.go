package ui

import (
	"bytes"
	"math"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/ui/internal/link"
)

// The types and declarations of the test helpers' wire tests.
type (
	wireID    int
	wireCount int
	wireTags  []string
	wireFloat float64
)

var (
	wireCall   = NewProc2("uiWireTest.call", func(cx *Cx, id wireID, tags wireTags) string { return "" })
	wireStream = NewStream1("uiWireTest.stream", func(cx *Cx, n float64, send func(int) error) error { return nil })
	wireShard  = NewShard2("uiWireTest.shard", func(q rx.Signal[string], n int) templ.Component { return text(q.Get()) })
	wireForm   = NewForm("uiWireTest.form", func(cx *Cx, in struct{ Name string }) error { return nil })
)

// TestConvertArgs: every acceptance and refusal of the argument rule, with
// its message.
func TestConvertArgs(t *testing.T) {
	typeOf := reflect.TypeFor[int]
	for _, c := range []struct {
		name  string
		param reflect.Type
		arg   any
		want  any    // the converted value, when accepted
		fails string // part of the message, when refused
	}{
		{"same type", typeOf(), 3, 3, ""},
		{"unnamed slice for a named one", reflect.TypeFor[wireTags](), []string{"a"}, wireTags{"a"}, ""},
		{"int for a named int", reflect.TypeFor[wireID](), 1, wireID(1), ""},
		{"int for a float64", reflect.TypeFor[float64](), 2, 2.0, ""},
		{"int for a named float64", reflect.TypeFor[wireFloat](), 2, wireFloat(2), ""},
		{"int at 2^53 for a float64", reflect.TypeFor[float64](), 1 << 53, float64(1 << 53), ""},
		{"int at -2^53 for a float64", reflect.TypeFor[float64](), -(1 << 53), -float64(1 << 53), ""},
		{"int beyond 2^53 for a float64", reflect.TypeFor[float64](), 1<<53 + 1, nil, "argument 1 is an int beyond 2^53"},
		{"whole float64 for an int", typeOf(), 2.0, 2, ""},
		{"whole float64 for a named int", reflect.TypeFor[wireID](), 7.0, wireID(7), ""},
		{"fraction for an int", reflect.TypeFor[wireID](), 1.5, nil, "argument 1 is a float64 that is not a whole number"},
		{"NaN for an int", typeOf(), math.NaN(), nil, "not a whole number"},
		{"infinity for an int", typeOf(), math.Inf(1), nil, "not a whole number"},
		{"float64 beyond int", typeOf(), 1e19, nil, "not a whole number in the range of int"},
		{"another named type", reflect.TypeFor[wireID](), wireCount(1), nil, "argument 1 is of type ui.wireCount, the parameter of type ui.wireID"},
		{"a named type for int", typeOf(), wireID(1), nil, "of type ui.wireID, the parameter of type int"},
		{"int for a string", reflect.TypeFor[string](), 65, nil, "of type int, the parameter of type string"},
		{"rune", typeOf(), 'a', nil, "of type int32, the parameter of type int"},
		{"string", reflect.TypeFor[string](), "x", "x", ""},
		{"bool", reflect.TypeFor[bool](), true, true, ""},
		{"nil", typeOf(), nil, nil, "argument 1 is nil"},
	} {
		got, err := convertArgs("procedure p", []reflect.Type{c.param}, []any{c.arg})
		switch {
		case c.fails != "" && (err == nil || !strings.Contains(err.Error(), c.fails)):
			t.Errorf("%s: error %v, want one with %q", c.name, err, c.fails)
		case c.fails == "" && err != nil:
			t.Errorf("%s: %v", c.name, err)
		case c.fails == "" && (got[0].Type() != c.param || !reflect.DeepEqual(got[0].Interface(), c.want)):
			t.Errorf("%s: %#v of %s, want %#v", c.name, got[0].Interface(), got[0].Type(), c.want)
		}
	}
	for _, c := range []struct {
		params []reflect.Type
		args   []any
		want   string
	}{
		{[]reflect.Type{typeOf()}, nil, "procedure p takes 1 argument, got 0"},
		{nil, []any{1}, "procedure p takes 0 arguments, got 1"},
		{[]reflect.Type{typeOf(), typeOf()}, []any{1}, "procedure p takes 2 arguments, got 1"},
	} {
		if _, err := convertArgs("procedure p", c.params, c.args); err == nil || err.Error() != c.want {
			t.Errorf("count: %v, want %q", err, c.want)
		}
	}
}

// TestEncodeCall: the body decodes with decodeCall to the values given;
// a value of another kind is refused.
func TestEncodeCall(t *testing.T) {
	path, body, result, err := encodeCall(wireCall, []any{4, []string{"a", "b"}}, nil, nil)
	if err != nil || path != callPath+"uiWireTest.call" || result != reflect.TypeFor[string]() {
		t.Fatalf("encodeCall: %q %v", path, err)
	}
	args, _, _, err := decodeCall(bytes.NewReader(body), lookupProc("uiWireTest.call").params, declared{})
	if err != nil || args[0].Interface() != wireID(4) || !reflect.DeepEqual(args[1].Interface(), wireTags{"a", "b"}) {
		t.Errorf("decodeCall(%s): %v %v", body, args, err)
	}
	for _, wrong := range []any{wireStream, wireShard, "x", Proc0[int]{}} {
		if _, _, _, err := encodeCall(wrong, nil, nil, nil); err == nil {
			t.Errorf("encodeCall(%T) passed", wrong)
		}
	}
}

// TestEncodeStream: the body decodes with the stream's decoder, the one of
// procedures, to the values given.
func TestEncodeStream(t *testing.T) {
	path, body, value, err := encodeStream(wireStream, []any{2})
	if err != nil || path != streamPath+"uiWireTest.stream" || value != reflect.TypeFor[int]() {
		t.Fatalf("encodeStream: %q %v", path, err)
	}
	args, _, _, err := decodeCall(bytes.NewReader(body), lookupEntry("uiWireTest.stream").params, declared{})
	if err != nil || args[0].Interface() != 2.0 {
		t.Errorf("decodeCall(%s): %v %v", body, args, err)
	}
	if _, _, _, err := encodeStream(wireCall, nil); err == nil {
		t.Error("encodeStream of a procedure passed")
	}
}

// TestEncodeShard: the body decodes with decodeRequest to the placed
// arguments, or to the values given with the placed signal's identity; the
// scoped signals are empty.
func TestEncodeShard(t *testing.T) {
	sh := lookupShard("uiWireTest.shard")
	for _, c := range []struct {
		placed string
		args   []any
		id     signalID
		query  string
		n      int
	}{
		{`[[3,"t","go"],"10"]`, nil, signalID{n: 3}, "go", 10},
		{`[["2:1","t","go",["q","search","go"]],"10"]`, nil, signalID{instance: "2", n: 1}, "go", 10},
		{`[[3,"t","go"],"10"]`, []any{"gol", 5}, signalID{n: 3}, "gol", 5},
	} {
		path, body, err := encodeShard("uiWireTest.shard", "2.1", c.placed, "", c.args)
		if err != nil || path != shardPath+"uiWireTest.shard" {
			t.Fatalf("encodeShard(%s): %q %v", c.placed, path, err)
		}
		in, err := sh.decodeRequest(bytes.NewReader(body))
		if err != nil {
			t.Fatalf("decodeRequest(%s): %v", body, err)
		}
		if in.instance != "2.1" || !in.args[0].signal || in.args[0].id != c.id || in.args[0].value.Interface() != c.query ||
			in.args[1].value.Interface() != c.n || len(in.scoped) != 0 {
			t.Errorf("%s with %v: %+v", c.placed, c.args, in)
		}
	}
	for _, c := range []struct {
		placed string
		args   []any
	}{
		{`[[3,"t","go"]]`, nil},
		{`[[3,"t","go"],"10"]`, []any{"gol"}},
		{`[[3,"t","go"],"10"]`, []any{5, 5}},
		{`["go","10"]`, nil},
	} {
		if _, _, err := encodeShard("uiWireTest.shard", "1", c.placed, "", c.args); err == nil {
			t.Errorf("encodeShard(%s, %v) passed", c.placed, c.args)
		}
	}
}

// TestFormTarget: the target is the page's own URL with _form set, and a
// submission to it passes checkForm to the form.
func TestFormTarget(t *testing.T) {
	for page, want := range map[string]string{
		"/":                   "/?_form=uiWireTest.form",
		"/a/b?x=1&_form=old":  "/a/b?x=1&_form=uiWireTest.form",
		"/_templstack/shard/": "/_templstack/shard/?_form=uiWireTest.form",
	} {
		target, name, err := formTarget(page, wireForm)
		if err != nil || target != want || name != "uiWireTest.form" {
			t.Errorf("formTarget(%q) = %q %q %v, want %q", page, target, name, err, want)
		}
	}
	// An instance (Form.At) posts with its key; a _key of the page goes.
	if target, _, err := formTarget("/a?_key=old&x=1", wireForm.At("7 8")); err != nil || target != "/a?x=1&_form=uiWireTest.form&_key=7+8" {
		t.Errorf("formTarget of an instance = %q %v", target, err)
	}
	target, _, _ := formTarget("/a", wireForm)
	r := httptest.NewRequest(http.MethodPost, "https://localhost"+target, strings.NewReader("Name=x"))
	for key, values := range requestHeaders(link.Submission, "https://localhost") {
		r.Header[key] = values
	}
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if f, ok := checkForm(httptest.NewRecorder(), r); !ok || f != lookupForm("uiWireTest.form") {
		t.Errorf("checkForm refused %s", target)
	}
	for _, c := range []struct {
		page string
		form any
	}{{"a", wireForm}, {"//x/", wireForm}, {"https://x/", wireForm}, {"/", wireCall}, {"/", Form[int]{}}} {
		if _, _, err := formTarget(c.page, c.form); err == nil {
			t.Errorf("formTarget(%q, %T) passed", c.page, c.form)
		}
	}
}

// TestRequestHeaders: each kind sends the headers of "What each request
// carries", whose names are ui's and protocol.json's.
func TestRequestHeaders(t *testing.T) {
	const origin = "https://localhost"
	post := map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": origin}
	runtime := map[string]string{"Sec-Fetch-Site": "same-origin", "Origin": origin, requestHeader: "1", "Content-Type": "application/json"}
	for kind, want := range map[link.RequestKind]map[string]string{
		link.DocumentLoad:      {"Sec-Fetch-Site": "none", "Accept": "text/html"},
		link.Navigation:        {"Sec-Fetch-Site": "same-origin", navigateHeader: "1", "Accept": "text/html"},
		link.CallRequest:       runtime,
		link.ShardRequest:      runtime,
		link.StreamRequest:     runtime,
		link.Submission:        post,
		link.SubmissionInPlace: {"Sec-Fetch-Site": "same-origin", "Origin": origin, requestHeader: "1"},
	} {
		got := requestHeaders(kind, origin)
		if len(got) != len(want) {
			t.Errorf("kind %d: %v, want %v", kind, got, want)
		}
		for key, value := range want {
			if got.Get(key) != value {
				t.Errorf("kind %d: %s is %q, want %q", kind, key, got.Get(key), value)
			}
		}
	}
	var protocol struct {
		Headers []string `json:"headers"`
	}
	readSharedLoose(t, "protocol.json", &protocol)
	for _, name := range []string{requestHeader, navigateHeader, tokenHeader, redirectHeader, refreshHeader, emitHeader, stayHeader, flashHeader} {
		if !slices.Contains(protocol.Headers, name) {
			t.Errorf("%s is not in protocol.json", name)
		}
	}
}

// TestAssetsPath: the path ui documents is the one internal/render writes
// the script and the stylesheet with and the test helpers strip.
func TestAssetsPath(t *testing.T) {
	if AssetsPath != render.AssetsPath {
		t.Errorf("ui.AssetsPath %q, render.AssetsPath %q", AssetsPath, render.AssetsPath)
	}
}
