package render

import (
	"bytes"
	"errors"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// sharedMultipart is a case of the multipart list of
// browser/testdata/forms.json: the parts sent, the server's answer and the
// runtime's reaction (ui/formupload_test.go, browser/test/form.upload.test.mjs).
type sharedMultipart struct {
	Case     string       `json:"case"`
	Parts    []sharedPart `json:"parts"`
	Status   int          `json:"status"`
	Reaction struct {
		Go     string            `json:"go"`
		Errors map[string]string `json:"errors"`
		Failed string            `json:"failed"`
	} `json:"reaction"`
}

// sharedPart is a part: a file when File is set ("" for an empty file
// input), else text, Value or Size bytes of x; Count times.
type sharedPart struct {
	Name  string  `json:"name"`
	Value string  `json:"value"`
	File  *string `json:"file"`
	Size  int     `json:"size"`
	Count int     `json:"count"`
}

type uploadInput struct {
	Title  string
	Year   int
	Tags   []string
	Avatar *multipart.FileHeader
	Photos []*multipart.FileHeader
	Album  struct{ Cover *multipart.FileHeader }
}

// part is one part of a test body: a file part when file is set.
type part struct {
	name, value string
	file        *string
	size        int
}

func text(name, value string) part { return part{name: name, value: value} }

func file(name, filename string, size int) part {
	return part{name: name, file: &filename, size: size}
}

// multipartBody returns a body of parts and its boundary.
func multipartBody(t *testing.T, parts ...part) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for _, p := range parts {
		var err error
		switch {
		case p.file != nil:
			var fw io.Writer
			if fw, err = w.CreateFormFile(p.name, *p.file); err == nil {
				_, err = fw.Write(bytes.Repeat([]byte("x"), p.size))
			}
		case p.size > 0:
			err = w.WriteField(p.name, strings.Repeat("x", p.size))
		default:
			err = w.WriteField(p.name, p.value)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, w.Boundary()
}

// decodeUpload decodes parts into an uploadInput under the default body
// limit; the files stay until the test's end.
func decodeUpload(t *testing.T, parts ...part) (uploadInput, map[string]string, error) {
	t.Helper()
	typ := reflect.TypeFor[uploadInput]()
	fields, err := FormFields(typ)
	if err != nil {
		t.Fatal(err)
	}
	body, boundary := multipartBody(t, parts...)
	out, cleanup, err := DecodeMultipart(http.MaxBytesReader(nil, io.NopCloser(body), FormUploadBytes), boundary, typ, fields)
	if err != nil {
		if cleanup != nil {
			t.Error("a cleanup with an error")
		}
		return uploadInput{}, nil, err
	}
	t.Cleanup(cleanup)
	return out.Input.Interface().(uploadInput), problemTexts(out.Problems), nil
}

// ownTemp sets TMPDIR to a directory of the test's own and returns a
// function that lists what is in it.
func ownTemp(t *testing.T) func() []string {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	return func() []string {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		return names
	}
}

func tooLarge(err error) bool {
	_, over := errors.AsType[*http.MaxBytesError](err)
	return over || errors.Is(err, ErrFormTooLarge)
}

func TestSharedMultipartCases(t *testing.T) {
	var table sharedForms
	readShared(t, "forms.json", &table)
	if len(table.Multipart) == 0 {
		t.Fatal("no multipart cases")
	}
	for _, c := range table.Multipart {
		var parts []part
		for _, p := range c.Parts {
			for range max(p.Count, 1) {
				parts = append(parts, part{name: p.Name, value: p.Value, file: p.File, size: p.Size})
			}
		}
		_, errs, err := decodeUpload(t, parts...)
		switch c.Status {
		case 204:
			if err != nil || len(errs) > 0 {
				t.Errorf("%s: %v %v", c.Case, err, errs)
			}
		case 422:
			if err != nil || !maps.Equal(errs, c.Reaction.Errors) {
				t.Errorf("%s: %v %v, want %v", c.Case, err, errs, c.Reaction.Errors)
			}
		case 413:
			if !tooLarge(err) {
				t.Errorf("%s: %v, want too large", c.Case, err)
			}
		case 400:
			if err == nil || tooLarge(err) {
				t.Errorf("%s: %v, want a refusal", c.Case, err)
			}
		default:
			t.Errorf("%s: status %d unknown", c.Case, c.Status)
		}
	}
}

func TestDecodeMultipart(t *testing.T) {
	// Scenarios "One file", "Several files", "Text next to a file".
	in, errs, err := decodeUpload(t,
		text("Title", "Holiday"), text("Year", "2026"), file("Avatar", "me.png", 3),
		file("Photos", "a.jpg", 1), file("Photos", "b.jpg", 2), file("Album.Cover", "c.jpg", 4))
	if err != nil || len(errs) > 0 {
		t.Fatal(err, errs)
	}
	if in.Title != "Holiday" || in.Year != 2026 || in.Avatar.Filename != "me.png" || in.Avatar.Size != 3 {
		t.Errorf("%+v", in)
	}
	f, err := in.Avatar.Open()
	if err != nil {
		t.Fatal(err)
	}
	content, _ := io.ReadAll(f)
	_ = f.Close()
	if string(content) != "xxx" {
		t.Errorf("Open: %q", content)
	}
	if len(in.Photos) != 2 || in.Photos[0].Filename != "a.jpg" || in.Photos[1].Filename != "b.jpg" {
		t.Errorf("Photos %v", in.Photos)
	}
	if in.Album.Cover == nil || in.Album.Cover.Size != 4 {
		t.Errorf("Album.Cover %v", in.Album.Cover)
	}
	// Scenarios "No file chosen", "Empty input for several files".
	in, _, err = decodeUpload(t, file("Avatar", "", 0), file("Photos", "", 0), text("Title", "x"))
	if err != nil || in.Avatar != nil || in.Photos == nil || len(in.Photos) != 0 || in.Tags == nil {
		t.Errorf("empty inputs: %+v %v", in, err)
	}
	// Scenario "File name with a path".
	in, _, err = decodeUpload(t, file("Avatar", "../../etc/passwd", 1))
	if err != nil || in.Avatar.Filename != "passwd" {
		t.Errorf("path: %v %v", in.Avatar, err)
	}
	// Scenario "Number that does not parse".
	_, errs, err = decodeUpload(t, text("Year", "abc"), file("Avatar", "me.png", 3))
	if err != nil || errs["Year"] != NotWholeNumber.String() {
		t.Errorf("number: %v %v", errs, err)
	}
}

func TestDecodeMultipartRefused(t *testing.T) {
	long := strings.Repeat("N", FormNameBytes+1)
	for _, test := range []struct {
		name  string
		parts []part
		large bool
	}{
		{"file for a text field", []part{file("Title", "t.txt", 1)}, false},
		{"text for a file field", []part{text("Avatar", "x")}, false},
		{"text for a slice of files", []part{text("Photos", "x")}, false},
		{"two files for one", []part{file("Avatar", "a", 1), file("Avatar", "b", 1)}, false},
		{"unknown file", []part{file("Avatr", "a", 1)}, false},
		{"unknown text", []part{text("Nope", "x")}, false},
		{"long file name", []part{file(long, "a", 1)}, false},
		{"long text name", []part{text(long, "x")}, false},
		{"file name too long", []part{file("Avatar", strings.Repeat("n", FormFileNameBytes+1), 1)}, false},
		{"file name too long in bytes", []part{file("Photos", strings.Repeat("é", 128), 1)}, false},
		{"too many parts", slices.Repeat([]part{text("Tags", "x")}, FormPairs+1), true},
		{"too many with files", append(slices.Repeat([]part{text("Tags", "x")}, FormPairs), file("Photos", "a", 1)), true},
		{"text over the limit by one", []part{{name: "Title", size: FormBodyBytes + 1}}, true},
		{"body over the limit", []part{file("Avatar", "big", FormUploadBytes)}, true},
	} {
		_, _, err := decodeUpload(t, test.parts...)
		if err == nil || tooLarge(err) != test.large {
			t.Errorf("%s: %v, too large %v", test.name, err, test.large)
		}
	}
	// At the limits.
	if _, _, err := decodeUpload(t, append(slices.Repeat([]part{text("Tags", "x")}, FormPairs-1), part{name: "Title", size: FormBodyBytes - FormPairs + 1})...); err != nil {
		t.Errorf("at the limits: %v", err)
	}
	// A file name is counted in bytes, after its path is dropped.
	for _, name := range []string{strings.Repeat("n", FormFileNameBytes), strings.Repeat("é", 127) + "x", "dir/" + strings.Repeat("n", FormFileNameBytes)} {
		if in, _, err := decodeUpload(t, file("Avatar", name, 1)); err != nil || len(in.Avatar.Filename) != FormFileNameBytes {
			t.Errorf("file name of %d bytes: %v", len(name), err)
		}
	}
	if _, _, err := DecodeMultipart(strings.NewReader("not multipart"), "b", reflect.TypeFor[uploadInput](), nil); err == nil || tooLarge(err) {
		t.Errorf("malformed: %v", err)
	}
}

// Requirement "Lifetime of an uploaded file": stored while the decoded
// input lives, removed by the cleanup, and on every refusal after the
// read.
func TestMultipartTemporaryFiles(t *testing.T) {
	listed := ownTemp(t)
	typ := reflect.TypeFor[uploadInput]()
	fields, _ := FormFields(typ)
	body, boundary := multipartBody(t, text("Title", "x"), file("Avatar", "big.bin", 4<<20))
	out, cleanup, err := DecodeMultipart(body, boundary, typ, fields)
	if err != nil {
		t.Fatal(err)
	}
	if len(listed()) == 0 {
		t.Fatal("a 4 MiB file is not stored")
	}
	f, err := out.Input.Interface().(uploadInput).Avatar.Open()
	if err != nil {
		t.Fatal(err)
	}
	n, _ := io.Copy(io.Discard, f)
	_ = f.Close()
	if n != 4<<20 {
		t.Errorf("read %d bytes", n)
	}
	cleanup()
	if names := listed(); len(names) > 0 {
		t.Errorf("left after the cleanup: %v", names)
	}
	for _, parts := range [][]part{
		{file("Avatar", "big.bin", 4<<20), text("Avatar", "x")},
		{file("Avatar", "big.bin", 4<<20), file("Avatr", "a", 1)},
		{file("Avatar", "big.bin", 4<<20), text("Year", "1"), text("Year", "2")},
		{file("Avatar", "big.bin", 4<<20), file("Photos", strings.Repeat("n", FormFileNameBytes+1), 1)},
	} {
		body, boundary := multipartBody(t, parts...)
		if _, cleanup, err := DecodeMultipart(body, boundary, typ, fields); err == nil || cleanup != nil {
			t.Errorf("not refused: %v", err)
		}
		if names := listed(); len(names) > 0 {
			t.Errorf("left after a refusal: %v", names)
		}
	}
	body, boundary = multipartBody(t, file("Avatar", "big.bin", 9<<20))
	if _, _, err := DecodeMultipart(http.MaxBytesReader(nil, io.NopCloser(body), FormUploadBytes), boundary, typ, fields); !tooLarge(err) {
		t.Errorf("over the limit: %v", err)
	}
	if names := listed(); len(names) > 0 {
		t.Errorf("left after a body over the limit: %v", names)
	}
}

func TestShownWithoutFiles(t *testing.T) {
	in, _, err := decodeUpload(t, text("Title", "Holiday"), file("Avatar", "a", 1), file("Photos", "b", 1), file("Album.Cover", "c", 1))
	if err != nil {
		t.Fatal(err)
	}
	fields, _ := FormFields(reflect.TypeFor[uploadInput]())
	got := Shown(reflect.ValueOf(in), fields).Interface().(uploadInput)
	if got.Title != "Holiday" || got.Avatar != nil || got.Photos == nil || len(got.Photos) != 0 || got.Album.Cover != nil {
		t.Errorf("%+v", got)
	}
	if in.Avatar == nil || len(in.Photos) != 1 {
		t.Error("the input itself changed")
	}
}
