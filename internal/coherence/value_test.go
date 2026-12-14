package coherence

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

// value is one Go value in its wire form, shared by inputs and outcomes on
// both sides. Text is the decimal integer, the 16 hex digits of a float's bit
// pattern ("nan" for every not-a-number value), the string itself, "true"
// or "false", or for a slice or struct the canonical JSON of its content
// (see composite_test.go), so values stay comparable with ==.
type value struct {
	Type string // "int", "float", "string", "bool", "slice" or "struct"
	Text string
}

// MarshalJSON writes the tagged pair, for example ["int","-3"] or
// ["bool",true].
func (v value) MarshalJSON() ([]byte, error) {
	if v.Type == "slice" || v.Type == "struct" {
		return json.Marshal([]any{v.Type, jsontext.Value(v.Text)})
	}
	if v.Type == "bool" {
		return json.Marshal([]any{v.Type, v.Text == "true"})
	}
	return json.Marshal([]string{v.Type, v.Text})
}

// UnmarshalJSON reads a tagged pair and rejects any other shape, so a
// JavaScript value of the wrong kind cannot pass as a Go one.
func (v *value) UnmarshalJSON(data []byte) error {
	var raw []jsontext.Value
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	if len(raw) != 2 {
		return fmt.Errorf("tagged value %s does not have two elements", data)
	}
	var typ string
	if err := json.Unmarshal(raw[0], &typ); err != nil {
		return err
	}
	if typ == "slice" || typ == "struct" {
		var err error
		*v, err = decodeComposite(typ, raw[1])
		return err
	}
	var content any
	if err := json.Unmarshal(raw[1], &content); err != nil {
		return err
	}
	switch text := content.(type) {
	case bool:
		if typ == "bool" {
			*v = value{typ, strconv.FormatBool(text)}
			return nil
		}
	case string:
		if typ == "int" || typ == "float" || typ == "string" {
			*v = value{typ, text}
			return nil
		}
	}
	return fmt.Errorf("malformed tagged value %s", data)
}

func floatValue(f float64) value {
	if math.IsNaN(f) {
		return value{"float", "nan"}
	}
	return value{"float", fmt.Sprintf("%016x", math.Float64bits(f))}
}

// wireValue encodes a Go value by its kind, so named types travel as their
// underlying type.
func wireValue(rv reflect.Value) (value, error) {
	switch rv.Kind() {
	case reflect.Int:
		return value{"int", strconv.FormatInt(rv.Int(), 10)}, nil
	case reflect.Float64:
		return floatValue(rv.Float()), nil
	case reflect.String:
		return value{"string", rv.String()}, nil
	case reflect.Bool:
		return value{"bool", strconv.FormatBool(rv.Bool())}, nil
	case reflect.Slice, reflect.Struct:
		return wireComposite(rv)
	}
	return value{}, fmt.Errorf("unsupported Go type %s", rv.Type())
}

// goValue decodes a wire value into a Go value of type t.
func goValue(v value, t reflect.Type) (reflect.Value, error) {
	var x any
	var err error
	switch v.Type {
	case "int":
		x, err = strconv.ParseInt(v.Text, 10, 64)
	case "float":
		x, err = parseFloat(v.Text)
	case "string":
		x = v.Text
	case "bool":
		x, err = strconv.ParseBool(v.Text)
	case "slice", "struct":
		return goComposite(v, t)
	case "event":
		return eventOf(v.Text)
	default:
		err = fmt.Errorf("unknown value type %q", v.Type)
	}
	if err != nil {
		return reflect.Value{}, err
	}
	rv := reflect.ValueOf(x)
	if !rv.CanConvert(t) || baseOf(t) != v.Type {
		return reflect.Value{}, fmt.Errorf("cannot use %s value as %s", v.Type, t)
	}
	return rv.Convert(t), nil
}

func parseFloat(text string) (float64, error) {
	if text == "nan" {
		return math.NaN(), nil
	}
	bits, err := strconv.ParseUint(text, 16, 64)
	return math.Float64frombits(bits), err
}

func (v value) String() string {
	switch v.Type {
	case "float":
		f, err := parseFloat(v.Text)
		if err != nil {
			return "float " + v.Text
		}
		return "float " + strconv.FormatFloat(f, 'g', -1, 64)
	case "string":
		return "string " + strconv.Quote(v.Text)
	}
	return v.Type + " " + v.Text
}

// outcome is what one call produced. Kind is "value", "none" (no result),
// "panic" (Go panic or $.Panic), or "error", which only JavaScript produces
// and which never equals a Go outcome.
// Text is the text form of a value result: rx.Format in Go, $.text in
// JavaScript.
type outcome struct {
	Kind    string  `json:"kind"`
	Value   value   `json:"value,omitzero"`
	Text    string  `json:"text,omitzero"`
	Message string  `json:"message,omitzero"`
	Signals []value `json:"signals"`
	// Navigations are the navigation calls of a handler, in order, which
	// only the JavaScript driver records (nav_test.go).
	Navigations []string `json:"navigations,omitzero"`
}

func (o outcome) equal(p outcome) bool {
	return o.Kind != "error" && o.Kind == p.Kind && o.Value == p.Value && o.Text == p.Text &&
		o.Message == p.Message && slices.Equal(o.Signals, p.Signals)
}

func (o outcome) String() string {
	var b strings.Builder
	switch o.Kind {
	case "value":
		fmt.Fprintf(&b, "%v, text %q", o.Value, o.Text)
	case "none":
		b.WriteString("no result")
	case "panic":
		fmt.Fprintf(&b, "panic %q", o.Message)
	case "error":
		fmt.Fprintf(&b, "JavaScript exception %q", o.Message)
	default:
		fmt.Fprintf(&b, "unknown outcome kind %q", o.Kind)
	}
	if len(o.Signals) > 0 {
		fmt.Fprintf(&b, ", signals %v", o.Signals)
	}
	if len(o.Navigations) > 0 {
		fmt.Fprintf(&b, ", navigations %q", o.Navigations)
	}
	return b.String()
}
