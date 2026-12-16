package render

import (
	"maps"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

type fieldInput struct {
	Name    string
	Age     int
	Price   float64
	Terms   bool
	Plan    string
	Tags    []string
	Codes   []int
	Address struct{ City string }
	Items   []struct{ Qty int }
}

// shownOutcome returns the outcome of a failed submission of fieldInput
// whose input is in.
func shownOutcome(t *testing.T, in fieldInput) *FormOutcome {
	t.Helper()
	fields, err := FormFields(reflect.TypeFor[fieldInput]())
	if err != nil {
		t.Fatal(err)
	}
	withSpec(t, fields)
	return &FormOutcome{Name: "f", Input: reflect.ValueOf(in), Errors: map[string]string{}}
}

// withSpec makes fields the fields of every form for the rest of the test,
// as package ui does for its forms.
func withSpec(t *testing.T, fields map[string]FormField) {
	old := FormSpec
	FormSpec = func(string) (map[string]FormField, []string) { return fields, SensitiveFields(fields) }
	t.Cleanup(func() { FormSpec = old })
}

// submitted returns the outcome of a failed submission of fieldInput that
// sent values, decoded as the server decodes it, and sets fields' sensitive
// marks for paths.
func submitted(t *testing.T, values url.Values, sensitive ...string) *FormOutcome {
	t.Helper()
	fields, err := FormFields(reflect.TypeFor[fieldInput]())
	if err != nil {
		t.Fatal(err)
	}
	if len(sensitive) > 0 {
		if err := SetSensitive(fields, sensitive); err != nil {
			t.Fatal(err)
		}
	}
	withSpec(t, fields)
	decoded, err := decodePairs(values, reflect.TypeFor[fieldInput](), fields)
	if err != nil {
		t.Fatal(err)
	}
	return &FormOutcome{Name: "f", Input: Shown(decoded.Input, fields), Texts: decoded.Texts, Errors: decoded.Errors}
}

// A field shows the text that was sent, not the decoded value: a 0 typed,
// a number that did not parse, leading zeros.
func TestFieldTextSubmitted(t *testing.T) {
	o := submitted(t, url.Values{"Name": {"Ann"}, "Age": {"0"}, "Price": {"abc"}, "Plan": {"042"}, "Items.0.Qty": {"3"}, "Items.1.Qty": {""}, "Address.City": {"Lisbon"}}, "Address.City")
	for path, want := range map[string]string{
		"Name": "Ann", "Age": "0", "Price": "abc", "Plan": "042", "Items.0.Qty": "3",
		// Empty, not sent, a row not sent, no field, a sensitive field.
		"Items.1.Qty": "", "Terms": "", "Items.2.Qty": "", "Nope": "", "Address.City": "",
	} {
		if got := o.FieldText(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
	if o.Errors["Price"] != NotNumber {
		t.Errorf("errors: %v", o.Errors)
	}
}

// After ui.Again the input is the function's: the decoded rule.
func TestFieldTextOfAgain(t *testing.T) {
	in := fieldInput{Name: "Ann", Age: 42, Price: 1.5, Terms: true, Tags: []string{"a"}}
	in.Address.City = "Lisbon"
	in.Items = append(in.Items, struct{ Qty int }{3}, struct{ Qty int }{0})
	o := shownOutcome(t, in)
	for path, want := range map[string]string{
		"Name": "Ann", "Age": "42", "Price": "1.5", "Address.City": "Lisbon", "Items.0.Qty": "3",
		// The zero value, a bool, a slice, a row not sent, no field: nothing.
		"Plan": "", "Items.1.Qty": "", "Terms": "", "Tags": "", "Items.2.Qty": "", "Nope": "",
	} {
		if got := o.FieldText(path); got != want {
			t.Errorf("%s: %q, want %q", path, got, want)
		}
	}
}

// A checkbox or radio is checked when its name was sent with its own
// value's text: none chosen in a radio group over an int with an option
// "0", a bool checkbox whose value is "false" left unchecked, and two of a
// checkbox group of three.
func TestFieldCheckedSubmitted(t *testing.T) {
	o := submitted(t, url.Values{"Tags": {"a", "c"}, "Name": {"x"}})
	for _, test := range []struct {
		path, own string
		want      bool
	}{
		{"Age", "0", false},
		{"Terms", "false", false},
		{"Terms", "on", false},
		{"Tags", "a", true},
		{"Tags", "b", false},
		{"Tags", "c", true},
		{"Name", "x", true},
		{"Name", "y", false},
	} {
		if got := o.FieldChecked(test.path, test.own); got != test.want {
			t.Errorf("%s=%s: %v, want %v", test.path, test.own, got, test.want)
		}
	}
	if o := submitted(t, url.Values{"Terms": {"on"}, "Plan": {"pro"}}, "Plan"); !o.FieldChecked("Terms", "on") || o.FieldChecked("Plan", "pro") {
		t.Error("a sent checkbox, or a sensitive radio")
	}
}

// After ui.Again: the decoded rule, and a zero value checks nothing.
func TestFieldCheckedOfAgain(t *testing.T) {
	o := shownOutcome(t, fieldInput{Terms: true, Plan: "pro", Age: 42, Tags: []string{"a", "b"}, Codes: []int{7}})
	for _, test := range []struct {
		path, own string
		want      bool
	}{
		{"Terms", "on", true},
		{"Terms", "true", true},
		{"Terms", "false", false},
		{"Terms", "yes", false},
		{"Price", "0", false}, // the zero value
		{"Plan", "pro", true},
		{"Plan", "free", false},
		{"Age", "042", true}, // decoded as the server decodes it
		{"Age", "41", false},
		{"Age", "abc", false},
		{"Tags", "b", true},
		{"Tags", "c", false},
		{"Codes", "7", true},
		{"Nope", "on", false},
	} {
		if got := o.FieldChecked(test.path, test.own); got != test.want {
			t.Errorf("%s=%s: %v, want %v", test.path, test.own, got, test.want)
		}
	}
}

func TestFormErrorID(t *testing.T) {
	ids := map[string]bool{}
	for _, c := range [][3]string{
		{"a.b", "", "C"},
		{"a", "b", "C"},
		{"a.b", "", "C.D"},
		{"a", "x y", "Title"},
		{"a", "x+y", "Title"},
		{"a", "x:y", "Title"},
		{"a", "x", "y:Title"},
		{"a-b", "", "C"},
		{"a", "b-C", "C"},
		{"a", "é ", "Title"},
	} {
		id := FormErrorID(c[0], c[1], c[2])
		if ids[id] {
			t.Errorf("%q: %q given twice", c, id)
		}
		ids[id] = true
		if id == "" || strings.ContainsAny(id, " \t\n\f\r") {
			t.Errorf("%q: %q is no valid id", c, id)
		}
	}
	if FormErrorID("forms.signUp", "", "Address.City") != "ts:forms.signUp:Address.City" {
		t.Error(FormErrorID("forms.signUp", "", "Address.City"))
	}
}

func TestSetSensitive(t *testing.T) {
	fields, err := FormFields(reflect.TypeFor[fieldInput]())
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		paths []string
		want  string
	}{
		{[]string{"Nope"}, `"Nope" is no field`},
		{[]string{"Items"}, `"Items" is no field`},
		{[]string{"Items.Qty"}, `"Items.Qty" is no field`},
		{[]string{"Items.0.Qty"}, `"Items.0.Qty" is no field`},
		{[]string{"Name", "Name"}, `"Name" is given twice`},
		{nil, "names no field"},
	} {
		f := maps.Clone(fields)
		if err := SetSensitive(f, test.paths); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("%q: %v, want %q", test.paths, err, test.want)
		}
	}
	files, err := FormFields(reflect.TypeFor[uploadInput]())
	if err != nil {
		t.Fatal(err)
	}
	if err := SetSensitive(maps.Clone(files), []string{"Avatar"}); err == nil || !strings.Contains(err.Error(), `"Avatar" is a file field`) {
		t.Errorf("file field: %v", err)
	}
	if err := SetSensitive(fields, []string{"Name", "Age"}); err != nil {
		t.Fatal(err)
	}
	if got := SensitiveFields(fields); !reflect.DeepEqual(got, []string{"Age", "Name"}) {
		t.Errorf("SensitiveFields: %v", got)
	}
	in := fieldInput{Name: "secret", Age: 4, Plan: "pro"}
	shown := Shown(reflect.ValueOf(in), fields).Interface().(fieldInput)
	if shown.Name != "" || shown.Age != 0 || shown.Plan != "pro" || in.Name != "secret" {
		t.Errorf("Shown: %+v, the input %+v", shown, in)
	}
	withSpec(t, fields)
	o := &FormOutcome{Input: reflect.ValueOf(in)}
	if o.FieldText("Name") != "" || o.FieldChecked("Age", "4") {
		t.Error("a sensitive field is given back")
	}
}
