package render

import (
	"errors"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
)

type rowKind string

type rowItem struct {
	Key         int
	Description string
	Quantity    int
	Price       float64
	Urgent      bool
	Kind        rowKind // a named scalar
}

type rowsInput struct {
	Customer struct{ Name string }
	Items    []rowItem
	Tags     []string
	Order    struct{ Items []rowItem }
}

// decodeRows decodes a URL-encoded body into a rowsInput.
func decodeRows(t *testing.T, body string) (rowsInput, map[string]Problem, error) {
	t.Helper()
	typ := reflect.TypeFor[rowsInput]()
	fields, err := FormFields(typ)
	if err != nil {
		t.Fatal(err)
	}
	out, err := DecodeForm(strings.NewReader(body), typ, fields)
	if err != nil {
		return rowsInput{}, nil, err
	}
	return out.Input.Interface().(rowsInput), out.Problems, nil
}

// Scenarios "Row names", "Placeholder in a name", and names a body may
// send that must never reach a row slice: each is a 400 (an error, not too
// large), and LookupField finds none of them.
func TestRowNamesRefused(t *testing.T) {
	fields, err := FormFields(reflect.TypeFor[rowsInput]())
	if err != nil {
		t.Fatal(err)
	}
	// Two honest rows first, so the bound on the pairs is not what refuses.
	const rows = "Items.0.Key=1&Items.1.Key=2&Items.2.Key=3&"
	for _, name := range []string{
		"Items.%23.Price",  // Items.#.Price
		"Items.-1.Price",   // a sign
		"Items.01.Price",   // a leading zero
		"Items.1000.Price", // over the row limit
		"Items.99999999999999999999.Price",
		"Items..Price",
		"Items.0",            // a row
		"Items",              // the row field
		"Items.Price",        // a row's field without its index
		"Items.0.Price.X",    // a path inside a scalar
		"Items.0.1.Price",    // two indexes
		"Items.0.Prize",      // no field of the row
		"Customer.0.Name",    // an index after a struct
		"Tags.0",             // an index after a scalar slice
		"Tags.0.X",           // a slice of scalars is no row field
		"0.Items.Price",      // an index first
		"Items.+1.Price",     // a sign
		"Items.0x1.Price",    // hexadecimal
		"Items.%20%31.Price", // a space before the digit
		"Order.Items.0.Description.0.X",
		strings.Repeat("A", 300),
		"Items.0." + strings.Repeat("P", 300),
	} {
		_, _, err := decodeRows(t, rows+name+"=1")
		if err == nil || errors.Is(err, ErrFormTooLarge) {
			t.Errorf("%.60s: %v, want a 400", name, err)
		}
	}
	for _, name := range []string{"Items.#.Price", "Items", "Items.0", "Items.Price", "Items.0.Price.X", "Customer.0.Name", "Items.1000.Price", "Items.01.Price", "Items.-1.Price", "Items..Price"} {
		if f, row, ok := LookupField(fields, name); ok {
			t.Errorf("LookupField(%q) = %+v, %d, true", name, f, row)
		}
	}
}

func TestLookupField(t *testing.T) {
	fields, _ := FormFields(reflect.TypeFor[rowsInput]())
	for _, test := range []struct {
		name string
		row  int
		kind reflect.Kind
	}{
		{"Customer.Name", -1, reflect.String},
		{"Tags", -1, reflect.Slice},
		{"Items.0.Description", 0, reflect.String},
		{"Items.999.Price", 999, reflect.Float64},
		{"Items.12.Urgent", 12, reflect.Bool},
		{"Items.3.Kind", 3, reflect.String},
		{"Order.Items.7.Quantity", 7, reflect.Int},
	} {
		f, row, ok := LookupField(fields, test.name)
		if !ok || row != test.row || f.kind != test.kind {
			t.Errorf("LookupField(%q) = %+v, %d, %v", test.name, f, row, ok)
		}
	}
}

