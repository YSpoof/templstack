package ui

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
)

// Submissions of a form with a file field (form-uploads), with real
// multipart bodies.

type uploadInput struct {
	Title  string
	Year   int
	Tags   []string
	Avatar *multipart.FileHeader
	Photos []*multipart.FileHeader
}

// uploaded records what the last run of the upload forms' function read:
// the runs, the title, and the bytes of each file, Avatar first.
var uploaded struct {
	runs  int
	title string
	files []int64
	names []string
}

// receive reads the files of in, then answers by its Title.
func receive(cx *Cx, in uploadInput) error {
	uploaded.runs++
	uploaded.title = in.Title
	uploaded.files = nil
	uploaded.names = nil
	for _, f := range append([]*multipart.FileHeader{in.Avatar}, in.Photos...) {
		if f == nil {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return err
		}
		n, err := io.Copy(io.Discard, r)
		_ = r.Close()
		if err != nil || n != f.Size {
			return fmt.Errorf("read %d of %d bytes: %v", n, f.Size, err)
		}
		uploaded.files = append(uploaded.files, n)
		uploaded.names = append(uploaded.names, f.Filename)
	}
	switch in.Title {
	case "invalid":
		return Invalid("Avatar", "larger than 2 MB")
	case "error":
		return errors.New("disk full")
	case "panic":
		panic("boom")
	}
	return nil
}

var (
	formUpload    = NewForm("formsUpload", receive)
	formUploadBig = NewForm("formsUploadBig", receive, UploadLimit(64<<20))
)

// uploadPage shows the upload form's error of Avatar and the values the
// page writes back: the title, and whether Avatar is nil.
var uploadPage = Page(func(*http.Request) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		v := ref.FormValues(ctx, formUpload, uploadInput{Title: "initial"})
		_, err := fmt.Fprintf(w, "<p>%s|%s|%v</p>", ref.FormError(ctx, formUpload, "Avatar"), v.Title, v.Avatar == nil && len(v.Photos) == 0)
		return err
	})
})

// upload is one part of a test body: a file part when file is set ("" for
// an empty file input), else text, value or size bytes of x.
type upload struct {
	name, value string
	file        *string
	size        int
}

func field(name, value string) upload { return upload{name: name, value: value} }

func attach(name, filename string, size int) upload {
	return upload{name: name, file: &filename, size: size}
}

// multipartBody returns a body of parts and its content type.
func multipartBody(t *testing.T, parts ...upload) (*bytes.Buffer, string) {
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
	return &body, w.FormDataContentType()
}

