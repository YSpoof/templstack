package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

type (
	celsius float64
	words   []string
	empty   struct{}
	item    struct {
		Name  string
		Count int
		Score float64
		Tags  []string
		Empty struct{}
	}
	person struct {
		Name string
		Age  int
	}
	holder struct{ A []int }
	pair   struct {
		A int
		B []bool
	}
	maß struct {
		Größe   int
		Ölstand celsius
	}
)

func TestDescriptor(t *testing.T) {
	for _, tc := range []struct {
		v    any
		want string
	}{
		{0, "i"}, {1.5, "f"}, {"", "t"}, {true, "b"}, {celsius(0), "f"},
		{words{}, "[t]"}, {empty{}, "{}"}, {[][]int{}, "[[i]]"},
		{[]item{}, "[{Name:t,Count:i,Score:f,Tags:[t],Empty:{}}]"},
		{maß{}, "{Größe:i,Ölstand:f}"},
	} {
		got, err := Descriptor(reflect.TypeOf(tc.v))
		if err != nil || got != tc.want {
			t.Errorf("%T: %q, %v; want %q", tc.v, got, err, tc.want)
		}
	}
	type tagged struct {
		A int `json:"a"`
	}
	type hidden struct{ a int }
	type embeds struct{ person }
	for _, v := range []any{int32(0), float32(0), uint(0), []any{}, map[string]int{}, [2]int{}, &person{},
		tagged{}, hidden{}, embeds{}, struct{ F func() }{}, nested(maxValueDepth + 1)} {
		if d, err := Descriptor(reflect.TypeOf(v)); err == nil {
			t.Errorf("%T: %q, want an error", v, d)
		}
	}
	if _, err := Descriptor(reflect.TypeOf(nested(maxValueDepth))); err != nil {
		t.Errorf("depth %d: %v", maxValueDepth, err)
	}
}

// A sized or unsigned integer type, or float32, is refused with what to
// write instead; any other refused type is refused as before. A type inside
// a slice or a struct gets the clause too.
func TestDescriptorNamesConversion(t *testing.T) {
	const ints = "use int and convert at the boundary, as int(id)"
	for _, test := range []struct {
		typ  reflect.Type
		want string
	}{
		{reflect.TypeFor[int64](), "type int64 is not a value of the reactive vocabulary; " + ints},
		{reflect.TypeFor[uint64](), "type uint64 is not a value of the reactive vocabulary; " + ints},
		{reflect.TypeFor[uint8](), "type uint8 is not a value of the reactive vocabulary; " + ints},
		{reflect.TypeFor[uintptr](), "type uintptr is not a value of the reactive vocabulary; " + ints},
		{reflect.TypeFor[float32](), "type float32 is not a value of the reactive vocabulary; use float64"},
		{reflect.TypeFor[[]uint64](), "type uint64 is not a value of the reactive vocabulary; " + ints},
		{reflect.TypeFor[struct{ ID int64 }](), "type int64 is not a value of the reactive vocabulary; " + ints},
		{reflect.TypeFor[map[string]int](), "type map[string]int is not a value of the reactive vocabulary"},
	} {
		_, err := Descriptor(test.typ)
		if err == nil || err.Error() != test.want {
			t.Errorf("%s: %v, want %q", test.typ, err, test.want)
		}
	}
	for _, v := range []any{int64(1), uint64(1)} {
		if _, err := EncodeValue(reflect.ValueOf(v)); err == nil || !strings.Contains(err.Error(), ints) {
			t.Errorf("EncodeValue %T: %v", v, err)
		}
	}
}

// Descriptor and the parser of descriptors from the browser apply one depth
// rule: at most maxValueDepth slices and structs nest, an empty struct
// counting as one.
func TestDescriptorDepthAgreesWithParse(t *testing.T) {
	wrap := func(elem reflect.Type, n int) reflect.Type {
		for range n {
			elem = reflect.SliceOf(elem)
		}
		return elem
	}
	for _, tc := range []struct {
		typ reflect.Type
		ok  bool
	}{
		{wrap(reflect.TypeFor[int](), maxValueDepth), true},
		{wrap(reflect.TypeFor[empty](), maxValueDepth-1), true},
		{wrap(reflect.TypeFor[empty](), maxValueDepth), false},
		{wrap(reflect.TypeFor[holder](), maxValueDepth-1), false},
	} {
		d, err := Descriptor(tc.typ)
		if (err == nil) != tc.ok {
			t.Errorf("%s: %q, %v; want accepted %v", tc.typ, d, err, tc.ok)
		}
		if err == nil {
			if err := checkDescriptor(d); err != nil {
				t.Errorf("%s: Descriptor gives %q, which the parser refuses: %v", tc.typ, d, err)
			}
		}
	}
}

