package render

import (
	"mime/multipart"
	"reflect"
	"testing"

	"encoding/json/jsontext"
)

// leftOutInput is a form's input with every kind of field that never
// travels beside a text field and a sensitive one.
type leftOutInput struct {
	Title  string
	Secret string
	Avatar *multipart.FileHeader
	Photos []*multipart.FileHeader
	Cover  StoredFile
	Files  []StoredFile
	Album  struct{ Back StoredFile }
}

// A struct travels without its file and stored file fields, at any depth:
// the descriptor and the encoding leave them out (an input with them was an
// error), Shown zeroes the sensitive field, and decoding gives them back
// zero and refuses one that is sent.
func TestLeftOutFieldsDoNotTravel(t *testing.T) {
	typ := reflect.TypeFor[leftOutInput]()
	d, err := Descriptor(typ)
	if want := "{Title:t,Secret:t,Album:{}}"; err != nil || d != want {
		t.Fatalf("descriptor %q, %v; want %q", d, err, want)
	}
	fields, err := FormFields(typ)
	if err == nil {
		err = SetSensitive(fields, []string{"Secret"})
	}
	if err != nil {
		t.Fatal(err)
	}
	in := leftOutInput{Title: "t", Secret: "hunter2", Avatar: &multipart.FileHeader{Filename: "a.png"},
		Photos: []*multipart.FileHeader{{Filename: "p.png"}}, Cover: StoredFile{Ref: "r", Name: "c.png", Size: 3},
		Files: []StoredFile{{Ref: "r2"}}}
	in.Album.Back = StoredFile{Ref: "r3"}
	got, err := EncodeValue(Shown(reflect.ValueOf(in), fields))
	if want := `{"Title":"t","Secret":"","Album":{}}`; err != nil || string(got) != want {
		t.Fatalf("encoded %s, %v; want %s", got, err, want)
	}
	back, err := DecodeValue(jsontext.Value(`{"Title":"t","Secret":"","Album":{}}`), typ)
	if err != nil || !reflect.DeepEqual(back.Interface(), leftOutInput{Title: "t"}) {
		t.Errorf("decoded %+v, %v", back, err)
	}
	if _, err := DecodeValue(jsontext.Value(`{"Title":"t","Secret":"","Album":{},"Cover":{}}`), typ); err == nil || err.Error() != `unknown field "Cover"` {
		t.Errorf("a stored file field sent: %v", err)
	}
}
