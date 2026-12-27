package render

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"encoding/json/jsontext"
)

// Typed values of the wire format: scalars, structs and slices, described by
// a type descriptor and encoded as JSON. browser/wireValues.js is the
// other side.
//
//	type  = "i" | "f" | "t" | "b"           int, float64, string, bool
//	      | "?" ( "i" | "f" | "t" | "b" )    optional value: *int, *float64, *string, *bool
//	      | "[" type "]"                     slice
//	      | "{" [ field { "," field } ] "}"  struct, fields in declaration order
//	field = name ":" type
//
// An int is a decimal string, a float64 a number string as FloatEntry writes
// it, a string a string, a bool a boolean, a slice an array (a nil slice
// too) and a struct an object holding exactly its fields under their Go
// names, an optional value null for nil and its scalar otherwise. Numbers
// travel as strings because JSON numbers lose 64-bit integers and cannot
// say NaN. A pointer's identity never travels: each optional value decodes
// to a pointer of its own. A struct's file and stored file fields never
// travel (leftOut): it travels without them, as if it had none.

// maxValueDepth bounds how deeply structs and slices nest: at most this
// many levels, an empty struct counting as one, as parseDescriptor and the
// browser's descriptor parser allow. Types deeper than this are not part of
// the vocabulary, and decoding never recurses further.
const maxValueDepth = 8

// Descriptor returns the type descriptor of t, the text the translator
// writes in transpile.JS.Types for the same type. Named types are described
// as their underlying type. It refuses every type outside the vocabulary.
// The descriptor of a slice or struct type, or the error, is built once
// (descriptors): every marker checks and encodes its captures.
func Descriptor(t reflect.Type) (string, error) {
	if k := t.Kind(); k != reflect.Slice && k != reflect.Struct {
		return descriptorAt(t, 0)
	}
	if e, ok := descriptors.Load(t); ok {
		return e.(descriptor).text, e.(descriptor).err
	}
	text, err := descriptorAt(t, 0)
	descriptors.Store(t, descriptor{text, err})
	return text, err
}

// descriptors holds the descriptor of each slice and struct type that
// Descriptor was asked for, by reflect.Type. Types are those of the
// program, so it stays small.
var descriptors sync.Map

// descriptor is what Descriptor returns for one type.
type descriptor struct {
	text string
	err  error
}

func descriptorAt(t reflect.Type, depth int) (string, error) {
	if depth == maxValueDepth && (t.Kind() == reflect.Slice || t.Kind() == reflect.Struct) {
		return "", fmt.Errorf("%s nests structs and slices more than %d deep", t, maxValueDepth)
	}
	switch t.Kind() {
	case reflect.Bool:
		return "b", nil
	case reflect.Int:
		return "i", nil
	case reflect.Float64:
		return "f", nil
	case reflect.String:
		return "t", nil
	case reflect.Pointer:
		// An optional value: nil or a pointer to a scalar, of no name, as
		// the translator holds it.
		if t.Name() != "" {
			return "", fmt.Errorf("type %s is not a value of the reactive vocabulary: a named pointer type does not travel; use *%s", t, t.Elem())
		}
		switch t.Elem().Kind() {
		case reflect.Bool, reflect.Int, reflect.Float64, reflect.String:
			d, err := descriptorAt(t.Elem(), depth)
			return "?" + d, err
		}
		return "", fmt.Errorf("type %s is not a value of the reactive vocabulary%s", t, convertClause(t.Elem()))
	case reflect.Slice:
		elem, err := descriptorAt(t.Elem(), depth+1)
		return "[" + elem + "]", err
	case reflect.Struct:
		var fields []string
		for i := range t.NumField() {
			f := t.Field(i)
			if leftOut(f.Type) {
				continue
			}
			if !f.IsExported() || f.Anonymous || f.Tag != "" {
				return "", fmt.Errorf("%s: field %s is unexported, embedded or tagged", t, f.Name)
			}
			d, err := descriptorAt(f.Type, depth+1)
			if err != nil {
				return "", err
			}
			fields = append(fields, f.Name+":"+d)
		}
		return "{" + strings.Join(fields, ",") + "}", nil
	}
	return "", fmt.Errorf("type %s is not a value of the reactive vocabulary%s", t, convertClause(t))
}