// nested returns a value of type [[...[int]...]] with depth slices.
func nested(depth int) any {
	t := reflect.TypeFor[int]()
	for range depth {
		t = reflect.SliceOf(t)
	}
	return reflect.New(t).Elem().Interface()
}

func marshal(t *testing.T, v any) string {
	t.Helper()
	enc, err := EncodeValue(reflect.ValueOf(v))
	if err != nil {
		t.Fatalf("EncodeValue(%#v): %v", v, err)
	}
	data, err := json.Marshal(enc)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	return string(data)
}

// TestBrowserExamples pins the encoder to the JSON text of the examples in
// browser/test/runtime.types.test.mjs, runtime.shard.test.mjs and
// runtime.procedure.test.mjs.
func TestBrowserExamples(t *testing.T) {
	for _, tc := range []struct {
		v    any
		want string
	}{
		{[]item{
			{Name: "a", Count: 1152921504606846977, Score: math.NaN(), Tags: []string{"x", "y"}},
			{Count: math.MinInt64, Score: math.Copysign(0, -1), Tags: []string{}},
		}, `[{"Name":"a","Count":"1152921504606846977","Score":"NaN","Tags":["x","y"],"Empty":{}},` +
			`{"Name":"","Count":"-9223372036854775808","Score":"-0","Tags":[],"Empty":{}}]`},
		{[]int{}, `[]`},
		{empty{}, `{}`},
		{holder{A: []int{1, 2}}, `{"A":["1","2"]}`},
		{person{Name: "Ann", Age: 30}, `{"Name":"Ann","Age":"30"}`},
		{"go", `"go"`},
		{false, `false`},
		{21, `"21"`},
	} {
		if got := marshal(t, tc.v); got != tc.want {
			t.Errorf("got  %s\nwant %s", got, tc.want)
		}
	}
	pairData, err := TypedValue(reflect.ValueOf(0))
	if data, _ := json.Marshal(pairData); err != nil || string(data) != `["i","0"]` {
		t.Errorf("TypedValue: %s, %v", data, err)
	}
	pairData, err = TypedValue(reflect.ValueOf(person{Name: "Ann", Age: 30}))
	if data, _ := json.Marshal(pairData); err != nil || string(data) != `["{Name:t,Age:i}",{"Name":"Ann","Age":"30"}]` {
		t.Errorf("TypedValue: %s, %v", data, err)
	}
}

func TestEncodeDetails(t *testing.T) {
	if got := marshal(t, holder{}); got != `{"A":[]}` {
		t.Errorf("nil slice: %s", got)
	}
	if got := marshal(t, "a\xffb"); got != `"a`+"�"+`b"` {
		t.Errorf("invalid UTF-8: %s", got)
	}
	if got := marshal(t, maß{Größe: 1, Ölstand: 2.5}); got != `{"Größe":"1","Ölstand":"2.5"}` {
		t.Errorf("non-ASCII names: %s", got)
	}
	if _, err := EncodeValue(reflect.ValueOf(int8(1))); err == nil {
		t.Error("EncodeValue accepted an int8")
	}
}

func roundTrip[T any](t *testing.T, v T) {
	t.Helper()
	text := marshal(t, v)
	got, err := DecodeValue(jsontext.Value(text), reflect.TypeFor[T]())
	if err != nil {
		t.Fatalf("DecodeValue(%s): %v", text, err)
	}
	if again := marshal(t, got.Interface()); again != text {
		t.Errorf("round trip of %s gave %s", text, again)
	}
}

func TestRoundTrips(t *testing.T) {
	roundTrip(t, 1<<53+1)
	roundTrip(t, math.MaxInt64)
	roundTrip(t, math.Inf(-1))
	roundTrip(t, math.SmallestNonzeroFloat64)
	roundTrip(t, celsius(-1.5))
	roundTrip(t, "héllo😀")
	roundTrip(t, true)
	roundTrip(t, empty{})
	roundTrip(t, words{"a", "b"})
	roundTrip(t, [][]int{{}, {1}})
	roundTrip(t, maß{Größe: -3, Ölstand: 1e21})
	roundTrip(t, []item{{Name: "a", Count: 1<<62 + 1, Score: math.NaN(), Tags: []string{"x"}}, {Score: math.Copysign(0, -1)}})

	// NaN and negative zero survive, which the text comparison cannot tell
	// from other values on its own.
	v, err := DecodeValue(jsontext.Value(`{"Name":"","Count":"0","Score":"-0","Tags":[],"Empty":{}}`), reflect.TypeFor[item]())
	if err != nil || !math.Signbit(v.Interface().(item).Score) {
		t.Errorf("negative zero: %v, %v", v, err)
	}
	// An empty array is an empty slice, not nil; fields may come in any
	// order.
	v, err = DecodeValue(jsontext.Value(`{"B":[],"A":"7"}`), reflect.TypeFor[pair]())
	if p := v.Interface().(pair); err != nil || p.A != 7 || p.B == nil || len(p.B) != 0 {
		t.Errorf("got %#v, %v", v, err)
	}
}