// postUpload posts parts to the form name of the upload page, as the
// runtime when runtime is set, else as a document.
func postUpload(t *testing.T, name string, runtime bool, parts ...upload) *httptest.ResponseRecorder {
	t.Helper()
	body, contentType := multipartBody(t, parts...)
	return submit(uploadPage, "/forms/upload?_form="+name, body.String(), runtime, func(r *http.Request) {
		r.Header.Set("Content-Type", contentType)
	})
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

// Requirement "Multipart answers in the shared table": the server's answer
// to each case, as the runtime sends it.
func TestUploadAnswersFollowTheSharedTable(t *testing.T) {
	captureCallLog(t)
	for _, c := range readFormTable(t).Multipart {
		var parts []upload
		for _, p := range c.Parts {
			for range max(p.Count, 1) {
				parts = append(parts, upload{name: p.Name, value: p.Value, file: p.File, size: p.Size})
			}
		}
		before := uploaded.runs
		rw := postUpload(t, "formsUpload", true, parts...)
		if rw.Code != c.Status {
			t.Errorf("%s: status %d, want %d: %s", c.Case, rw.Code, c.Status, rw.Body)
		}
		var reaction struct {
			Go     string            `json:"go"`
			Errors map[string]string `json:"errors"`
		}
		if err := json.Unmarshal(c.Reaction, &reaction); err != nil {
			t.Fatal(err)
		}
		switch c.Status {
		case http.StatusNoContent:
			if got := rw.Header().Get("X-Templstack-Redirect"); got != reaction.Go || uploaded.runs != before+1 {
				t.Errorf("%s: redirect %q, runs %d", c.Case, got, uploaded.runs-before)
			}
		case http.StatusUnprocessableEntity:
			want, _ := json.Marshal(map[string]any{"errors": reaction.Errors})
			if rw.Body.String() != string(want) {
				t.Errorf("%s: body %s, want %s", c.Case, rw.Body, want)
			}
			fallthrough
		default:
			if uploaded.runs != before {
				t.Errorf("%s: the function ran", c.Case)
			}
		}
	}
}

// Requirements "Requests are checked" (the content type by the form's
// kind) and "Upload limit of a form".
func TestUploadRequestsChecked(t *testing.T) {
	captureCallLog(t)
	before := uploaded.runs
	// Scenario "URL-encoded to an upload form".
	if rw := submit(uploadPage, "/forms/upload?_form=formsUpload", "Title=x", true, nil); rw.Code != http.StatusUnsupportedMediaType {
		t.Errorf("URL-encoded: %d", rw.Code)
	}
	// Scenario "Multipart" of a form without a file field.
	body, contentType := multipartBody(t, field("Case", "redirect"))
	rw := submit(tablePage, "/forms/table?_form=formsTable", body.String(), true, func(r *http.Request) { r.Header.Set("Content-Type", contentType) })
	if rw.Code != http.StatusUnsupportedMediaType {
		t.Errorf("multipart to a text form: %d", rw.Code)
	}
	for _, header := range []string{"multipart/form-data", "multipart/mixed; boundary=x", "text/plain"} {
		rw := submit(uploadPage, "/forms/upload?_form=formsUpload", "", true, func(r *http.Request) { r.Header.Set("Content-Type", header) })
		if rw.Code != http.StatusUnsupportedMediaType {
			t.Errorf("%s: %d", header, rw.Code)
		}
	}
	// Scenario "Default limit": 9 MiB to a form of 8.
	if rw := postUpload(t, "formsUpload", true, attach("Avatar", "big.bin", 9<<20)); rw.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("default limit: %d", rw.Code)
	}
	if rw := postUpload(t, "formsUpload", false, attach("Avatar", "big.bin", 9<<20)); rw.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("default limit, document: %d", rw.Code)
	}
	// Scenarios "Too many parts", "Too much text".
	many := make([]upload, 1001)
	for i := range many {
		many[i] = field("Tags", "x")
	}
	if rw := postUpload(t, "formsUpload", true, many...); rw.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("1001 parts: %d", rw.Code)
	}
	if rw := postUpload(t, "formsUpload", true, upload{name: "Title", size: 2 << 20}); rw.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("2 MiB of text: %d", rw.Code)
	}
	if rw := postUpload(t, "formsUpload", true, field(strings.Repeat("N", 257), "x")); rw.Code != http.StatusBadRequest {
		t.Errorf("long name: %d", rw.Code)
	}
	if uploaded.runs != before {
		t.Error("the function ran")
	}
	// Scenario "Raised limit".
	if rw := postUpload(t, "formsUploadBig", true, attach("Avatar", "big.bin", 9<<20)); rw.Code != http.StatusNoContent || uploaded.runs != before+1 || uploaded.files[0] != 9<<20 {
		t.Errorf("raised limit: %d %v", rw.Code, uploaded.files)
	}
	// The 414 of a page URL no destination can hold comes before the
	// body is read: a malformed body is not looked at.
	long := "/forms/upload?_form=formsUpload&q=" + strings.Repeat("a", 4100)
	rw = submit(uploadPage, long, "not multipart", true, func(r *http.Request) { r.Header.Set("Content-Type", "multipart/form-data; boundary=x") })
	if rw.Code != http.StatusRequestURITooLong {
		t.Errorf("long page URL: %d", rw.Code)
	}
}

// Requirement "Lifetime of an uploaded file": readable while the function
// runs, removed on every path after the read.
func TestUploadedFilesRemoved(t *testing.T) {
	logged := captureCallLog(t)
	listed := ownTemp(t)
	big := attach("Avatar", "big.bin", 4<<20)
	for _, test := range []struct {
		title   string
		runtime bool
		status  int
	}{
		{"ok", true, http.StatusNoContent},
		{"ok", false, http.StatusSeeOther},
		{"invalid", true, http.StatusUnprocessableEntity},
		{"invalid", false, http.StatusUnprocessableEntity},
		{"error", true, http.StatusInternalServerError},
		{"panic", true, http.StatusInternalServerError},
		{"panic", false, http.StatusInternalServerError},
		{"error", false, http.StatusInternalServerError},
	} {
		before := uploaded.runs
		rw := postUpload(t, "formsUpload", test.runtime, field("Title", test.title), big)
		what := fmt.Sprintf("%s runtime=%v", test.title, test.runtime)
		if rw.Code != test.status || uploaded.runs != before+1 || len(uploaded.files) != 1 || uploaded.files[0] != 4<<20 {
			t.Errorf("%s: %d, runs %d, read %v", what, rw.Code, uploaded.runs-before, uploaded.files)
		}
		if names := listed(); len(names) > 0 {
			t.Errorf("%s: left %v", what, names)
		}
	}
	if !strings.Contains(logged.String(), "boom") {
		t.Error("the panic is not logged")
	}
	// Scenario "Refused after the body was read".
	for _, parts := range [][]upload{
		{big, field("Avatar", "x")},
		{big, attach("Avatr", "a", 1)},
		{big, field("Year", "1"), field("Year", "2")},
		{big, attach("Photos", strings.Repeat("n", 256), 1)},
		{attach("Avatar", "big.bin", 9<<20)},
	} {
		if rw := postUpload(t, "formsUpload", true, parts...); rw.Code != http.StatusBadRequest && rw.Code != http.StatusRequestEntityTooLarge {
			t.Errorf("not refused: %d", rw.Code)
		}
		if names := listed(); len(names) > 0 {
			t.Errorf("left after a refusal: %v", names)
		}
	}
}

