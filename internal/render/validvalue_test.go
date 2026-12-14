package render

import (
	"encoding/json/jsontext"
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"
)

// TestValidValueAgreesWithDecode checks ValidValue against DecodeValue: for
// each type and value, the value is valid for the type's descriptor exactly
// when it decodes as the type.
func TestValidValueAgreesWithDecode(t *testing.T) {
	values := []string{
		`"1"`, `"-9223372036854775808"`, `"9223372036854775808"`, `"007"`, `"-0"`, `1`, `null`, `true`, `"x"`, `""`,
		`"1.5"`, `"1.50"`, `"NaN"`, `"Infinity"`, `"1e+21"`, `"1e21"`,
		`[]`, `["a","b"]`, `[1]`, `[null]`, `[[]]`, `[["1"]]`, `{}`,
		`{"A":"1","B":[]}`, `{"A":"1","B":[true]}`, `{"A":"1"}`, `{"A":"1","B":[],"C":"x"}`, `{"A":"1","B":[],"A":"2"}`,
		`{"a":"1","B":[]}`, `{"A":"1","B":null}`, `{"Größe":"1","Ölstand":"2.5"}`,
		`{"Name":"n","Count":"1","Score":"0.5","Tags":["t"],"Empty":{}}`,
		`"1" "2"`, `tx`, `["a"`, ``, "\"\xff\"", `"\ud800"`,
	}
	types := []reflect.Type{
		reflect.TypeFor[int](), reflect.TypeFor[float64](), reflect.TypeFor[string](), reflect.TypeFor[bool](),
		reflect.TypeFor[[]string](), reflect.TypeFor[[][]int](), reflect.TypeFor[empty](), reflect.TypeFor[pair](),
		reflect.TypeFor[maß](), reflect.TypeFor[item](), reflect.TypeFor[[]item](),
	}
	for _, typ := range types {
		d, err := Descriptor(typ)
		if err != nil {
			t.Fatal(err)
		}
		for _, raw := range values {
			_, decodeErr := DecodeValue(jsontext.Value(raw), typ)
			if validErr := ValidValue(d, jsontext.Value(raw)); (validErr == nil) != (decodeErr == nil) {
				t.Errorf("%s as %s: valid %v, decode %v", raw, d, validErr, decodeErr)
			}
		}
	}
}

// decoderCases are the cases of the decoder's table tests in
// values_test.go (TestDecodeIsStrict, TestCanonicalNumbers,
// TestDecodeNeedsOneCompleteValue, TestRoundTrips, TestBrowserExamples),
// with the verdict DecodeValue gives each: values_test.go keeps them inline,
// so they are listed again here and pinned to both validators.
func decoderCases(t *testing.T) []struct {
	raw string
	typ reflect.Type
	ok  bool
} {
	type c = struct {
		raw string
		typ reflect.Type
		ok  bool
	}
	var cases []c
	add := func(typ reflect.Type, ok bool, raws ...string) {
		for _, raw := range raws {
			cases = append(cases, c{raw, typ, ok})
		}
	}
	float, integer := reflect.TypeFor[float64](), reflect.TypeFor[int]()
	add(reflect.TypeFor[pair](), false, `{"A":"1"}`, `{"A":"1","B":[],"C":"x"}`, `{"A":"1","B":[],"A":"2"}`, `{"a":"1","B":[]}`,
		`{"A":1,"B":[]}`, `{"A":"1","B":["true"]}`, `{"A":"1","B":{}}`, `[["A","1"]]`, `{"A":"9223372036854775808","B":[]}`,
		`{"A":"+1","B":[]}`, `{"A":"1.0","B":[]}`, `{"A":" 1","B":[]}`,
		`{"A":null,"B":[]}`, `{"A":"1","B":null}`, `{"A":"1","B":[null]}`, `null`, `{"A":"1","B":[]} x`)
	add(reflect.TypeFor[pair](), true, `{"B":[],"A":"7"}`)
	add(float, false, `"1E5"`, `".5"`, `"inf"`, `"+1"`, `"0x10"`, `"nan"`, `1.5`, `""`,
		`"01.5"`, `"00"`, `"1.50"`, `"1."`, `"1e5"`, `"1e+05"`, `"10e+21"`, `"0e+1"`,
		`"1e400"`, `"-1e400"`, `"1e-400"`, `"0.10000000000000001"`, `"1e+20"`, `"Inf"`)
	add(float, true, `"0"`, `"-0"`, `"1.5"`, `"-0.000001"`, `"1e+21"`, `"1.5e-7"`, `"5e-324"`, `"1.7976931348623157e+308"`,
		`"123456789012345680000"`, `"Infinity"`, `"-Infinity"`, `"NaN"`)
	add(integer, false, `"007"`, `"-0"`, `"00"`, `"-01"`, `"1" "2"`)
	add(integer, true, `"-9223372036854775808"`)
	add(reflect.TypeFor[bool](), false, "tx", "fals", "true false")
	add(reflect.TypeFor[bool](), true, " true ")
	add(reflect.TypeFor[string](), false, `"1`, "")
	add(reflect.TypeFor[[]string](), false, `["a"`)
	add(reflect.TypeFor[item](), true, `{"Name":"","Count":"0","Score":"-0","Tags":[],"Empty":{}}`)
	for _, v := range []any{1<<53 + 1, math.MaxInt64, math.Inf(-1), math.SmallestNonzeroFloat64, celsius(-1.5), "héllo😀", true,
		empty{}, words{"a", "b"}, [][]int{{}, {1}}, maß{Größe: -3, Ölstand: 1e21},
		[]item{{Name: "a", Count: 1<<62 + 1, Score: math.NaN(), Tags: []string{"x"}}, {Score: math.Copysign(0, -1)}},
		[]int{}, holder{A: []int{1, 2}}, person{Name: "Ann", Age: 30}, "go", false, 21} {
		add(reflect.TypeOf(v), true, marshal(t, v))
	}
	return cases
}