// Scenarios "Refused field type", "Form with rows" (Declaring a form),
// "Rows in a row", "File in a row", "Name too long from some row on", and
// the depth of a row's struct.
func TestRowFields(t *testing.T) {
	type d8 struct {
		A struct {
			B struct {
				C struct {
					D struct {
						E struct {
							F struct{ Items []struct{ X string } }
						}
					}
				}
			}
		}
	}
	type d9 struct{ Z d8 }
	// named returns a type whose row has one string field, name.
	named := func(name string) reflect.Type {
		row := reflect.StructOf([]reflect.StructField{{Name: name, Type: reflect.TypeFor[string]()}})
		return reflect.StructOf([]reflect.StructField{{Name: "Items", Type: reflect.SliceOf(row)}})
	}
	for _, test := range []struct {
		typ  reflect.Type
		want string // "" for accepted
	}{
		{reflect.TypeFor[rowsInput](), ""},
		{reflect.TypeFor[struct {
			Items []struct {
				Key         int
				Description string
				Quantity    int
				Price       float64
			}
		}](), ""},
		{reflect.TypeFor[d8](), ""},
		{reflect.TypeFor[d9](), "Z.A.B.C.D.E.F.Items nests structs deeper than 8"},
		{reflect.TypeFor[struct {
			Items []struct{ Parts []struct{ Name string } }
		}](), "field Items.Parts has type []struct"},
		{reflect.TypeFor[struct {
			Items []struct{ Photo *multipart.FileHeader }
		}](), "field Items.Photo has type *multipart.FileHeader"},
		{reflect.TypeFor[struct {
			Items []struct{ Photos []*multipart.FileHeader }
		}](), "field Items.Photos has type"},
		{reflect.TypeFor[struct {
			Items []struct{ At struct{ X int } }
		}](), "field Items.At has type struct"},
		{reflect.TypeFor[struct{ Items []struct{ Tags []string } }](), "field Items.Tags has type []string"},
		{reflect.TypeFor[struct{ Items []struct{ Note *string } }](), "field Items.Note has type *string: a row's field is a string, int, float64 or bool, a pointer to an int, float64 or bool"},
		{reflect.TypeFor[struct {
			Items []struct {
				Pick  *bool
				Count *int
				Price *float64
			}
		}](), ""},
		{reflect.TypeFor[struct{ Items []struct{} }](), "field Items is a slice of a struct without fields"},
		{reflect.TypeFor[struct{ Items []multipart.FileHeader }](), "a file field is a *multipart.FileHeader"},
		{reflect.TypeFor[struct {
			Items []struct {
				X string `json:"x"`
			}
		}](), "field Items.X has a tag"},
		{reflect.TypeFor[struct{ Items []struct{ x string } }](), "field Items.x is not exported"},
		{reflect.TypeFor[struct{ Items []*rowItem }](), "field Items is a slice of *render.rowItem: a slice field holds string, int or float64 values, *multipart.FileHeader files, ui.StoredFile files, or rows (structs of scalars)"},
		{reflect.TypeFor[struct{ N int32 }](), "field N has type int32: a field is a string, int, float64, bool, a pointer to an int, float64 or bool, a slice of string, int or float64, a *multipart.FileHeader, a ui.StoredFile, a slice of either, a slice of structs (rows), or a struct of these; use int and convert at the boundary, as int(id)"},
		{reflect.TypeFor[struct{ N int64 }](), "field N has type int64: a field is a string, int, float64, bool, a pointer to an int, float64 or bool, a slice of string, int or float64, a *multipart.FileHeader, a ui.StoredFile, a slice of either, a slice of structs (rows), or a struct of these; use int and convert at the boundary, as int(id)"},
		{reflect.TypeFor[struct{ N uint64 }](), "field N has type uint64: a field is a string, int, float64, bool, a pointer to an int, float64 or bool, a slice of string, int or float64, a *multipart.FileHeader, a ui.StoredFile, a slice of either, a slice of structs (rows), or a struct of these; use int and convert at the boundary, as int(id)"},
		{reflect.TypeFor[struct{ N float32 }](), "or a struct of these; use float64"},
		{reflect.TypeFor[struct{ Ns []uint64 }](), "field Ns is a slice of uint64: a slice field holds string, int or float64 values, *multipart.FileHeader files, ui.StoredFile files, or rows (structs of scalars); use int and convert at the boundary, as int(id)"},
		{reflect.TypeFor[struct{ Items []struct{ N int64 } }](), "a row holds no struct, slice or file; use int and convert at the boundary, as int(id)"},
		// 5 + 3 + 248 = 256 bytes in row 0, 258 in row 999.
		{named("P" + strings.Repeat("a", 247)), "field Items.Paaaa"},
		{named("P" + strings.Repeat("a", 245)), ""},
		// A leaf without rows is refused over 256 bytes too: it could never
		// be sent.
		{reflect.StructOf([]reflect.StructField{{Name: "L" + strings.Repeat("a", 256), Type: reflect.TypeFor[string]()}}), "is named in 257 bytes"},
		{reflect.StructOf([]reflect.StructField{{Name: "L" + strings.Repeat("a", 255), Type: reflect.TypeFor[string]()}}), ""},
	} {
		_, err := FormFields(test.typ)
		switch {
		case test.want == "" && err != nil:
			t.Errorf("%.80s: %v", test.typ, err)
		case test.want != "" && (err == nil || !strings.Contains(err.Error(), test.want)):
			t.Errorf("%.80s: %v, want %q", test.typ, err, test.want)
		}
	}
	fields, _ := FormFields(reflect.TypeFor[d8]())
	if _, _, ok := LookupField(fields, "A.B.C.D.E.F.Items.0.X"); !ok {
		t.Error("the leaf at depth 8 is not found")
	}
}

