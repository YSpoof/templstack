package transpile_test

import (
	"go/token"
	"go/types"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/transpile"
)

// The descriptor of an optional value is ? and its scalar's letter, at
// any depth; a pointer to anything else, a pointer to a pointer, a named
// pointer type and an optional sized integer have none.
func TestOptionalDescriptors(t *testing.T) {
	ptr := types.NewPointer
	basic := func(k types.BasicKind) types.Type { return types.Typ[k] }
	field := func(name string, typ types.Type) *types.Var {
		return types.NewField(token.NoPos, nil, name, typ, false)
	}
	named := types.NewNamed(types.NewTypeName(token.NoPos, nil, "OptBool", nil), ptr(basic(types.Bool)), nil)
	spot := types.NewStruct([]*types.Var{field("X", basic(types.Int))}, nil)
	choice := types.NewStruct([]*types.Var{
		field("News", ptr(basic(types.Bool))), field("Count", ptr(basic(types.Int))),
		field("Rate", ptr(basic(types.Float64))), field("Note", ptr(basic(types.String))),
	}, nil)
	for _, c := range []struct {
		typ  types.Type
		want string
	}{
		{ptr(basic(types.Bool)), "?b"},
		{ptr(basic(types.Int)), "?i"},
		{ptr(basic(types.Float64)), "?f"},
		{ptr(basic(types.String)), "?t"},
		{choice, "{News:?b,Count:?i,Rate:?f,Note:?t}"},
		{types.NewSlice(ptr(basic(types.Int))), "[?i]"},
		{types.NewSlice(choice), "[{News:?b,Count:?i,Rate:?f,Note:?t}]"},
		{ptr(basic(types.Int64)), "\x00"},
		{ptr(basic(types.Float32)), "\x00"},
		{ptr(ptr(basic(types.Bool))), "\x00"},
		{ptr(spot), "\x00"},
		{ptr(types.NewSlice(basic(types.Int))), "\x00"},
		{named, "\x00"},
		{types.NewStruct([]*types.Var{field("P", named)}, nil), "\x00"},
	} {
		if got := transpile.Descriptor(c.typ); got != c.want {
			t.Errorf("%s: %q, want %q", c.typ, got, c.want)
		}
	}
}

// Optional values of every scalar, in a struct, a slice and a signal, are
// captures that travel: code o for an optional, c for a composite, s for a
// signal, each with its descriptor.
func TestOptionalValuesCaptured(t *testing.T) {
	js, err := caseIn(t, optionalCapturePackage, "values")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"?b", "?i", "?f", "?b", "[?i]", "s?b", "s[{News:?b,Count:?i,Rate:?f,Note:?t}]"}
	if !slices.Equal(js.Types, want) || js.Codes != "oooocss" {
		t.Errorf("types %q codes %q, want %q oooocss\n%s", js.Types, js.Codes, want, js.Source)
	}
	set, err := caseIn(t, optionalCapturePackage, "setOptional")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(set.Source, ".set(null)") || !slices.Equal(set.Types, []string{"s?b", "?b"}) {
		t.Errorf("setOptional: %+v", set)
	}
	// An optional int64 is no value that travels: refused as a capture,
	// and under BrowserLocals one of code n.
	if _, err := caseIn(t, optionalCapturePackage, "wide"); err == nil || !strings.Contains(err.Error(), "capturing wide of type *int64") {
		t.Errorf("wide: %v", err)
	}
	local, err := caseIn(t, optionalCapturePackage, "wide", transpile.BrowserLocals)
	if err != nil || local.Codes != "n" {
		t.Errorf("wide under BrowserLocals: %+v, %v", local, err)
	}
}
