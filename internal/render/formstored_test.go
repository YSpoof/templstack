package render

import (
	"mime/multipart"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Stored file fields (direct-uploads): a leaf of one file or a slice of
// them, never rows, kept raw by the decoding for package ui to open.

type storedInput struct {
	Title string
	Cover StoredFile
	Files []StoredFile
	Album struct{ Back StoredFile }
}

// Requirement "Stored file fields".
func TestStoredFields(t *testing.T) {
	fields, err := FormFields(reflect.TypeFor[storedInput]())
	if err != nil {
		t.Fatal(err)
	}
	if got, want := StoredFields(fields), []string{"Album.Back", "Cover", "Files"}; !slices.Equal(got, want) {
		t.Errorf("StoredFields %q, want %q", got, want)
	}
	if HasFiles(fields) {
		t.Error("a form of stored fields is multipart")
	}
	if len(fields) != 4 {
		t.Errorf("%d fields, want 4: a stored file is a leaf, a slice of them no rows", len(fields))
	}
	for _, path := range []string{"Cover.Ref", "Files.0.Ref", "Files.Ref"} {
		if _, _, ok := LookupField(fields, path); ok {
			t.Errorf("%s is a field", path)
		}
	}
	plain, _ := FormFields(reflect.TypeFor[struct{ Avatar *multipart.FileHeader }]())
	if StoredFields(plain) != nil {
		t.Error("a file field is a stored field")
	}
	// Scenario "Stored file in a row": a row holds no struct.
	_, err = FormFields(reflect.TypeFor[struct{ Items []struct{ Cover StoredFile } }]())
	if err == nil || !strings.Contains(err.Error(), "a row holds no struct") {
		t.Errorf("stored file in a row: %v", err)
	}
	_, err = FormFields(reflect.TypeFor[struct{ F *StoredFile }]())
	if err == nil || !strings.Contains(err.Error(), "ui.StoredFile") {
		t.Errorf("pointer to a stored file: %v", err)
	}
}

// The values of a stored field stay raw, empty ones dropped; the field
// stays zero, a slice empty; the "given twice" rule holds.
func TestDecodeStored(t *testing.T) {
	fields, _ := FormFields(reflect.TypeFor[storedInput]())
	values, err := decodePairs(url.Values{"Title": {"x"}, "Cover": {"ts1.a"}, "Files": {"ts1.b", "", "ts1.c"}, "Album.Back": {""}}, reflect.TypeFor[storedInput](), fields)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{"Cover": {"ts1.a"}, "Files": {"ts1.b", "ts1.c"}}
	if !reflect.DeepEqual(values.Stored, want) {
		t.Errorf("Stored %v, want %v", values.Stored, want)
	}
	in := values.Input.Interface().(storedInput)
	if in.Cover != (StoredFile{}) || in.Files == nil || len(in.Files) != 0 {
		t.Errorf("input %+v: the stored fields are set before they are opened", in)
	}
	if _, err := decodePairs(url.Values{"Cover": {"a", "b"}}, reflect.TypeFor[storedInput](), fields); err == nil {
		t.Error("one stored file given twice is decoded")
	}
	empty, _ := decodePairs(url.Values{}, reflect.TypeFor[storedInput](), fields)
	if len(empty.Stored) != 0 {
		t.Errorf("Stored %v without values", empty.Stored)
	}

	SetStored(values.Input, fields, "Files", []StoredFile{{Ref: "b"}, {Ref: "c"}})
	SetStored(values.Input, fields, "Cover", []StoredFile{{Ref: "a", Name: "a.png", Type: "image/png", Size: 3}})
	in = values.Input.Interface().(storedInput)
	if in.Cover.Ref != "a" || in.Cover.Size != 3 || len(in.Files) != 2 || in.Files[1].Ref != "c" {
		t.Errorf("after SetStored: %+v", in)
	}
	SetStored(values.Input, fields, "Files", nil)
	SetStored(values.Input, fields, "Cover", nil)
	in = values.Input.Interface().(storedInput)
	if in.Cover != (StoredFile{}) || in.Files == nil || len(in.Files) != 0 {
		t.Errorf("cleared: %+v", in)
	}
}
