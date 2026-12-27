package render

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"strings"
	"sync"
	"testing"
)

// encodeBefore is encode as it was before it appended the encoded form in
// one pass: a struct field was marshaled through a map of one entry, a
// slice became a []any. TestEncodeSameAsBefore compares the two.
func encodeBefore(v reflect.Value) (any, error) {
	switch v.Kind() {
	case reflect.String:
		return ValidUTF8(v.String()), nil
	case reflect.Slice:
		out := make([]any, v.Len())
		for i := range out {
			var err error
			if out[i], err = encodeBefore(v.Index(i)); err != nil {
				return nil, err
			}
		}
		return out, nil
	case reflect.Struct:
		var b bytes.Buffer
		b.WriteByte('{')
		for i := range v.NumField() {
			if i > 0 {
				b.WriteByte(',')
			}
			field, err := encodeBefore(v.Field(i))
			if err != nil {
				return nil, err
			}
			pair, err := json.Marshal(map[string]any{v.Type().Field(i).Name: field})
			if err != nil {
				return nil, err
			}
			b.Write(pair[1 : len(pair)-1]) // "name":value without the braces
		}
		b.WriteByte('}')
		return jsontext.Value(b.Bytes()), nil
	}
	entry, _, ok := ScalarEntry(v)
	if !ok {
		return nil, fmt.Errorf("type %s is not a value of the reactive vocabulary%s", v.Type(), convertClause(v.Type()))
	}
	return entry, nil
}

// encodeStrings are strings that need escapes or replacements: quotes,
// backslashes, control characters, HTML's and JavaScript's special
// characters, and ill-formed UTF-8 of each kind.
var encodeStrings = []string{
	"", "plain", `quote " and backslash \`, "\x00\x01\x08\x09\x0a\x0b\x0c\x0d\x1b\x1f\x7f", "<script>&amp;</script>",
	"\u2028\u2029", "é 中 𝄞 \ufeff \ufffd", "\xff", "\xff\xfe", "\xe2\x82", "\xe2\x82x", "\xed\xa0\x80", "\xf4\x90\x80\x80",
	"\xf0\x9f\x98", "a\xc3", "\xc0\xaf", "</head>--><!--", "\\u0041",
}

// encodeValues are values of every kind the codec writes, nested.
func encodeValues() []any {
	type inner struct {
		S string
		F float64
		B bool
	}
	type (
		level  int
		label  string
		levels []level
		outer  struct {
			I     int
			In    inner
			L     []inner
			M     [][]string
			E     struct{}
			Ñame  label
			Ls    levels
			Nil   []int
			Empty []inner
		}
	)
	floats := []float64{0, math.Copysign(0, -1), 1, -1.5, 0.1, 1e21, 1e-7, 123456789.125, 1.5e300, 5e-324,
		math.MaxFloat64, math.NaN(), math.Inf(1), math.Inf(-1)}
	ints := []int{0, -1, 1, math.MaxInt, math.MinInt, 1 << 53, 1<<53 + 1}
	values := []any{true, false, celsius(-0.5), level(7), label("x"), levels{1, 2}, levels(nil), empty{},
		maß{Größe: 3, Ölstand: 1.25}, nested(maxValueDepth), [][]int{{}, nil, {1}}}
	for _, s := range encodeStrings {
		values = append(values, s, []string{s, s}, inner{S: s}, label(s))
	}
	for _, f := range floats {
		values = append(values, f, inner{F: f})
	}
	for _, n := range ints {
		values = append(values, n)
	}
	values = append(values, floats, ints, encodeStrings, outer{
		I: -42, In: inner{"in", math.Copysign(0, -1), true}, L: []inner{{"a", 1e-9, false}, {"\xff<>", math.Inf(1), true}},
		M: [][]string{{"x", "\u2028"}, nil, {}}, Ñame: "n\"ame", Ls: levels{math.MaxInt}, Empty: []inner{},
	}, []outer{{}, {I: 1}})
	return values
}

// The value codec writes the bytes it wrote before it appended in one pass,
// for values of every kind and strings that need escapes, alone and inside
// slices and structs; and it refuses what it refused, with the same error.
func TestEncodeSameAsBefore(t *testing.T) {
	for _, x := range encodeValues() {
		v := reflect.ValueOf(x)
		before, err := encodeBefore(v)
		if err != nil {
			t.Fatalf("%T: %v", x, err)
		}
		want, err := json.Marshal(before, json.Deterministic(true))
		if err != nil {
			t.Fatalf("%T: %v", x, err)
		}
		got, err := EncodeValue(v)
		if err != nil {
			t.Fatalf("%T: %v", x, err)
		}
		if !bytes.Equal(got, want) {
			t.Errorf("%T %q:\n got %s\nwant %s", x, x, got, want)
		}
		if data, err := json.Marshal(got, json.Deterministic(true)); err != nil || !bytes.Equal(data, want) {
			t.Errorf("%T %q marshaled:\n got %s, %v\nwant %s", x, x, data, err, want)
		}
		typed, err := TypedValue(v)
		if err != nil {
			t.Fatalf("%T: %v", x, err)
		}
		d, _ := Descriptor(v.Type())
		wantTyped, _ := json.Marshal([]any{d, before})
		if data, err := json.Marshal(typed); err != nil || !bytes.Equal(data, wantTyped) {
			t.Errorf("TypedValue(%T):\n got %s, %v\nwant %s", x, data, err, wantTyped)
		}
	}
	for _, x := range []any{int64(1), float32(1), map[string]int{}, []any{}, struct{ a int }{}, []map[string]int{}, nested(maxValueDepth + 1)} {
		_, err := EncodeValue(reflect.ValueOf(x))
		_, errDescriptor := Descriptor(reflect.TypeOf(x))
		if err == nil || err.Error() != errDescriptor.Error() {
			t.Errorf("%T: %v, want %v", x, err, errDescriptor)
		}
	}
}

// Encoding a slice of structs allocates the result as it grows, not a
// value per field or element.
func TestEncodeAllocations(t *testing.T) {
	type row struct {
		Name  string
		Count int
		On    bool
		Tags  []string
		Empty struct{}
	}
	rows := make([]row, 1000)
	for i := range rows {
		rows[i] = row{Name: strings.Repeat("<", i%7), Count: i, On: i%2 == 0, Tags: []string{"a", "b\n"}}
	}
	v := reflect.ValueOf(rows)
	if n := testing.AllocsPerRun(5, func() { EncodeValue(v) }); n > 40 {
		t.Errorf("%v allocations for 1000 rows", n)
	}
}

// The descriptor of a struct or slice type is built once: every marker
// checks and encodes its captures. Concurrent renders get the same
// descriptor and the same error.
func TestDescriptorCached(t *testing.T) {
	type row struct {
		Name string
		Tags []string
	}
	types := []reflect.Type{reflect.TypeFor[row](), reflect.TypeFor[[]row](), reflect.TypeFor[[]map[string]int](), reflect.TypeOf(nested(maxValueDepth + 1))}
	want := make([]string, len(types))
	for i, typ := range types {
		d, err := descriptorAt(typ, 0)
		want[i] = fmt.Sprint(d, err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i, typ := range types {
				if d, err := Descriptor(typ); fmt.Sprint(d, err) != want[i] {
					t.Errorf("%s: %q %v, want %s", typ, d, err, want[i])
				}
			}
		})
	}
	wg.Wait()
	if n := testing.AllocsPerRun(10, func() { Descriptor(types[0]) }); n != 0 {
		t.Errorf("%v allocations for a struct seen before", n)
	}
}
