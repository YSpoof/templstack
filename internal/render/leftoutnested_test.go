package render

import (
	"mime/multipart"
	"reflect"
	"testing"

	"encoding/json/jsontext"
)

// leftOutDeep is a value with a file field two levels down and one in the
// elements of a slice of structs.
type leftOutDeep struct {
	Name  string
	Outer struct {
		Inner struct {
			Label string
			Photo *multipart.FileHeader
			Back  StoredFile
		}
	}
	Rows []struct {
		Note  string
		Files []*multipart.FileHeader
		Cover StoredFile
	}
}

// A file or stored file field nested two levels deep, and in the elements
// of a slice of structs, leaves the descriptor and the encoding as the
// top level's does; decoding gives the value back without them and refuses
// one that is sent, with the path of the field in the error.
func TestLeftOutNestedFieldsDoNotTravel(t *testing.T) {
	typ := reflect.TypeFor[leftOutDeep]()
	d, err := Descriptor(typ)
	if want := "{Name:t,Outer:{Inner:{Label:t}},Rows:[{Note:t}]}"; err != nil || d != want {
		t.Fatalf("descriptor %q, %v; want %q", d, err, want)
	}
	in := leftOutDeep{Name: "n"}
	in.Outer.Inner.Label = "l"
	in.Outer.Inner.Photo = &multipart.FileHeader{Filename: "a.png"}
	in.Outer.Inner.Back = StoredFile{Ref: "r"}
	in.Rows = []struct {
		Note  string
		Files []*multipart.FileHeader
		Cover StoredFile
	}{
		{Note: "one", Files: []*multipart.FileHeader{{Filename: "p.png"}}, Cover: StoredFile{Ref: "r1"}},
		{Note: "two"},
	}
	got, err := EncodeValue(reflect.ValueOf(in))
	if want := `{"Name":"n","Outer":{"Inner":{"Label":"l"}},"Rows":[{"Note":"one"},{"Note":"two"}]}`; err != nil || string(got) != want {
		t.Fatalf("encoded %s, %v; want %s", got, err, want)
	}
	back, err := DecodeValue(got, typ)
	if err != nil {
		t.Fatal(err)
	}
	var want leftOutDeep
	want.Name = "n"
	want.Outer.Inner.Label = "l"
	want.Rows = make([]struct {
		Note  string
		Files []*multipart.FileHeader
		Cover StoredFile
	}, 2)
	want.Rows[0].Note, want.Rows[1].Note = "one", "two"
	if !reflect.DeepEqual(back.Interface(), want) {
		t.Errorf("decoded %+v, want %+v", back, want)
	}
	for _, k := range []struct{ name, value, err string }{
		{"a file two levels down", `{"Name":"n","Outer":{"Inner":{"Label":"l","Photo":{}}},"Rows":[]}`, `field Outer: field Inner: unknown field "Photo"`},
		{"a stored file two levels down", `{"Name":"n","Outer":{"Inner":{"Label":"l","Back":{}}},"Rows":[]}`, `field Outer: field Inner: unknown field "Back"`},
		{"a file in a row", `{"Name":"n","Outer":{"Inner":{"Label":"l"}},"Rows":[{"Note":"x","Files":[]}]}`, `field Rows: element 0: unknown field "Files"`},
		{"a stored file in the second row", `{"Name":"n","Outer":{"Inner":{"Label":"l"}},"Rows":[{"Note":"x"},{"Note":"y","Cover":{}}]}`, `field Rows: element 1: unknown field "Cover"`},
	} {
		if _, err := DecodeValue(jsontext.Value(k.value), typ); err == nil || err.Error() != k.err {
			t.Errorf("%s: %v, want %q", k.name, err, k.err)
		}
	}
}