// leftOut reports the type of a struct field that never travels: a file
// field (*multipart.FileHeader) or a stored file field (StoredFile), one
// file or a slice of them. The browser has no value for a file, and a form
// never gives one back (Shown). transpile's leftOut is the twin.
func leftOut(t reflect.Type) bool {
	if t.Kind() == reflect.Slice {
		t = t.Elem()
	}
	return t == fileType || t == storedType
}

// convertClause names what to write instead of a sized or unsigned integer
// type or float32, which no value, field or parameter may have: one integer
// type keeps the Go and JavaScript sides identical. It is empty for any
// other type.
func convertClause(t reflect.Type) string {
	switch t.Kind() {
	case reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
		return "; use int and convert at the boundary, as int(id)"
	case reflect.Float32:
		return "; use float64"
	}
	return ""
}

// EncodeValue returns v in the encoded form, as JSON text. A struct becomes
// a JSON object with its fields in declaration order. A string that is not
// valid UTF-8, anywhere in v, is refused (ErrNotUTF8).
func EncodeValue(v reflect.Value) (jsontext.Value, error) {
	_, value, err := encodeTyped(v)
	return value, err
}

// encodeTyped returns the descriptor of v's type and v in the encoded
// form, or Descriptor's error, or the one of text that is not valid UTF-8.
// Every value the server gives the browser to compute with is written here.
func encodeTyped(v reflect.Value) (string, jsontext.Value, error) {
	d, err := Descriptor(v.Type())
	if err != nil {
		return "", nil, err
	}
	value, bad := appendEncoded(nil, v)
	if bad != nil {
		return "", nil, bad
	}
	return d, value, nil
}

// ErrNotUTF8 is the error of a value that holds text that is not valid
// UTF-8: the browser would read U+FFFD where the server computes on the
// bytes, so the two renders would differ, and two arguments of a resource
// would share one key.
var ErrNotUTF8 = errors.New("holds text that is not valid UTF-8: the browser would read another text; pass it through ui.ValidText where it enters")

// textError is ErrNotUTF8 of the string at path in a value, such as
// [3].Name; it never holds the text, which may be a secret.
type textError struct{ path string }

func (e *textError) Error() string { return "value" + e.path + " " + ErrNotUTF8.Error() }

func (e *textError) Unwrap() error { return ErrNotUTF8 }

// appendEncoded appends the encoded form of v, whose type Descriptor
// accepted, to dst: one pass, no value per field or element. Strings are
// quoted as json.Marshal quotes them; one that is not valid UTF-8 is the
// error, with its place in v.
func appendEncoded(dst []byte, v reflect.Value) (out []byte, bad *textError) {
	switch v.Kind() {
	case reflect.String:
		dst, err := jsontext.AppendQuote(dst, v.String())
		if err != nil { // the one thing it refuses
			return nil, &textError{}
		}
		return dst, nil
	case reflect.Bool:
		return strconv.AppendBool(dst, v.Bool()), nil
	case reflect.Int:
		dst = append(dst, '"')
		dst = strconv.AppendInt(dst, v.Int(), 10)
		return append(dst, '"'), nil
	case reflect.Float64:
		dst, _ = jsontext.AppendQuote(dst, FloatEntry(v.Float()))
		return dst, nil
	case reflect.Pointer:
		if v.IsNil() {
			return append(dst, "null"...), nil
		}
		return appendEncoded(dst, v.Elem())
	case reflect.Slice:
		dst = append(dst, '[')
		for i := range v.Len() {
			if i > 0 {
				dst = append(dst, ',')
			}
			if dst, bad = appendEncoded(dst, v.Index(i)); bad != nil {
				bad.path = "[" + strconv.Itoa(i) + "]" + bad.path
				return nil, bad
			}
		}
		return append(dst, ']'), nil
	}
	// A struct.
	t := v.Type()
	dst = append(dst, '{')
	first := true
	for i := range v.NumField() {
		if leftOut(t.Field(i).Type) {
			continue
		}
		if !first {
			dst = append(dst, ',')
		}
		first = false
		dst, _ = jsontext.AppendQuote(dst, t.Field(i).Name)
		dst = append(dst, ':')
		if dst, bad = appendEncoded(dst, v.Field(i)); bad != nil {
			bad.path = "." + t.Field(i).Name + bad.path
			return nil, bad
		}
	}
	return append(dst, '}'), nil
}

