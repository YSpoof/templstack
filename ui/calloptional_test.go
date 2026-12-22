package ui

import (
	"net/http"
	"reflect"
	"sync/atomic"
	"testing"
)

// optionalRuns counts the runs of the procedures below.
var optionalRuns atomic.Int64

// optionalPick is a struct of optional values of every scalar.
type optionalPick struct {
	Title string
	News  *bool
	Count *int
	Rate  *float64
	Note  *string
}

var (
	// optionalEcho gives back the struct it takes, its count raised.
	optionalEcho = NewProc1("uiCallOptional.echo", func(cx *Cx, p optionalPick) optionalPick {
		optionalRuns.Add(1)
		if p.Count != nil {
			p.Count = new(*p.Count + 1)
		}
		return p
	})
	// optionalFlip takes and gives an optional bool alone.
	optionalFlip = NewProc1("uiCallOptional.flip", func(cx *Cx, b *bool) *bool {
		optionalRuns.Add(1)
		if b == nil {
			return nil
		}
		return new(!*b)
	})
	// optionalRead is a resource whose result holds optional values.
	optionalRead = NewResource1("uiCallOptional.read", func(cx *Cx, n int) (optionalPick, error) {
		if n == 0 {
			return optionalPick{Title: "none"}, nil
		}
		return optionalPick{Title: "some", News: new(n > 1), Count: new(n), Rate: new(1.5), Note: new("")}, nil
	})
)

// Rule "An optional value travels": a procedure takes and gives optional
// values, null for nil, as a resource gives them.
func TestCallOptionalValues(t *testing.T) {
	for _, c := range []struct{ proc, body, want string }{
		{"uiCallOptional.echo", `[{"Title":"a","News":null,"Count":null,"Rate":null,"Note":null}]`,
			`["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"a","News":null,"Count":null,"Rate":null,"Note":null}]`},
		{"uiCallOptional.echo", `[{"Note":"","Rate":"-0","Count":"-1","News":false,"Title":""}]`,
			`["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"","News":false,"Count":"0","Rate":"-0","Note":""}]`},
		{"uiCallOptional.flip", `[null]`, `["?b",null]`},
		{"uiCallOptional.flip", `[true]`, `["?b",false]`},
	} {
		if rw := postCall(c.proc, c.body, nil); rw.Code != http.StatusOK || rw.Body.String() != c.want {
			t.Errorf("%s %s: %d %s\nwant %s", c.proc, c.body, rw.Code, rw.Body, c.want)
		}
	}
	rw := postResource("uiCallOptional.read", `[["0"],["2"]]`, nil)
	want := `[["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"none","News":null,"Count":null,"Rate":null,"Note":null}],` +
		`["{Title:t,News:?b,Count:?i,Rate:?f,Note:?t}",{"Title":"some","News":true,"Count":"2","Rate":"1.5","Note":""}]]`
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("resource: %d %s\nwant %s", rw.Code, rw.Body, want)
	}
}

// A forged optional value is a 400 and the function does not run: null
// where the descriptor holds no optional value, and a value of another
// type or out of range where it does.
func TestCallOptionalForged(t *testing.T) {
	for _, c := range []struct{ name, proc, body string }{
		{"null for a string field", "uiCallOptional.echo", `[{"Title":null,"News":null,"Count":null,"Rate":null,"Note":null}]`},
		{"text for an optional bool", "uiCallOptional.echo", `[{"Title":"","News":"true","Count":null,"Rate":null,"Note":null}]`},
		{"float for an optional int", "uiCallOptional.echo", `[{"Title":"","News":null,"Count":"1.5","Rate":null,"Note":null}]`},
		{"int out of range", "uiCallOptional.echo", `[{"Title":"","News":null,"Count":"9223372036854775808","Rate":null,"Note":null}]`},
		{"bool for an optional string", "uiCallOptional.echo", `[{"Title":"","News":null,"Count":null,"Rate":null,"Note":true}]`},
		{"number for an optional float", "uiCallOptional.echo", `[{"Title":"","News":null,"Count":null,"Rate":1.5,"Note":null}]`},
		{"optional field missing", "uiCallOptional.echo", `[{"Title":"","News":null,"Count":null,"Rate":null}]`},
		{"array for an optional bool", "uiCallOptional.flip", `[[true]]`},
		{"string for an optional bool", "uiCallOptional.flip", `["false"]`},
	} {
		before := optionalRuns.Load()
		if rw := postCall(c.proc, c.body, nil); rw.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d, want 400 (%s)", c.name, rw.Code, rw.Body)
		}
		if optionalRuns.Load() != before {
			t.Errorf("%s: the function ran", c.name)
		}
	}
}

// A test's call gives nil for an optional parameter: its nil, never an
// error; nil stays refused for any other parameter.
func TestConvertArgOptionalNil(t *testing.T) {
	v, err := convertArg(nil, reflect.TypeFor[*bool]())
	if err != nil || !v.IsValid() || !v.IsNil() || v.Type() != reflect.TypeFor[*bool]() {
		t.Errorf("nil for *bool: %v, %v", v, err)
	}
	if _, err := convertArg(nil, reflect.TypeFor[bool]()); err == nil {
		t.Error("nil for bool accepted")
	}
	if v, err := convertArg(new(3), reflect.TypeFor[*int]()); err != nil || *v.Interface().(*int) != 3 {
		t.Errorf("a *int: %v, %v", v, err)
	}
}
