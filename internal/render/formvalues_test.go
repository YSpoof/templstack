package render

import (
	"errors"
	"mime/multipart"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

// sharedForms is browser/testdata/forms.json; the answers are read by
// ui/formshared_test.go and the browser's form tests.
type sharedForms struct {
	Limits struct {
		BodyBytes     int `json:"bodyBytes"`
		Pairs         int `json:"pairs"`
		NameBytes     int `json:"nameBytes"`
		FileNameBytes int `json:"fileNameBytes"`
		UploadBytes   int `json:"uploadBytes"`
		Rows          int `json:"rows"`
	} `json:"limits"`
	Multipart []sharedMultipart `json:"multipart"`
	ErrorKeys []sharedCase      `json:"errorKeys"`
	Entries   []struct {
		Typed string `json:"typed"`
		File  bool   `json:"file"`
		Sent  string `json:"sent"`
	} `json:"entries"`
	Answers []any `json:"answers"`
}

func TestSharedFormRules(t *testing.T) {
	var table sharedForms
	readShared(t, "forms.json", &table)
	if l := table.Limits; l.BodyBytes != FormBodyBytes || l.Pairs != FormPairs || l.NameBytes != FormNameBytes || l.FileNameBytes != FormFileNameBytes || l.UploadBytes != FormUploadBytes || l.Rows != FormRows {
		t.Errorf("limits %+v, want %d, %d, %d, %d, %d, %d", l, FormBodyBytes, FormPairs, FormNameBytes, FormFileNameBytes, FormUploadBytes, FormRows)
	}
	for _, c := range table.ErrorKeys {
		if got := c.Value == "" || ValidFieldPath(c.Value); got != c.Valid {
			t.Errorf("error key %q: valid %v, want %v", c.Value, got, c.Valid)
		}
	}
	// What the browser sends arrives as sent: CRLF line breaks kept.
	type note struct{ Note string }
	fields, _ := FormFields(reflect.TypeFor[note]())
	for _, e := range table.Entries {
		got, err := DecodeForm(strings.NewReader("Note="+url.QueryEscape(e.Sent)), reflect.TypeFor[note](), fields)
		if err != nil || got.Input.Interface().(note).Note != e.Sent {
			t.Errorf("entry %q: %v %v", e.Sent, got.Input, err)
		}
	}
}

type formCity string

type formInput struct {
	Name    string
	Age     int
	Score   float64
	Terms   bool
	Tags    []string
	Counts  []int
	Weights []float64
	Address struct {
		City formCity
		Geo  struct{ Lat float64 }
	}
}

func decodeInput(t *testing.T, body string) (formInput, map[string]Problem, error) {
	t.Helper()
	typ := reflect.TypeFor[formInput]()
	fields, err := FormFields(typ)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeForm(strings.NewReader(body), typ, fields)
	if err != nil {
		return formInput{}, nil, err
	}
	return out.Input.Interface().(formInput), out.Problems, nil
}

// problemTexts returns the English text of each problem, by field.
func problemTexts(problems map[string]Problem) map[string]string {
	texts := map[string]string{}
	for path, p := range problems {
		texts[path] = p.String()
	}
	return texts
}

func TestDecodeForm(t *testing.T) {
	empty := formInput{Tags: []string{}, Counts: []int{}, Weights: []float64{}}
	with := func(edit func(*formInput)) formInput {
		v := empty
		edit(&v)
		return v
	}
	for _, test := range []struct {
		body string
		want formInput
		errs map[string]Problem
	}{
		// Absent fields are zero; slices empty.
		{"", empty, nil},
		// Text as sent, + and escapes decoded.
		{"Name=Ann+Lee%21", with(func(v *formInput) { v.Name = "Ann Lee!" }), nil},
		{"Name=", empty, nil},
		// Numbers: leading zeros, spaces trimmed, empty is 0.
		{"Age=042", with(func(v *formInput) { v.Age = 42 }), nil},
		{"Age=+%2042+", with(func(v *formInput) { v.Age = 42 }), nil}, // "  42 ", trimmed
		{"Age=-7", with(func(v *formInput) { v.Age = -7 }), nil},
		{"Age=", empty, nil},
		{"Age=9223372036854775807", with(func(v *formInput) { v.Age = 9223372036854775807 }), nil},
		{"Score=1.5e3", with(func(v *formInput) { v.Score = 1500 }), nil},
		{"Score=.5", with(func(v *formInput) { v.Score = 0.5 }), nil},
		{"Score=-0", with(func(v *formInput) { v.Score = 0 }), nil},
		// Numbers that do not parse: field errors, the first one wins.
		{"Age=abc", empty, map[string]Problem{"Age": NotWholeNumber}},
		{"Age=4.5", empty, map[string]Problem{"Age": NotWholeNumber}},
		{"Age=%2B5", empty, map[string]Problem{"Age": NotWholeNumber}},
		{"Age=9223372036854775808", empty, map[string]Problem{"Age": NotWholeNumber}},
		{"Score=1e999", empty, map[string]Problem{"Score": NotNumber}},
		{"Score=NaN", empty, map[string]Problem{"Score": NotNumber}},
		{"Score=Infinity", empty, map[string]Problem{"Score": NotNumber}},
		{"Score=0x10", empty, map[string]Problem{"Score": NotNumber}},
		{"Score=1.", empty, map[string]Problem{"Score": NotNumber}},
		{"Counts=1&Counts=x&Counts=y", with(func(v *formInput) { v.Counts = []int{1, 0, 0} }), map[string]Problem{"Counts": NotWholeNumber}},
		// Checkboxes.
		{"Terms=on", with(func(v *formInput) { v.Terms = true }), nil},
		{"Terms=true", with(func(v *formInput) { v.Terms = true }), nil},
		{"Terms=false", empty, nil},
		// A checkbox's value that is none of the three: a field error,
		// never coerced.
		{"Terms=", empty, map[string]Problem{"Terms": NotYesNo}},
		{"Terms=1", empty, map[string]Problem{"Terms": NotYesNo}},
		{"Terms=maybe", empty, map[string]Problem{"Terms": NotYesNo}},
		{"Terms=On", empty, map[string]Problem{"Terms": NotYesNo}},
		// Repeated names, in order; nested and named types.
		{"Tags=a&Tags=b&Weights=0.5", with(func(v *formInput) { v.Tags = []string{"a", "b"}; v.Weights = []float64{0.5} }), nil},
		{"Address.City=Lisbon&Address.Geo.Lat=38.7", with(func(v *formInput) { v.Address.City = "Lisbon"; v.Address.Geo.Lat = 38.7 }), nil},
		// Empty pairs are skipped.
		{"Name=a&&", with(func(v *formInput) { v.Name = "a" }), nil},
	} {
		got, errs, err := decodeInput(t, test.body)
		if err != nil {
			t.Errorf("%q: %v", test.body, err)
			continue
		}
		if !reflect.DeepEqual(got, test.want) {
			t.Errorf("%q: %+v, want %+v", test.body, got, test.want)
		}
		if test.errs == nil {
			test.errs = map[string]Problem{}
		}
		if !reflect.DeepEqual(errs, test.errs) {
			t.Errorf("%q: errors %v, want %v", test.body, errs, test.errs)
		}
	}
}

func TestDecodeFormRefused(t *testing.T) {
	for _, test := range []struct {
		body    string
		tooLong bool
	}{
		{"Emial=a", false},
		{"Address=a", false}, // a struct is no field
		{"=a", false},
		{"Name=a&Name=b", false},
		{"Name=%ff", false},
		{"%ff=a", false},
		{"Name=%zz", false},
		{"Name=a;b", false},
		{strings.Repeat("N", 257) + "=a", false},
		{strings.Repeat("Name=a&", 1000) + "Age=1", true},
		{"Name=" + strings.Repeat("a", FormBodyBytes), true},
	} {
		_, _, err := decodeInput(t, test.body)
		if err == nil {
			t.Errorf("%.40q: no error", test.body)
			continue
		}
		if tooLarge := errors.Is(err, ErrFormTooLarge); tooLarge != test.tooLong {
			t.Errorf("%.40q: %v, too large %v, want %v", test.body, err, tooLarge, test.tooLong)
		}
	}
	// At the limits.
	if _, _, err := decodeInput(t, strings.Repeat("Tags=a&", 999)+"Tags=a"); err != nil {
		t.Errorf("1000 pairs: %v", err)
	}
	if _, _, err := decodeInput(t, "Name="+strings.Repeat("a", FormBodyBytes-5)); err != nil {
		t.Errorf("1 MiB: %v", err)
	}
}

func TestFormFields(t *testing.T) {
	type deep struct {
		A struct {
			B struct {
				C struct {
					D struct {
						E struct {
							F struct{ G struct{ H string } }
						}
					}
				}
			}
		}
	}
	type deeper struct{ X deep }
	type embedded struct{ formInput }
	for _, test := range []struct {
		typ  reflect.Type
		want string // "" for accepted
	}{
		{reflect.TypeFor[formInput](), ""},
		{reflect.TypeFor[deep](), ""},
		{reflect.TypeFor[deeper](), "deeper than 8"},
		{reflect.TypeFor[string](), "is not a struct"},
		{reflect.TypeFor[struct {
			Name string `json:"name"`
		}](), "field Name has a tag"},
		{reflect.TypeFor[struct{ name string }](), "field name is not exported"},
		{reflect.TypeFor[embedded](), "field formInput is embedded"},
		// Rows, and a type outside the list with the whole message: TestRowFields.
		{reflect.TypeFor[struct{ Flags []bool }](), "field Flags is a slice of bool"},
		{reflect.TypeFor[struct{ P *string }](), "field P has type *string: a field is a string, int, float64, bool, a pointer to an int, float64 or bool"},
		{reflect.TypeFor[struct{ P **bool }](), "field P has type **bool"},
		{reflect.TypeFor[struct{ P *struct{ X int } }](), "field P has type *struct"},
		{reflect.TypeFor[struct{ P *[]int }](), "field P has type *[]int"},
		{reflect.TypeFor[struct{ P []*int }](), "field P is a slice of *int"},
		{reflect.TypeFor[struct {
			Done  *bool
			Count *int
			Score *float64
		}](), ""},
		{reflect.TypeFor[struct{ Ñ string }](), "not named in ASCII"},
		// File fields (form-uploads): one file or a slice, also nested.
		{reflect.TypeFor[struct {
			Avatar *multipart.FileHeader
			Photos []*multipart.FileHeader
			Album  struct{ Cover *multipart.FileHeader }
		}](), ""},
		{reflect.TypeFor[struct{ F multipart.FileHeader }](), "field F has type multipart.FileHeader"},
		{reflect.TypeFor[struct{ F **multipart.FileHeader }](), "field F has type **multipart.FileHeader"},
		{reflect.TypeFor[struct{ F []byte }](), "field F is a slice of uint8"},
		{reflect.TypeFor[struct{ F [][]*multipart.FileHeader }](), "field F is a slice of []*multipart.FileHeader"},
	} {
		_, err := FormFields(test.typ)
		switch {
		case test.want == "" && err != nil:
			t.Errorf("%s: %v", test.typ, err)
		case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
			t.Errorf("%s: %v, want %q", test.typ, err, test.want)
		}
	}
	fields, _ := FormFields(reflect.TypeFor[formInput]())
	for path := range fields {
		if !ValidFieldPath(path) {
			t.Errorf("field path %q is not valid", path)
		}
	}
	if len(fields) != 9 {
		t.Errorf("%d fields, want 9", len(fields))
	}
	if HasFiles(fields) {
		t.Error("formInput has files")
	}
	files, _ := FormFields(reflect.TypeFor[uploadInput]())
	if !HasFiles(files) || len(files) != 6 {
		t.Errorf("uploadInput: HasFiles %v, %d fields", HasFiles(files), len(files))
	}
}

// A number that does not fit the field's size is a field error, not a
// wrapped value: an int is 64 bits here (a 32-bit build does not compile),
// so a narrower field shows the check.
func TestSetScalarOverflow(t *testing.T) {
	var small struct {
		N int8
		F float32
	}
	v := reflect.ValueOf(&small).Elem()
	errs := map[string]Problem{}
	if setScalar(v.Field(0), reflect.Int, "300", "N", errs); small.N != 0 || errs["N"] != NotWholeNumber {
		t.Errorf("int8 300: %d, %v", small.N, errs)
	}
	if setScalar(v.Field(1), reflect.Float64, "1e300", "F", errs); small.F != 0 || errs["F"] != NotNumber {
		t.Errorf("float32 1e300: %v, %v", small.F, errs)
	}
	if setScalar(v.Field(0), reflect.Int, "-128", "N", map[string]Problem{}); small.N != -128 {
		t.Errorf("int8 -128: %d", small.N)
	}
}

type formCount int

// pointerInput has a pointer field of each kind the decoder takes, a
// named one, and rows with one.
type pointerInput struct {
	Done  *bool
	Count *formCount
	Score *float64
	Items []struct {
		Key  int
		Pick *bool
	}
}

// Requirement "A choice that must be made": a pointer field is nil when
// its name is absent or sent empty (spaces trimmed for a number); any
// other text follows its element's rule, a bad one the element's field
// error, the field nil.
func TestDecodePointers(t *testing.T) {
	yes, no, three, zero, half := true, false, formCount(3), formCount(0), 0.5
	typ := reflect.TypeFor[pointerInput]()
	fields, err := FormFields(typ)
	if err != nil {
		t.Fatal(err)
	}
	type row = struct {
		Key  int
		Pick *bool
	}
	for _, test := range []struct {
		body string
		want pointerInput
		errs map[string]Problem
	}{
		{"", pointerInput{}, nil},
		{"Done=&Count=&Score=", pointerInput{}, nil},
		{"Count=+&Score=%09", pointerInput{}, nil},
		{"Done=true&Count=3&Score=0.5", pointerInput{Done: &yes, Count: &three, Score: &half}, nil},
		{"Done=on", pointerInput{Done: &yes}, nil},
		{"Done=false&Count=0", pointerInput{Done: &no, Count: &zero}, nil},
		{"Done=+", pointerInput{}, map[string]Problem{"Done": NotYesNo}},
		{"Done=maybe&Count=x&Score=NaN", pointerInput{}, map[string]Problem{"Done": NotYesNo, "Count": NotWholeNumber, "Score": NotNumber}},
		{"Items.0.Key=1&Items.1.Key=2&Items.1.Pick=false&Items.2.Key=3&Items.2.Pick=", pointerInput{Items: []row{{Key: 1}, {Key: 2, Pick: &no}, {Key: 3}}}, nil},
		{"Items.0.Pick=1", pointerInput{Items: []row{{}}}, map[string]Problem{"Items.0.Pick": NotYesNo}},
	} {
		out, err := DecodeForm(strings.NewReader(test.body), typ, fields)
		if err != nil {
			t.Errorf("%q: %v", test.body, err)
			continue
		}
		if test.want.Items == nil {
			test.want.Items = []row{}
		}
		if got := out.Input.Interface().(pointerInput); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%q: %+v, want %+v", test.body, got, test.want)
		}
		if test.errs == nil {
			test.errs = map[string]Problem{}
		}
		if !reflect.DeepEqual(out.Problems, test.errs) {
			t.Errorf("%q: errors %v, want %v", test.body, out.Problems, test.errs)
		}
	}
}