// TypedValue returns the pair [TYPE, value] of v, the form of a procedure
// result and of a shard request's signal values. A signal entry is
// [id, TYPE, value]: the same two elements after the identity.
func TypedValue(v reflect.Value) ([]any, error) {
	d, value, err := encodeTyped(v)
	if err != nil {
		return nil, err
	}
	return []any{d, value}, nil
}

// maxValueElements bounds the slice elements and struct fields of one
// decoded value, all levels together, so a body full of empty arrays
// cannot make the server build millions of slices. The body itself is
// limited by the caller: procedure calls and shard requests read at most
// 1 MiB (maxBody in ui/endpoint.go).
const maxValueElements = 100_000

// DecodeValue reads raw as a value of type t. It is strict, as the browser
// is: a JSON value of the wrong kind, null where no optional value is, a
// number that is not in the canonical form or outside its type, a missing,
// unknown or repeated struct field, invalid UTF-8 and data after the value
// are errors. Struct fields may come in any order. An empty array is an
// empty, non-nil slice; an optional value is nil or a new pointer, shared
// with nothing. The value is read in one pass from one decoder; nesting is
// bounded by the type, which Descriptor limits, and size by
// maxValueElements.
func DecodeValue(raw jsontext.Value, t reflect.Type) (reflect.Value, error) {
	if _, err := Descriptor(t); err != nil {
		return reflect.Value{}, err
	}
	d := &decoder{reader: newReader(raw), empty: map[reflect.Type]reflect.Value{}}
	out := reflect.New(t).Elem()
	if err := d.value(out); err != nil {
		return reflect.Value{}, err
	}
	if err := d.end(raw); err != nil {
		return reflect.Value{}, err
	}
	return out, nil
}

var errNull = errors.New("null is not a value")

// reader holds what decoder and validator share: the tokens of one value
// and the budget of its elements and fields.
type reader struct {
	dec    *jsontext.Decoder
	budget int // elements and fields still allowed
}

func newReader(raw jsontext.Value) reader {
	return reader{dec: jsontext.NewDecoder(bytes.NewReader(raw)), budget: maxValueElements}
}

// count takes one element or field from the budget.
func (r *reader) count() error {
	if r.budget--; r.budget < 0 {
		return fmt.Errorf("more than %d slice elements and struct fields in one value", maxValueElements)
	}
	return nil
}

// end checks that nothing follows the value that was read from raw.
func (r *reader) end(raw jsontext.Value) error {
	if _, err := r.dec.ReadToken(); err != io.EOF {
		return fmt.Errorf("%.40q is not one complete JSON value", raw)
	}
	return nil
}

// decoder reads one value token by token.
type decoder struct {
	reader
	// empty holds one empty, non-nil slice per type, which every empty
	// array shares: its length and capacity are 0, so nothing can write
	// through it.
	empty map[reflect.Type]reflect.Value
}

