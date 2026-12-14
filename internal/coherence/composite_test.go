package coherence

import (
	"cmp"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// A slice travels as ["slice", [element, ...]] and a struct as
// ["struct", [[name, value], ...]], every element and field value tagged in
// turn. Text holds the content re-encoded by Go with the fields sorted by
// name, so two values are equal exactly when their texts are, whichever
// side produced them and in whatever order JavaScript listed the keys.

// namedValue is one struct field.
type namedValue struct {
	Name  string
	Value value
}

func (n namedValue) MarshalJSON() ([]byte, error) {
	return json.Marshal([]any{n.Name, n.Value})
}

func (n *namedValue) UnmarshalJSON(data []byte) error {
	var raw []jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw) != 2 {
		return fmt.Errorf("struct field %s does not have two elements", data)
	}
	if err := json.Unmarshal(raw[0], &n.Name); err != nil {
		return err
	}
	return json.Unmarshal(raw[1], &n.Value)
}

func sliceValue(elems []value) value {
	if elems == nil {
		elems = []value{}
	}
	return value{"slice", mustJSON(elems)}
}

func structValue(fields []namedValue) value {
	fields = slices.Clone(fields)
	if fields == nil {
		fields = []namedValue{}
	}
	slices.SortFunc(fields, func(a, b namedValue) int { return cmp.Compare(a.Name, b.Name) })
	return value{"struct", mustJSON(fields)}
}

func mustJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(data)
}

func decodeComposite(typ string, content jsontext.Value) (value, error) {
	if typ == "slice" {
		var elems []value
		err := json.Unmarshal(content, &elems)
		return sliceValue(elems), err
	}
	var fields []namedValue
	if err := json.Unmarshal(content, &fields); err != nil {
		return value{}, err
	}
	for i := 1; i < len(fields); i++ {
		if slices.ContainsFunc(fields[:i], func(f namedValue) bool { return f.Name == fields[i].Name }) {
			return value{}, fmt.Errorf("struct has field %s twice", fields[i].Name)
		}
	}
	return structValue(fields), nil
}

// wireComposite encodes a Go slice or struct.
func wireComposite(rv reflect.Value) (value, error) {
	if rv.Kind() == reflect.Slice {
		elems := make([]value, rv.Len())
		for i := range elems {
			var err error
			if elems[i], err = wireValue(rv.Index(i)); err != nil {
				return value{}, err
			}
		}
		return sliceValue(elems), nil
	}
	var fields []namedValue
	for i := range rv.NumField() {
		v, err := wireValue(rv.Field(i))
		if err != nil {
			return value{}, err
		}
		fields = append(fields, namedValue{rv.Type().Field(i).Name, v})
	}
	return structValue(fields), nil
}

// goComposite decodes a wire slice or struct into a Go value of type t.
func goComposite(v value, t reflect.Type) (reflect.Value, error) {
	if baseOf(t) != v.Type {
		return reflect.Value{}, fmt.Errorf("cannot use %s value as %s", v.Type, t)
	}
	if v.Type == "slice" {
		var elems []value
		if err := json.Unmarshal([]byte(v.Text), &elems); err != nil {
			return reflect.Value{}, err
		}
		out := reflect.MakeSlice(t, len(elems), len(elems))
		for i, e := range elems {
			ev, err := goValue(e, t.Elem())
			if err != nil {
				return reflect.Value{}, err
			}
			out.Index(i).Set(ev)
		}
		return out, nil
	}
	var fields []namedValue
	if err := json.Unmarshal([]byte(v.Text), &fields); err != nil {
		return reflect.Value{}, err
	}
	out := reflect.New(t).Elem()
	for _, f := range fields {
		field := out.FieldByName(f.Name)
		if !field.IsValid() {
			return reflect.Value{}, fmt.Errorf("%s has no field %s", t, f.Name)
		}
		fv, err := goValue(f.Value, field.Type())
		if err != nil {
			return reflect.Value{}, err
		}
		field.Set(fv)
	}
	return out, nil
}

// boundaryValues are the inputs for a parameter of type t with wire type
// base. Composite inputs stay few: a struct gets three values in which
// each field takes the first, middle and last boundary value of its type
// in turn, plus two with every float field at negative and positive zero;
// a slice is empty, has one element or has three.
func boundaryValues(t reflect.Type, base string) []value {
	switch base {
	case "slice":
		p := picks(t.Elem())
		return []value{sliceValue(nil), sliceValue(p[:1]), sliceValue(p)}
	case "struct":
		var out []value
		for k := range 3 {
			var fields []namedValue
			for j := range t.NumField() {
				f := t.Field(j)
				fields = append(fields, namedValue{f.Name, picks(f.Type)[(j+k)%3]})
			}
			out = append(out, structValue(fields))
		}
		// Negative and positive zero in every float field, so equality
		// meets the two zeros that == treats as equal.
		for _, zero := range []float64{math.Copysign(0, -1), 0} {
			var fields []namedValue
			hasFloat := false
			for j := range t.NumField() {
				f := t.Field(j)
				v := picks(f.Type)[0]
				if baseOf(f.Type) == "float" {
					v, hasFloat = floatValue(zero), true
				}
				fields = append(fields, namedValue{f.Name, v})
			}
			if hasFloat {
				out = append(out, structValue(fields))
			}
		}
		return out
	}
	return boundaries[base]
}

// picks are the first, middle and last boundary values of t.
func picks(t reflect.Type) []value {
	all := boundaryValues(t, baseOf(t))
	return []value{all[0], all[len(all)/2], all[len(all)-1]}
}

// TestHarnessCompositeMismatch checks that the composite encoding tells a
// number from an int inside a slice, that a translation changing an input in
// place fails, and that the key order of a JavaScript object does not matter.
func TestHarnessCompositeMismatch(t *testing.T) {
	failures := runHand(t, map[string]map[string]handSource{
		"compositeSliceLiteral": {"A": {"() => (a, b) => [a, b, Number(a) + Number(b)]", nil}},
		"compositeFieldAssign":  {"A": {"() => (p, name) => { p.Name = name; return p; }", nil}},
	})
	text := strings.Join(failures, "\n")
	for _, want := range []string{
		`compositeSliceLiteral, form A`, `["float"`,
		`compositeFieldAssign, form A`, `JavaScript exception "TypeError`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("failures do not contain %q:\n%s", want, text)
		}
	}
	ok := runHand(t, map[string]map[string]handSource{
		"compositePositionalLiteral": {
			"A": {"() => (x, y) => ({Y: y, X: x})", nil},
			"B": {"(x, y) => ({Y: y, X: x})", []string{"x", "y"}},
		},
	})
	for _, f := range ok {
		t.Error(f)
	}
}