func TestDecodeIsStrict(t *testing.T) {
	typ := reflect.TypeFor[pair]()
	for _, bad := range []string{
		`{"A":"1"}`,                          // missing field
		`{"A":"1","B":[],"C":"x"}`,           // extra field
		`{"A":"1","B":[],"A":"2"}`,           // repeated field
		`{"a":"1","B":[]}`,                   // names match exactly
		`{"A":1,"B":[]}`,                     // a JSON number for an int
		`{"A":"1","B":["true"]}`,             // a string for a bool
		`{"A":"1","B":{}}`,                   // an object for a slice
		`[["A","1"]]`,                        // an array for a struct
		`{"A":"9223372036854775808","B":[]}`, // outside 64 bits
		`{"A":"+1","B":[]}`, `{"A":"1.0","B":[]}`, `{"A":" 1","B":[]}`,
		`{"A":null,"B":[]}`, `{"A":"1","B":null}`, `{"A":"1","B":[null]}`, `null`,
	} {
		if v, err := DecodeValue(jsontext.Value(bad), typ); err == nil {
			t.Errorf("%s decoded to %#v", bad, v)
		}
	}
	for _, bad := range []string{`"1E5"`, `".5"`, `"inf"`, `"+1"`, `"0x10"`, `"nan"`, `1.5`, `""`} {
		if v, err := DecodeValue(jsontext.Value(bad), reflect.TypeFor[float64]()); err == nil {
			t.Errorf("float %s decoded to %v", bad, v)
		}
	}
}

// TestCanonicalNumbers accepts the number forms both sides write and
// nothing else: the browser writes a float64 with String(n), and -0.
func TestCanonicalNumbers(t *testing.T) {
	for _, bad := range []string{`"01.5"`, `"00"`, `"1.50"`, `"1."`, `"1e5"`, `"1e+05"`, `"10e+21"`, `"0e+1"`,
		`"1e400"`, `"-1e400"`, `"1e-400"`, `"0.10000000000000001"`, `"1e+20"`, `"Inf"`} {
		if v, err := DecodeValue(jsontext.Value(bad), reflect.TypeFor[float64]()); err == nil {
			t.Errorf("float %s decoded to %v", bad, v)
		}
	}
	for _, bad := range []string{`"007"`, `"-0"`, `"00"`, `"-01"`} {
		if v, err := DecodeValue(jsontext.Value(bad), reflect.TypeFor[int]()); err == nil {
			t.Errorf("int %s decoded to %v", bad, v)
		}
	}
	for text, want := range map[string]float64{
		`"0"`: 0, `"-0"`: math.Copysign(0, -1), `"1.5"`: 1.5, `"-0.000001"`: -0.000001, `"1e+21"`: 1e21,
		`"1.5e-7"`: 1.5e-7, `"5e-324"`: 5e-324, `"1.7976931348623157e+308"`: math.MaxFloat64,
		`"123456789012345680000"`: 123456789012345680000, `"Infinity"`: math.Inf(1), `"-Infinity"`: math.Inf(-1),
	} {
		v, err := DecodeValue(jsontext.Value(text), reflect.TypeFor[float64]())
		if err != nil || v.Float() != want || math.Signbit(v.Float()) != math.Signbit(want) {
			t.Errorf("float %s: %v, %v; want %v", text, v, err, want)
		}
	}
	if v, err := DecodeValue(jsontext.Value(`"NaN"`), reflect.TypeFor[float64]()); err != nil || !math.IsNaN(v.Float()) {
		t.Errorf("NaN: %v, %v", v, err)
	}
	if v, err := DecodeValue(jsontext.Value(`"-9223372036854775808"`), reflect.TypeFor[int]()); err != nil || v.Int() != math.MinInt64 {
		t.Errorf("MinInt64: %v, %v", v, err)
	}
}

// TestIntWidth checks the rule for a 32-bit int, which this machine cannot
// run: a value that does not fit is refused, not cut.
func TestIntWidth(t *testing.T) {
	if n, err := parseInt("4294967297", 32); err == nil {
		t.Errorf("4294967297 in 32 bits: %d", n)
	}
	if n, err := parseInt("-2147483648", 32); err != nil || n != math.MinInt32 {
		t.Errorf("MinInt32: %d, %v", n, err)
	}
	if n, err := parseInt("4294967297", 64); err != nil || n != 4294967297 {
		t.Errorf("64 bits: %d, %v", n, err)
	}
}

