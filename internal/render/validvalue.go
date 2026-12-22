package render

import (
	"errors"
	"fmt"
	"go/token"
	"strconv"
	"strings"

	"encoding/json/jsontext"
)

// Limits of a type descriptor that arrives from the browser, so that reading
// one costs little. A signal created inside a shard has to keep within them
// too (NextState), since the browser sends it back; page state outside
// shards has no such limit.
const (
	maxDescriptorLength = 4096
	maxStructFields     = 64
)

// ValidValue reports whether raw is a value of the type that descriptor
// describes, by the rules DecodeValue applies to a type with that
// descriptor: canonical numbers, well-formed strings, struct fields exactly
// the descriptor's and each once, nesting at most maxValueDepth, at most
// maxValueElements elements and fields, nothing after the value. It reads
// the descriptor and the value as text and builds no Go type: both come
// from the browser, and the runtime keeps every type it builds for ever.
func ValidValue(descriptor string, raw jsontext.Value) error {
	return validValue(descriptor, raw, strconv.IntSize)
}

// validValue is ValidValue for an int of intBits bits, the width of Go's int
// on the server, as DecodeValue reads it.
func validValue(descriptor string, raw jsontext.Value, intBits int) error {
	t, err := shapeOf(descriptor)
	if err != nil {
		return err
	}
	v := &validator{reader: newReader(raw), intBits: intBits}
	if err := v.value(t); err != nil {
		return err
	}
	return v.end(raw)
}

// checkDescriptor reports whether a request could carry a type of
// descriptor d: whether ValidValue would accept the descriptor.
func checkDescriptor(d string) error {
	_, err := shapeOf(d)
	return err
}

// shapeOf parses descriptor within the limits of one from the browser.
func shapeOf(descriptor string) (*shape, error) {
	if len(descriptor) > maxDescriptorLength {
		return nil, fmt.Errorf("a type descriptor of more than %d bytes", maxDescriptorLength)
	}
	t, rest, err := parseDescriptor(descriptor, 0)
	if err == nil && rest != "" {
		err = fmt.Errorf("%.20q after the type", rest)
	}
	if err != nil {
		return nil, fmt.Errorf("type descriptor %.40q: %w", descriptor, err)
	}
	return t, nil
}

// shape is a parsed type descriptor: kind is one of i f t b for a scalar,
// ? for an optional value of the scalar elem, [ for a slice of elem, { for
// a struct of fields in order.
type shape struct {
	kind   byte
	elem   *shape
	fields []shapeField
}

type shapeField struct {
	name  string
	shape *shape
}

var errNoType = errors.New("type expected")

// parseDescriptor reads the type at the start of s, inside depth slices and
// structs, and returns it with the text after it.
func parseDescriptor(s string, depth int) (*shape, string, error) {
	if s == "" {
		return nil, "", errNoType
	}
	switch c := s[0]; {
	case c == 'i' || c == 'f' || c == 't' || c == 'b':
		return &shape{kind: c}, s[1:], nil
	case c == '?' && len(s) > 1 && strings.IndexByte("iftb", s[1]) >= 0:
		return &shape{kind: '?', elem: &shape{kind: s[1]}}, s[2:], nil
	case (c == '[' || c == '{') && depth == maxValueDepth:
		return nil, "", fmt.Errorf("more than %d levels of slices and structs", maxValueDepth)
	case c == '[':
		elem, rest, err := parseDescriptor(s[1:], depth+1)
		if err != nil {
			return nil, "", err
		}
		rest, ok := strings.CutPrefix(rest, "]")
		if !ok {
			return nil, "", errors.New(`"]" expected`)
		}
		return &shape{kind: '[', elem: elem}, rest, nil
	case c == '{':
		return parseFields(s[1:], depth)
	}
	return nil, "", fmt.Errorf("%w at %.20q", errNoType, s)
}

// parseFields reads the fields of a struct after its "{".
func parseFields(s string, depth int) (*shape, string, error) {
	st := &shape{kind: '{'}
	if rest, ok := strings.CutPrefix(s, "}"); ok {
		return st, rest, nil
	}
	for {
		name, rest, ok := strings.Cut(s, ":")
		if !ok || !token.IsIdentifier(name) || st.field(name) != nil {
			return nil, "", fmt.Errorf("field name %.40q is not a name of its own", name)
		}
		if len(st.fields) == maxStructFields {
			return nil, "", fmt.Errorf("a struct of more than %d fields", maxStructFields)
		}
		t, rest, err := parseDescriptor(rest, depth+1)
		if err != nil {
			return nil, "", err
		}
		st.fields = append(st.fields, shapeField{name: name, shape: t})
		switch {
		case strings.HasPrefix(rest, "}"):
			return st, rest[1:], nil
		case strings.HasPrefix(rest, ","):
			s = rest[1:]
		default:
			return nil, "", errors.New(`"," or "}" expected`)
		}
	}
}

// field returns the shape of the struct field name, or nil.
func (st *shape) field(name string) *shape {
	for _, f := range st.fields {
		if f.name == name {
			return f.shape
		}
	}
	return nil
}

// validator reads one value token by token, as decoder does.
type validator struct {
	reader
	intBits int // the width of an int
}

// value checks the next value against t.
func (v *validator) value(t *shape) error {
	tok, err := v.dec.ReadToken()
	if err != nil {
		return err
	}
	kind := tok.Kind()
	if t.kind == '?' {
		if kind == 'n' {
			return nil
		}
		t = t.elem
	}
	switch {
	case kind == 'n':
		return errNull
	case t.kind == 'b':
		if kind != 't' && kind != 'f' {
			return fmt.Errorf("a boolean expected, got %.40s", tok)
		}
		return nil
	case t.kind == '[':
		if kind != '[' {
			return fmt.Errorf("an array expected, got %.40s", tok)
		}
		return v.slice(t.elem)
	case t.kind == '{':
		if kind != '{' {
			return fmt.Errorf("an object expected, got %.40s", tok)
		}
		return v.object(t)
	case kind != '"':
		return fmt.Errorf("a string expected, got %.40s", tok)
	case t.kind == 'i':
		_, err = parseInt(tok.String(), v.intBits)
	case t.kind == 'f':
		_, err = parseFloat(tok.String())
	}
	return err
}

// slice checks the elements of an array whose [ was read.
func (v *validator) slice(elem *shape) error {
	for n := 0; v.dec.PeekKind() != ']'; n++ {
		if err := v.count(); err != nil {
			return err
		}
		if err := v.value(elem); err != nil {
			return fmt.Errorf("element %d: %w", n, err)
		}
	}
	_, err := v.dec.ReadToken() // ]
	return err
}

// object checks the fields of an object whose { was read. The decoder
// refuses repeated names itself.
func (v *validator) object(t *shape) error {
	found := 0
	for v.dec.PeekKind() != '}' {
		if err := v.count(); err != nil {
			return err
		}
		tok, err := v.dec.ReadToken()
		if err != nil {
			return err
		}
		name := tok.String()
		field := t.field(name)
		if field == nil {
			return fmt.Errorf("unknown field %.40q", name)
		}
		if err := v.value(field); err != nil {
			return fmt.Errorf("field %.40s: %w", name, err)
		}
		found++
	}
	if found != len(t.fields) {
		return fmt.Errorf("%d of the %d fields", found, len(t.fields))
	}
	_, err := v.dec.ReadToken() // }
	return err
}
