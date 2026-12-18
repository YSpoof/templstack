package transpile_test

import (
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/gosrc"
	"github.com/yspoof/templstack/internal/transpile"
)

var optionalCapturePackage = sync.OnceValues(func() (*gosrc.Package, error) { return gosrc.Load("testdata/optionalcapture") })

// TestOptionalStringCaptured: a handler that captures an optional string is
// a capture of code o and type ?t, next to a signal's; nil dereferenced is
// the helper that panics.
func TestOptionalStringCaptured(t *testing.T) {
	js, err := caseIn(t, optionalCapturePackage, "handler", transpile.BrowserLocals)
	if err != nil {
		t.Fatal(err)
	}
	if js.Source != "(shown, lang) => () => { shown.set($.deref(lang)); }" || js.Codes != "so" || !slices.Equal(js.Types, []string{"st", "?t"}) || !slices.Equal(js.CaptureExprs, []string{"shown", "lang"}) {
		t.Errorf("got %+v", js)
	}
	// Without BrowserLocals the same.
	plain, err := caseIn(t, optionalCapturePackage, "handler")
	if err != nil || plain.Source != js.Source || plain.Codes != "so" {
		t.Errorf("without BrowserLocals: %+v, %v", plain, err)
	}
}

// TestOptionalStringInFuncValue: a function value may capture an optional
// string (it is a value, not state): code o, type ?t, as a literal of
// funcargs.go passes it; run in Node, nil takes the first branch and a
// string the second.
func TestOptionalStringInFuncValue(t *testing.T) {
	pkg := load(t, optionalCapturePackage)
	js, err := transpile.FuncValue(pkg.Fset, pkg.Info, pkg.Files, findCase(t, pkg, "funcValue"), transpile.BrowserLocals)
	if err != nil {
		t.Fatal(err)
	}
	if js.Codes != "o" || !slices.Equal(js.Types, []string{"?t"}) || !slices.Equal(js.CaptureExprs, []string{"lang"}) {
		t.Fatalf("got %+v", js)
	}
	call := func(lang, n string) string { return "() => enc((" + js.Source + ")(" + lang + ")(" + n + "))" }
	got := runJS(t, []jsCase{
		{Key: "nil", Source: call("null", "2n"), Args: "[]"},
		{Key: "some", Source: call(`"en"`, "2n"), Args: "[]"},
		{Key: "empty", Source: call(`""`, "2n"), Args: "[]"},
	})
	for key, want := range map[string]string{"nil": "/2", "some": "/en/2", "empty": "//2"} {
		if got[key] != encodeGo(reflect.ValueOf(want)) {
			t.Errorf("%s: Node %s, want %q", key, got[key], want)
		}
	}
}