// TestValidValuePinnedToDecode runs every decoder case through DecodeValue
// and ValidValue with the type's descriptor: both give the listed verdict.
func TestValidValuePinnedToDecode(t *testing.T) {
	for _, tc := range decoderCases(t) {
		d, err := Descriptor(tc.typ)
		if err != nil {
			t.Fatal(err)
		}
		_, decodeErr := DecodeValue(jsontext.Value(tc.raw), tc.typ)
		validErr := ValidValue(d, jsontext.Value(tc.raw))
		if (decodeErr == nil) != tc.ok || (validErr == nil) != tc.ok {
			t.Errorf("%s as %s: decode %v, valid %v; want accepted %v", tc.raw, d, decodeErr, validErr, tc.ok)
		}
	}
}

// TestValidValueIntWidth: on a server whose int has 32 bits, ValidValue
// refuses what DecodeValue would refuse there.
func TestValidValueIntWidth(t *testing.T) {
	for raw, ok32 := range map[string]bool{`"4294967297"`: false, `"2147483647"`: true, `"-2147483648"`: true, `"2147483648"`: false} {
		if err := validValue("i", jsontext.Value(raw), 32); (err == nil) != ok32 {
			t.Errorf("%s in 32 bits: %v", raw, err)
		}
		if err := validValue("[{A:i}]", jsontext.Value(`[{"A":`+raw+`}]`), 32); (err == nil) != ok32 {
			t.Errorf("%s nested in 32 bits: %v", raw, err)
		}
		if err := validValue("i", jsontext.Value(raw), 64); err != nil {
			t.Errorf("%s in 64 bits: %v", raw, err)
		}
	}
}

func TestValidValueDescriptors(t *testing.T) {
	fields := func(n int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf("F%d:i", i)
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	object := func(n int) string {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf(`"F%d":"1"`, i)
		}
		return "{" + strings.Join(parts, ",") + "}"
	}
	if err := ValidValue(fields(maxStructFields), jsontext.Value(object(maxStructFields))); err != nil {
		t.Errorf("%d fields: %v", maxStructFields, err)
	}
	if err := ValidValue(fields(maxStructFields+1), jsontext.Value(object(maxStructFields+1))); err == nil {
		t.Errorf("%d fields accepted", maxStructFields+1)
	}
	long := "{A" + strings.Repeat("a", maxDescriptorLength) + ":i}"
	if err := ValidValue(long, jsontext.Value(`{}`)); err == nil || !strings.Contains(err.Error(), "bytes") {
		t.Errorf("a descriptor of %d bytes: %v", len(long), err)
	}
	if err := ValidValue("[[[[[[[[i]]]]]]]]", jsontext.Value(`[]`)); err != nil {
		t.Errorf("eight levels: %v", err)
	}
	if err := ValidValue("{a:i,_b:t}", jsontext.Value(`{"a":"1","_b":"x"}`)); err != nil {
		t.Errorf("unexported names, which the browser may write: %v", err)
	}
	for _, bad := range []string{"", "x", "s", "si", "p", "ii", "[i", "[]", "{", "{A}", "{A:i", "{A:i,}", "{A:i,A:t}", "{A b:i}", "{1A:i}",
		"[[[[[[[[[i]]]]]]]]]", "{A:{A:{A:{A:{A:{A:{A:{A:{A:i}}}}}}}}}"} {
		if err := ValidValue(bad, jsontext.Value(`"1"`)); err == nil {
			t.Errorf("descriptor %q accepted", bad)
		}
	}
	// The element budget holds across levels, as for DecodeValue.
	tooMany := jsontext.Value("[" + strings.Repeat(`["1"],`, maxValueElements/2) + `["1"]]`)
	if err := ValidValue("[[i]]", tooMany); err == nil || !strings.Contains(err.Error(), "more than") {
		t.Errorf("%d elements: %v", maxValueElements+2, err)
	}
}
