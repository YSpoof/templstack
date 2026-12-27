package render

import (
	"errors"
	"mime/multipart"
	"testing"
)

// argNote is a named string type: text as any string.
type argNote string

// argFilter is a struct with an optional text.
type argFilter struct{ Note *string }

// argUpload is a struct with fields that never travel (leftOut).
type argUpload struct {
	Title  string
	Avatar *multipart.FileHeader
	Photos []*multipart.FileHeader
	Cover  StoredFile
	Covers []StoredFile
}

// Text that is not UTF-8 is no argument wherever the vocabulary holds
// text: behind an optional value too, alone, as a struct's field and in a
// row, and in a named string type. Encoded, it would be U+FFFD: two
// arguments would share one key of the render's memo, the second read would
// show the first's result, and the table would name another argument than
// the function ran with. The endpoint refuses such text.
func TestEncodeArgsOptionalTextNotUTF8(t *testing.T) {
	a, b := "\xff", "\xfe"
	for name, arg := range map[string]any{
		"an optional string":             &a,
		"an optional string, a field":    argFilter{Note: &a},
		"an optional string, in a row":   []argFilter{{Note: &a}},
		"an optional string, in a slice": []*string{nil, &a},
		"a named string":                 argNote(a),
		"a named string, in a slice":     []argNote{"ok", argNote(a)},
	} {
		if _, err := EncodeArgs([]any{arg}); !errors.Is(err, ErrNotUTF8) {
			t.Errorf("%s that is not UTF-8: error %v, want ErrNotUTF8", name, err)
		}
	}
	// What the gap costs: two arguments, one key.
	ka, _ := EncodeArgs([]any{&a})
	kb, _ := EncodeArgs([]any{&b})
	if ka != nil && string(ka) == string(kb) {
		t.Errorf("the arguments %q and %q share the key %s", a, b, ka)
	}
	// Optional text that is UTF-8, and none, are arguments.
	ok := "é"
	var none *string
	got, err := EncodeArgs([]any{&ok, none, argFilter{Note: &ok}, argFilter{}, []*string{nil, &ok}})
	if want := `["é",null,{"Note":"é"},{"Note":null},[null,"é"]]`; err != nil || string(got) != want {
		t.Errorf("optional texts: %s %v, want %s", got, err, want)
	}
}

// A field that never travels (leftOut) is no part of the arguments: its
// text, a file's name as the visitor sent it, is not read, and neither is a
// file's content.
func TestEncodeArgsLeavesOutWhatNeverTravels(t *testing.T) {
	file := &multipart.FileHeader{Filename: "a\xff.png"}
	stored := StoredFile{Ref: "r\xff", Name: "n\xff", Type: "t\xff"}
	got, err := EncodeArgs([]any{argUpload{Title: "t", Avatar: file, Photos: []*multipart.FileHeader{file}, Cover: stored, Covers: []StoredFile{stored}}})
	if want := `[{"Title":"t"}]`; err != nil || string(got) != want {
		t.Errorf("EncodeArgs: %s %v, want %s", got, err, want)
	}
	if _, err := EncodeArgs([]any{argUpload{Title: "t\xff", Avatar: file}}); !errors.Is(err, ErrNotUTF8) {
		t.Errorf("a title that is not UTF-8 beside a file: %v, want ErrNotUTF8", err)
	}
}