// TestDecodeAllocations decodes 50000 empty arrays into a [][]int. One pass
// over one decoder allocates for the growth of the outer slice only, not
// once or more per element.
func TestDecodeAllocations(t *testing.T) {
	const n = 50_000
	body := jsontext.Value("[" + strings.Repeat("[],", n-1) + "[]]")
	allocs := testing.AllocsPerRun(3, func() {
		v, err := DecodeValue(body, reflect.TypeFor[[][]int]())
		if err != nil || v.Len() != n {
			t.Fatalf("%d elements, %v", v.Len(), err)
		}
	})
	if allocs > 200 {
		t.Errorf("%.0f allocations for %d empty arrays", allocs, n)
	}
	// The limit on elements holds across levels.
	tooMany := jsontext.Value("[" + strings.Repeat(`["1"],`, maxValueElements/2) + `["1"]]`)
	if _, err := DecodeValue(tooMany, reflect.TypeFor[[][]int]()); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("%d elements decoded: %v", maxValueElements+2, err)
	}
	if _, err := DecodeValue(jsontext.Value(`[[["1"]]]`), reflect.TypeFor[[][]int]()); err == nil {
		t.Error("a value deeper than its type decoded")
	}
	deep := strings.Repeat("[", maxValueDepth+1) + strings.Repeat("]", maxValueDepth+1)
	if _, err := DecodeValue(jsontext.Value(deep), reflect.TypeOf(nested(maxValueDepth+1))); err == nil {
		t.Error("a type beyond the depth limit decoded")
	}
	if _, err := DecodeValue(jsontext.Value(`"1"`), reflect.TypeFor[int32]()); err == nil {
		t.Error("an int32 decoded")
	}
}

// TestDecodeNeedsOneCompleteValue covers what the first byte alone would
// accept: tx as true, a truncated value, data after the value.
func TestDecodeNeedsOneCompleteValue(t *testing.T) {
	for _, tc := range []struct {
		raw string
		typ reflect.Type
	}{
		{"tx", reflect.TypeFor[bool]()},
		{"fals", reflect.TypeFor[bool]()},
		{"true false", reflect.TypeFor[bool]()},
		{`"1" "2"`, reflect.TypeFor[int]()},
		{`"1`, reflect.TypeFor[string]()},
		{`["a"`, reflect.TypeFor[[]string]()},
		{`{"A":"1","B":[]} x`, reflect.TypeFor[pair]()},
		{"", reflect.TypeFor[string]()},
	} {
		if v, err := DecodeValue(jsontext.Value(tc.raw), tc.typ); err == nil {
			t.Errorf("%q decoded to %v", tc.raw, v)
		}
	}
	if v, err := DecodeValue(jsontext.Value(" true "), reflect.TypeFor[bool]()); err != nil || !v.Bool() {
		t.Errorf("true with white space: %v, %v", v, err)
	}
}

// TestErrorsBoundClientText: an error that becomes the body of a 400 answer
// holds at most 40 characters of each client text, so a long token is not
// echoed back in full.
func TestErrorsBoundClientText(t *testing.T) {
	long := strings.Repeat("7", 1<<20)
	name := strings.Repeat("A", 1<<20)
	for _, tc := range []struct {
		raw string
		typ reflect.Type
	}{
		{`"` + long + `"`, reflect.TypeFor[int]()},
		{`"` + long + `"`, reflect.TypeFor[float64]()},
		{`"` + long + `"`, reflect.TypeFor[bool]()},
		{long, reflect.TypeFor[string]()},
		{long, reflect.TypeFor[[]int]()},
		{long, reflect.TypeFor[pair]()},
		{`{"` + name + `":"1"}`, reflect.TypeFor[pair]()},
	} {
		d, err := Descriptor(tc.typ)
		if err != nil {
			t.Fatal(err)
		}
		_, decodeErr := DecodeValue(jsontext.Value(tc.raw), tc.typ)
		validErr := ValidValue(d, jsontext.Value(tc.raw))
		for _, err := range []error{decodeErr, validErr} {
			if err == nil || len(err.Error()) > 200 {
				t.Errorf("%.20s... as %s: an error of %d bytes, want an error of at most 200", tc.raw, d, len(fmt.Sprint(err)))
			}
		}
	}
	// A field name of the descriptor, which the browser sends too.
	field := "F" + strings.Repeat("a", 4000)
	if err := ValidValue("{"+field+":i}", jsontext.Value(`{"`+field+`":"x"}`)); err == nil || len(err.Error()) > 200 {
		t.Errorf("a long field name: an error of %d bytes, want an error of at most 200", len(fmt.Sprint(err)))
	}
}