// Requirements "Errors and values of a file field" and "Multipart
// submission without JavaScript".
func TestUploadErrorsAndDocuments(t *testing.T) {
	captureCallLog(t)
	// Scenario "Error on a file field", in place.
	rw := postUpload(t, "formsUpload", true, field("Title", "invalid"), attach("Avatar", "me.png", 3))
	if rw.Code != http.StatusUnprocessableEntity || rw.Body.String() != `{"errors":{"Avatar":"larger than 2 MB"}}` {
		t.Errorf("in place: %d %s", rw.Code, rw.Body)
	}
	// Scenarios "Failure without JavaScript", "Values after a failure".
	rw = postUpload(t, "formsUpload", false, field("Title", "invalid"), attach("Avatar", "me.png", 3), attach("Photos", "a.jpg", 2))
	if rw.Code != http.StatusUnprocessableEntity || rw.Body.String() != "<p>larger than 2 MB|invalid|true</p>" {
		t.Errorf("document failure: %d %s", rw.Code, rw.Body)
	}
	// Scenario "Upload without JavaScript".
	rw = postUpload(t, "formsUpload", false, field("Title", "ok"), attach("Avatar", "me.png", 3))
	if rw.Code != http.StatusSeeOther || rw.Header().Get("Location") != "/forms/upload" {
		t.Errorf("document success: %d %v", rw.Code, rw.Header())
	}
	// A number that does not parse, as a document.
	rw = postUpload(t, "formsUpload", false, field("Title", "kept"), field("Year", "abc"), attach("Avatar", "me.png", 3))
	if rw.Code != http.StatusUnprocessableEntity || rw.Body.String() != "<p>|kept|true</p>" {
		t.Errorf("number: %d %s", rw.Code, rw.Body)
	}
}

// What reaches Filename: the standard library keeps the part after the
// last slash only, so a name may be .., hold a backslash, NUL or invalid
// UTF-8, also through filename* (RFC 2231). Never a path.
func TestUploadFileNames(t *testing.T) {
	captureCallLog(t)
	for _, test := range []struct{ disposition, want string }{
		{`form-data; name="Avatar"; filename=".."`, ".."},
		{`form-data; name="Avatar"; filename="../../etc/passwd"`, "passwd"},
		{`form-data; name="Avatar"; filename="..\\..\\boot.ini"`, `..\..\boot.ini`},
		{`form-data; name="Avatar"; filename="C:\\x\\a.txt"`, `C:\x\a.txt`},
		{`form-data; name="Avatar"; filename*=UTF-8''..%2F..%2Fetc%2Fpasswd`, "passwd"},
		{`form-data; name="Avatar"; filename*=UTF-8''%2E%2E`, ".."},
		{`form-data; name="Avatar"; filename*=UTF-8''a%00b`, "a\x00b"},
		{`form-data; name="Avatar"; filename*=UTF-8''a%FFb`, "a\xffb"},
		{`form-data; name="Avatar"; filename*=UTF-8''caf%C3%A9.txt`, "café.txt"},
	} {
		var body bytes.Buffer
		w := multipart.NewWriter(&body)
		part, err := w.CreatePart(textproto.MIMEHeader{"Content-Disposition": {test.disposition}})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write([]byte("abc"))
		_ = w.Close()
		rw := submit(uploadPage, "/forms/upload?_form=formsUpload", body.String(), true, func(r *http.Request) {
			r.Header.Set("Content-Type", w.FormDataContentType())
		})
		if rw.Code != http.StatusNoContent || len(uploaded.names) != 1 || uploaded.names[0] != test.want {
			t.Errorf("%s: %d %q, want %q", test.disposition, rw.Code, uploaded.names, test.want)
		}
	}
}
