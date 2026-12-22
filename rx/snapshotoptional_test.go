package rx_test

import (
	"encoding/json/jsontext"
	"reflect"
	"testing"

	irender "github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
)

// snapshotCase is a snapshot of an optional value: what its entries write
// (descriptor and value, with the binding ["s", key]), and the type a record
// of the browser's storage is read back as.
type snapshotCase[T any] struct {
	name, descriptor, value string
	initial                 T
}

// check declares the snapshot "n" with c.initial and requires its entries
// to write c.descriptor and c.value with the binding, and the value the
// entry holds to decode, as the browser's record does (browser/snapshot.js
// applyRecord: the declared descriptor equal to the stored one, then the
// value decoded as that type), to a value equal to c.initial: nil stays nil,
// a set value stays set and equal.
func (c snapshotCase[T]) check(t *testing.T) {
	t.Helper()
	typ := reflect.TypeFor[T]()
	ctx := pageAt("/edit")
	s := rx.Snapshot(ctx, "n", c.initial)
	if !reflect.DeepEqual(s.Get(), c.initial) {
		t.Errorf("%s: initial %v, want %v", c.name, s.Get(), c.initial)
	}
	items := ref.AttrRef(ctx, "title", "00000a5f.0", "x", s).Items()
	entry := `[0,"` + c.descriptor + `",` + c.value + `,["s","n"]]`
	if want := irender.Marker(ctx, `b title [`+entry+`]`); len(items) != 2 || items[1].Value != want {
		t.Errorf("%s: got %v, want %q", c.name, items, want)
	}
	if d, err := irender.Descriptor(typ); err != nil || d != c.descriptor {
		t.Errorf("%s: descriptor %q, %v, want %q", c.name, d, err, c.descriptor)
	}
	got, err := irender.DecodeValue(jsontext.Value(c.value), typ)
	if err != nil || !reflect.DeepEqual(got.Interface(), c.initial) {
		t.Errorf("%s: stored value %s decodes to %v, %v, want %v", c.name, c.value, got, err, c.initial)
	}
}

// A snapshot of an optional value (*string, *bool, *int, *float64), nil and
// set, writes the optional kind's descriptor with null or the scalar, under
// the binding ["s", key], and the value stored for the entry decodes back to
// the same value; the descriptors of the four kinds and of the plain ones
// differ, so a record of another type is left out by the browser.
func TestSnapshotOptionalValues(t *testing.T) {
	str, yes, n, f := "a b", true, -3, 1.5
	others := map[string]string{}
	for name, typ := range map[string]reflect.Type{
		"*string": reflect.TypeFor[*string](), "*bool": reflect.TypeFor[*bool](), "*int": reflect.TypeFor[*int](), "*float64": reflect.TypeFor[*float64](),
		"string": reflect.TypeFor[string](), "bool": reflect.TypeFor[bool](), "int": reflect.TypeFor[int](), "float64": reflect.TypeFor[float64](),
	} {
		d, err := irender.Descriptor(typ)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if prior, ok := others[d]; ok {
			t.Errorf("%s and %s share the descriptor %q", name, prior, d)
		}
		others[d] = name
	}
	snapshotCase[*string]{"nil *string", "?t", `null`, nil}.check(t)
	snapshotCase[*string]{"set *string", "?t", `"a b"`, &str}.check(t)
	snapshotCase[*bool]{"nil *bool", "?b", `null`, nil}.check(t)
	snapshotCase[*bool]{"set *bool", "?b", `true`, &yes}.check(t)
	snapshotCase[*int]{"nil *int", "?i", `null`, nil}.check(t)
	snapshotCase[*int]{"set *int", "?i", `"-3"`, &n}.check(t)
	snapshotCase[*float64]{"nil *float64", "?f", `null`, nil}.check(t)
	snapshotCase[*float64]{"set *float64", "?f", `"1.5"`, &f}.check(t)

	// A value of another kind is not read back as an optional one.
	for _, c := range []struct {
		value string
		typ   reflect.Type
	}{
		{`"1.5"`, reflect.TypeFor[*int]()},
		{`null`, reflect.TypeFor[int]()},
		{`"x"`, reflect.TypeFor[*bool]()},
		{`true`, reflect.TypeFor[*string]()},
	} {
		if v, err := irender.DecodeValue(jsontext.Value(c.value), c.typ); err == nil {
			t.Errorf("%s decoded as %s: %v", c.value, c.typ, v)
		}
	}
}
