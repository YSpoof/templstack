package treetest_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/treetest/web"
	"github.com/yspoof/templstack/ui/internal/treetest/web/admin"
)

// unread is a request body that fails the test when it is read.
type unread struct {
	t    *testing.T
	read bool
}

func (u *unread) Read([]byte) (int, error) {
	u.read = true
	u.t.Error("the body was read")
	return 0, io.EOF
}

// The form of another tree with a file field gets, byte for byte, the
// answer of an unknown name: 404, not the 415 of a form that takes only
// multipart, and its body is neither read nor spooled to a temporary file.
func TestOtherTreesUploadFormBeforeContentType(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if err := mw.SetBoundary("x"); err != nil {
		t.Fatal(err)
	}
	if err := mw.WriteField("Name", "x"); err != nil {
		t.Fatal(err)
	}
	file, err := mw.CreateFormFile("File", "a.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write([]byte("data")); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	const multipartType = "multipart/form-data; boundary=x"
	web.Views["form"] = func() templ.Component { return templ.Raw("form") }

	runs := admin.Runs.Load()
	unknown := send(lanH, http.MethodPost, "/p/abc?_form=nothing.here", multipartType, body.String(), nil)
	if unknown.Code != 404 {
		t.Fatalf("unknown form: %d, want 404", unknown.Code)
	}
	other := send(lanH, http.MethodPost, "/p/abc?_form=admin.upload", multipartType, body.String(), nil)
	sameAnswer(t, "lan: multipart admin.upload", other, unknown)

	// The body is not read: a reader that fails when read.
	reader := &unread{t: t}
	r, _ := http.NewRequest(http.MethodPost, "/p/abc?_form=admin.upload", reader)
	r.Header.Set("Content-Type", multipartType)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.ContentLength = int64(body.Len())
	rw := httptest.NewRecorder()
	lanH.ServeHTTP(rw, r)
	sameAnswer(t, "lan: multipart admin.upload, unread body", rw, unknown)
	if reader.read {
		t.Error("lan: body of admin.upload read")
	}
	if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
		t.Errorf("TMPDIR after the refusals: %v %v, want empty", entries, err)
	}
	if got := admin.Runs.Load(); got != runs {
		t.Errorf("admin.upload ran %d times on lan", got-runs)
	}

	// Control: web's own handler takes the same request into the form, and
	// refuses a URL-encoded body.
	own := send(webH, http.MethodPost, "/admin/t/form?_form=admin.upload", multipartType, body.String(), signedIn)
	if own.Code == 404 || own.Code == 415 || admin.Runs.Load() != runs+1 {
		t.Errorf("web: multipart admin.upload: %d %q, runs %d, want the form to run once", own.Code, own.Body, admin.Runs.Load()-runs)
	}
	if rw := send(webH, http.MethodPost, "/admin/t/form?_form=admin.upload", urlencoded, "Name=x", signedIn); rw.Code != 415 {
		t.Errorf("web: urlencoded admin.upload: %d, want 415", rw.Code)
	}
}