// The field tables of the types without rows are as before: leaves only,
// none of a row.
func TestFieldTablesWithoutRows(t *testing.T) {
	for typ, want := range map[reflect.Type][]string{
		reflect.TypeFor[formInput]():   {"Address.City", "Address.Geo.Lat", "Age", "Counts", "Name", "Score", "Tags", "Terms", "Weights"},
		reflect.TypeFor[uploadInput](): {"Album.Cover", "Avatar", "Photos", "Tags", "Title", "Year"},
	} {
		fields, err := FormFields(typ)
		if err != nil {
			t.Fatal(err)
		}
		if got := slices.Sorted(maps.Keys(fields)); !slices.Equal(got, want) {
			t.Errorf("%s: %v, want %v", typ, got, want)
		}
		for path, f := range fields {
			if f.leaves != nil || f.rows != "" {
				t.Errorf("%s: %s is of a row", typ, path)
			}
		}
	}
}

// Scenarios of "Decoding of rows", "Rows" (Fields map to the input
// struct) and "Rows in a nested struct".
func TestDecodeRows(t *testing.T) {
	type rows = []rowItem
	for _, test := range []struct {
		body  string
		items rows
		order rows
		errs  map[string]Problem
	}{
		{"", rows{}, rows{}, nil},
		{"Tags=a", rows{}, rows{}, nil},
		{"Items.0.Description=Pump&Items.0.Quantity=2&Items.1.Description=Hose", rows{{Description: "Pump", Quantity: 2}, {Description: "Hose"}}, rows{}, nil},
		{"Items.0.Description=Pump&Items.0.Urgent=on&Items.1.Description=Hose", rows{{Description: "Pump", Urgent: true}, {Description: "Hose"}}, rows{}, nil},
		{"Items.0.Description=Hose&Items.0.Quantity=abc", rows{{Description: "Hose"}}, rows{}, map[string]Problem{"Items.0.Quantity": NotWholeNumber}},
		{"Items.1.Price=x&Items.0.Price=1.5", rows{{Price: 1.5}, {}}, rows{}, map[string]Problem{"Items.1.Price": NotNumber}},
		{"Items.0.Urgent=yes", rows{{}}, rows{}, map[string]Problem{"Items.0.Urgent": NotYesNo}},
		{"Items.0.Kind=part", rows{{Kind: "part"}}, rows{}, nil},
		{"Order.Items.0.Description=Pump", rows{}, rows{{Description: "Pump"}}, nil},
		// %30 is 0 once the body is decoded.
		{"Items.%30.Description=Pump", rows{{Description: "Pump"}}, rows{}, nil},
		// Two row fields count their rows apart.
		{"Items.0.Key=1&Items.1.Key=2&Order.Items.0.Key=7", rows{{Key: 1}, {Key: 2}}, rows{{Key: 7}}, nil},
	} {
		got, errs, err := decodeRows(t, test.body)
		if err != nil {
			t.Errorf("%q: %v", test.body, err)
			continue
		}
		if got.Items == nil || got.Order.Items == nil || !reflect.DeepEqual(got.Items, test.items) || !reflect.DeepEqual(got.Order.Items, test.order) {
			t.Errorf("%q: %+v, %+v, want %+v, %+v", test.body, got.Items, got.Order.Items, test.items, test.order)
		}
		if test.errs == nil {
			test.errs = map[string]Problem{}
		}
		if !reflect.DeepEqual(errs, test.errs) {
			t.Errorf("%q: errors %v, want %v", test.body, errs, test.errs)
		}
	}
}

