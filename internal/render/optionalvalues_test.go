package render

import (
	"encoding/json/jsontext"
	"math"
	"reflect"
	"strings"
	"testing"
)

// optionalCases are the tables of browser/testdata/optionals.json, which
// browser/test/wire.optionals.test.mjs reads too.
type optionalCases struct {
	Descriptors []sharedCase `json:"descriptors"`
	Values      []struct {
		Type  string         `json:"type"`
		Value jsontext.Value `json:"value"`
		Valid bool           `json:"valid"`
	} `json:"values"`
}

// optionalTypes are Go types of the descriptors of optionals.json.
var optionalTypes = map[string]reflect.Type{
	"?b": reflect.TypeFor[*bool](), "?i": reflect.TypeFor[*int](), "?f": reflect.TypeFor[*float64](), "?t": reflect.TypeFor[*string](),
	"b": reflect.TypeFor[bool](), "i": reflect.TypeFor[int](), "f": reflect.TypeFor[float64](), "t": reflect.TypeFor[string](),
	"[?b]": reflect.TypeFor[[]*bool](), "[b]": reflect.TypeFor[[]bool](),
	"{A:?i}": reflect.TypeFor[struct{ A *int }](), "{A:i}": reflect.TypeFor[struct{ A int }](),
	"{A:?b,B:[?t]}": reflect.TypeFor[struct {
		A *bool
		B []*string
	}](),
}

// An optional value travels as null or its scalar, at any depth: the
// descriptors and values of the shared table are valid exactly as the
// browser reads them, DecodeValue agrees with ValidValue, and a valid value
// encodes back to the same text.
func TestOptionalValuesShared(t *testing.T) {
	var cases optionalCases
	readShared(t, "optionals.json", &cases)
	for _, c := range cases.Descriptors {
		if err := checkDescriptor(c.Value); (err == nil) != c.Valid {
			t.Errorf("descriptor %q: %v, want valid %v", c.Value, err, c.Valid)
		}
	}
	for _, c := range cases.Values {
		raw := jsontext.Value(strings.Clone(string(c.Value)))
		if err := raw.Compact(); err != nil {
			t.Fatal(err)
		}
		if err := ValidValue(c.Type, raw); (err == nil) != c.Valid {
			t.Errorf("%s as %s: ValidValue %v, want valid %v", raw, c.Type, err, c.Valid)
		}
		typ := optionalTypes[c.Type]
		if d, err := Descriptor(typ); err != nil || d != c.Type {
			t.Fatalf("%s: descriptor %q, %v; want %q", typ, d, err, c.Type)
		}
		v, err := DecodeValue(raw, typ)
		if (err == nil) != c.Valid {
			t.Errorf("%s as %s: DecodeValue %v, want valid %v", raw, typ, err, c.Valid)
			continue
		}
		if err != nil {
			continue
		}
		if back, err := EncodeValue(v); err != nil || string(back) != string(raw) {
			t.Errorf("%s as %s encodes back to %s, %v", raw, typ, back, err)
		}
	}
}

// optChoice is a struct of optional values of every scalar.
type optChoice struct {
	News  *bool
	Count *int
	Rate  *float64
	Note  *string
	Picks []*int
}

// An optional value encodes as null for nil and as its scalar otherwise,
// in a struct, a slice and alone; TypedValue writes its descriptor.
func TestOptionalValuesEncode(t *testing.T) {
	for _, tc := range []struct {
		v    any
		want string
	}{
		{optChoice{}, `{"News":null,"Count":null,"Rate":null,"Note":null,"Picks":[]}`},
		{optChoice{News: new(false), Count: new(0), Rate: new(0.0), Note: new(""), Picks: []*int{nil, new(-1)}},
			`{"News":false,"Count":"0","Rate":"0","Note":"","Picks":[null,"-1"]}`},
		{optChoice{News: new(true), Count: new(math.MaxInt), Rate: new(1.5), Note: new("x")},
			`{"News":true,"Count":"9223372036854775807","Rate":"1.5","Note":"x","Picks":[]}`},
		{(*bool)(nil), `null`},
		{new(true), `true`},
		{new(math.Copysign(0, -1)), `"-0"`},
		{new("é"), `"é"`},
	} {
		if got := marshal(t, tc.v); got != tc.want {
			t.Errorf("%T: got %s, want %s", tc.v, got, tc.want)
		}
	}
	pair, err := TypedValue(reflect.ValueOf(optChoice{}))
	if err != nil || pair[0] != "{News:?b,Count:?i,Rate:?f,Note:?t,Picks:[?i]}" {
		t.Errorf("TypedValue: %v, %v", pair, err)
	}
}