// value sets out, settable and of a type Descriptor accepted, from the
// next value.
func (d *decoder) value(out reflect.Value) error {
	tok, err := d.dec.ReadToken()
	if err != nil {
		return err
	}
	kind := tok.Kind()
	if out.Kind() == reflect.Pointer {
		// An optional value: null is nil, anything else its scalar.
		if kind == 'n' {
			out.SetZero()
			return nil
		}
		out.Set(reflect.New(out.Type().Elem()))
		out = out.Elem()
	}
	if kind == 'n' {
		return errNull
	}
	switch out.Kind() {
	case reflect.Bool:
		if kind != 't' && kind != 'f' {
			return fmt.Errorf("a boolean expected, got %.40s", tok)
		}
		out.SetBool(tok.Bool())
		return nil
	case reflect.Slice:
		if kind != '[' {
			return fmt.Errorf("an array expected, got %.40s", tok)
		}
		return d.slice(out)
	case reflect.Struct:
		if kind != '{' {
			return fmt.Errorf("an object expected, got %.40s", tok)
		}
		return d.object(out)
	}
	if kind != '"' {
		return fmt.Errorf("a string expected, got %.40s", tok)
	}
	s := tok.String()
	switch out.Kind() {
	case reflect.String:
		out.SetString(s)
	case reflect.Int:
		n, err := parseInt(s, out.Type().Bits())
		if err != nil {
			return err
		}
		out.SetInt(n)
	case reflect.Float64:
		f, err := parseFloat(s)
		if err != nil {
			return err
		}
		out.SetFloat(f)
	}
	return nil
}

// A number is accepted only in the canonical form that both sides write,
// the one it encodes back to: no leading zeros and no sign on an int zero,
// and for a float64 the shortest digits as JavaScript's String writes them
// (and -0), never a value outside the range.

// parseInt reads an int of bits bits, the width of Go's int on the server.
func parseInt(s string, bits int) (int64, error) {
	n, err := strconv.ParseInt(s, 10, bits)
	if err != nil || strconv.FormatInt(n, 10) != s {
		return 0, fmt.Errorf("%.40q is not an integer of %d bits in canonical form", s, bits)
	}
	return n, nil
}

func parseFloat(s string) (float64, error) {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || FloatEntry(f) != s {
		return 0, fmt.Errorf("%.40q is not a float64 in canonical form", s)
	}
	return f, nil
}

// slice reads the elements of an array whose [ was read, growing out in
// place.
func (d *decoder) slice(out reflect.Value) error {
	t := out.Type()
	empty, ok := d.empty[t]
	if !ok {
		empty = reflect.MakeSlice(t, 0, 0)
		d.empty[t] = empty
	}
	out.Set(empty)
	for d.dec.PeekKind() != ']' {
		if err := d.count(); err != nil {
			return err
		}
		n := out.Len()
		if n == out.Cap() {
			out.Grow(max(n, 4)) // doubling: amortized growth
		}
		out.SetLen(n + 1)
		if err := d.value(out.Index(n)); err != nil {
			return fmt.Errorf("element %d: %w", n, err)
		}
	}
	_, err := d.dec.ReadToken() // ]
	return err
}

// travelling returns the number of fields of the struct type t that travel.
func travelling(t reflect.Type) int {
	n := 0
	for i := range t.NumField() {
		if !leftOut(t.Field(i).Type) {
			n++
		}
	}
	return n
}

// object reads the fields of an object whose { was read. The decoder
// refuses repeated names itself.
func (d *decoder) object(out reflect.Value) error {
	t := out.Type()
	found := 0
	for d.dec.PeekKind() != '}' {
		if err := d.count(); err != nil {
			return err
		}
		tok, err := d.dec.ReadToken()
		if err != nil {
			return err
		}
		name := tok.String()
		f, ok := t.FieldByName(name)
		if !ok || len(f.Index) != 1 || leftOut(f.Type) {
			return fmt.Errorf("unknown field %.40q", name)
		}
		if err := d.value(out.Field(f.Index[0])); err != nil {
			return fmt.Errorf("field %.40s: %w", name, err)
		}
		found++
	}
	if want := travelling(t); found != want {
		return fmt.Errorf("%d of the %d fields of %s", found, want, t)
	}
	_, err := d.dec.ReadToken() // }
	return err
}