// Bodies that are refused for their rows. The names a row may not have
// (a leading zero, an index too high, a row field without its index or
// alone, an index after a struct, a placeholder) are in TestRowNamesRefused,
// after honest rows, so that the gap rule is not what refuses them.
func TestDecodeRowsRefused(t *testing.T) {
	for _, body := range []string{
		"Items.999.Description=Pump",            // a gap: rows 0 to 998 not sent
		"Items.1.Key=2",                         // a gap: row 0 not sent
		"Items.0.Key=1&Items.2.Key=3",           // a gap in the middle
		"Items.0.Key=1&Order.Items.1.Key=2",     // a gap in the second row field
		"Items.%D9%A0.Key=1",                    // an Arabic-Indic digit zero
		"Items.%EF%BC%90.Key=1",                 // a fullwidth digit zero
		"Items.0.Quantity=1&Items.0.Quantity=2", // a field of a row given twice
		"Items.0.Description=%ff",               // not UTF-8
	} {
		if _, _, err := decodeRows(t, body); err == nil || errors.Is(err, ErrFormTooLarge) {
			t.Errorf("%q: %v, want a 400", body, err)
		}
	}
}

// The gap rule (rowCount) in one place: the indexes of a row field run
// from 0 without a break; the rows are the distinct indexes sent.
func TestRowCount(t *testing.T) {
	set := func(indexes ...int) map[int]bool {
		out := map[int]bool{}
		for _, i := range indexes {
			out[i] = true
		}
		return out
	}
	for _, test := range []struct {
		indexes map[int]bool
		want    int // -1 for a refusal
	}{
		{set(0), 1},
		{set(0, 1, 2), 3},
		{set(2, 0, 1), 3},
		{set(0, 2), -1}, // a gap
		{set(1), -1},    // row 0 missing
		{set(999), -1},
		{set(0, 5), -1},
	} {
		n, err := rowCount(test.indexes)
		if test.want < 0 && err == nil || test.want >= 0 && (err != nil || n != test.want) {
			t.Errorf("rowCount(%v) = %d, %v, want %d", slices.Sorted(maps.Keys(test.indexes)), n, err, test.want)
		}
	}
}

type rowsUpload struct {
	Avatar *multipart.FileHeader
	Items  []rowItem
}

// Rows in a multipart submission: its text parts name rows beside a file
// field, by the same rules.
func TestDecodeMultipartRows(t *testing.T) {
	typ := reflect.TypeFor[rowsUpload]()
	fields, err := FormFields(typ)
	if err != nil {
		t.Fatal(err)
	}
	decode := func(parts ...part) (rowsUpload, map[string]Problem, error) {
		body, boundary := multipartBody(t, parts...)
		out, cleanup, err := DecodeMultipart(http.MaxBytesReader(nil, io.NopCloser(body), FormUploadBytes), boundary, typ, fields)
		if err != nil {
			return rowsUpload{}, nil, err
		}
		t.Cleanup(cleanup)
		return out.Input.Interface().(rowsUpload), out.Problems, nil
	}
	got, errs, err := decode(text("Items.0.Description", "Pump"), text("Items.0.Quantity", "abc"), text("Items.1.Key", "2"), file("Avatar", "me.png", 3))
	if err != nil || len(got.Items) != 2 || got.Items[0].Description != "Pump" || got.Items[1].Key != 2 || got.Avatar == nil || errs["Items.0.Quantity"] != NotWholeNumber {
		t.Errorf("rows beside a file: %+v %v %v", got, errs, err)
	}
	for _, parts := range [][]part{
		{text("Items.1.Key", "2"), file("Avatar", "me.png", 3)}, // a gap
		{text("Items.01.Key", "1")},
		{text("Items.%23.Key", "1")},
		{text("Items.0.Key", "1"), text("Items.0.Key", "2")},
		{file("Items.0.Description", "a.txt", 3)},
		{file("Items.0", "a.txt", 3)},
	} {
		if _, _, err := decode(parts...); err == nil || tooLarge(err) {
			t.Errorf("%v: %v, want a 400", parts, err)
		}
	}
}