// Every decoded optional value is a pointer of its own: two equal elements,
// or fields, never share one, and none points into another value.
func TestOptionalValuesDecodeFresh(t *testing.T) {
	v, err := DecodeValue(jsontext.Value(`["1","1",null,"1"]`), reflect.TypeFor[[]*int]())
	if err != nil {
		t.Fatal(err)
	}
	ps := v.Interface().([]*int)
	if ps[0] == ps[1] || ps[1] == ps[3] || ps[0] == ps[3] || ps[2] != nil || *ps[0] != 1 {
		t.Errorf("decoded %v", ps)
	}
	*ps[0] = 7
	if *ps[1] != 1 || *ps[3] != 1 {
		t.Error("a write through one pointer changed another")
	}
	w, err := DecodeValue(jsontext.Value(`{"News":true,"Count":"1","Rate":"1","Note":"1","Picks":["1"]}`), reflect.TypeFor[optChoice]())
	if err != nil {
		t.Fatal(err)
	}
	c := w.Interface().(optChoice)
	if c.Count == c.Picks[0] || *c.Count != 1 || *c.Picks[0] != 1 || !*c.News {
		t.Errorf("decoded %+v", c)
	}
	again, _ := DecodeValue(jsontext.Value(`{"News":true,"Count":"1","Rate":"1","Note":"1","Picks":["1"]}`), reflect.TypeFor[optChoice]())
	if d := again.Interface().(optChoice); d.News == c.News || d.Count == c.Count {
		t.Error("two decodes share a pointer")
	}
}

// A pointer to anything but a bool, an int, a float64 or a string, and a
// pointer to a pointer, has no descriptor; a sized integer's names the
// conversion.
func TestOptionalValuesRefusedTypes(t *testing.T) {
	for _, typ := range []reflect.Type{
		reflect.TypeFor[**bool](), reflect.TypeFor[*person](), reflect.TypeFor[*[]int](), reflect.TypeFor[*any](),
		reflect.TypeFor[*int64](), reflect.TypeFor[*float32](), reflect.TypeFor[struct{ A *uint8 }](), reflect.TypeFor[[]**int](),
	} {
		if d, err := Descriptor(typ); err == nil {
			t.Errorf("%s: %q, want an error", typ, d)
		}
	}
	if _, err := Descriptor(reflect.TypeFor[*int32]()); err == nil || !strings.Contains(err.Error(), "use int and convert") {
		t.Errorf("*int32: %v", err)
	}
}

// optInt is a named pointer type: no value, as the translator says.
type optInt *int

// A named pointer type does not travel: Descriptor, EncodeValue and
// DecodeValue refuse it, naming what to write, as the translator does.
func TestOptionalValuesNamedPointer(t *testing.T) {
	_, err := Descriptor(reflect.TypeFor[optInt]())
	if err == nil || !strings.Contains(err.Error(), "a named pointer type does not travel; use *int") {
		t.Errorf("Descriptor: %v", err)
	}
	if _, err := DecodeValue(jsontext.Value(`"1"`), reflect.TypeFor[optInt]()); err == nil {
		t.Error("DecodeValue accepted a named pointer type")
	}
	if _, err := DecodeValue(jsontext.Value(`{"P":null}`), reflect.TypeFor[struct{ P optInt }]()); err == nil {
		t.Error("DecodeValue accepted a field of a named pointer type")
	}
	if _, err := EncodeValue(reflect.ValueOf(optInt(nil))); err == nil {
		t.Error("EncodeValue accepted a named pointer type")
	}
}

// A shard signal of an optional int restores from null and from a value,
// each a pointer of its own; a forged value, a float or null where the
// type is int, is recorded and leaves the signal at its initial value.
func TestRestoredOptional(t *testing.T) {
	rc := &Context{}
	rc.Restore(map[string]Sent{
		"1:0": {Type: "?i", Value: jsontext.Value(`null`)},
		"1:1": {Type: "?i", Value: jsontext.Value(`"-3"`)},
		"1:2": {Type: "?i", Value: jsontext.Value(`"1.5"`)},
		"1:3": {Type: "i", Value: jsontext.Value(`null`)},
	})
	if v, ok := rc.Restored(ID{Instance: "1", N: 0}, reflect.TypeFor[*int]()); !ok || !v.IsNil() {
		t.Errorf("null: %v, %v", v, ok)
	}
	v, ok := rc.Restored(ID{Instance: "1", N: 1}, reflect.TypeFor[*int]())
	if !ok || *v.Interface().(*int) != -3 {
		t.Errorf("-3: %v, %v", v, ok)
	}
	if again, _ := rc.Restored(ID{Instance: "1", N: 1}, reflect.TypeFor[*int]()); again.Interface().(*int) == v.Interface().(*int) {
		t.Error("two restores share a pointer")
	}
	if _, ok := rc.Restored(ID{Instance: "1", N: 2}, reflect.TypeFor[*int]()); ok {
		t.Error("a float restored as an optional int")
	}
	if _, ok := rc.Restored(ID{Instance: "1", N: 3}, reflect.TypeFor[int]()); ok {
		t.Error("null restored as an int")
	}
	if err := rc.RestoreError(); err == nil || !strings.Contains(err.Error(), "signal 1:2") {
		t.Errorf("RestoreError: %v", err)
	}
}
