package main

import (
	"bytes"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// file is a file part of a test body.
type file struct {
	name string
	size int
}

// body returns a multipart body with the title and the files, and its
// content type.
func body(t *testing.T, title string, files ...file) (*bytes.Buffer, string) {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	if err := w.WriteField("Title", title); err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		part, err := w.CreateFormFile("Files", f.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := part.Write(bytes.Repeat([]byte("x"), f.size)); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	return &buf, w.FormDataContentType()
}

// post sends a body by hand, as a browser without JavaScript does, from
// site: the refusals below are of requests the helpers never write.
func post(c *uitest.Client, buf *bytes.Buffer, contentType, site string) *uitest.Answer {
	r := httptest.NewRequest(http.MethodPost, "/?_form=uploads.upload", buf)
	r.Header.Set("Content-Type", contentType)
	r.Header.Set("Sec-Fetch-Site", site)
	return c.Do(r)
}

// TestPage: the form is a multipart form whose marker carries its limit. The
// marker is the point, so the page is read from Body.
func TestPage(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	page := answer.Body
	for _, want := range []string{`<form method="post" action="/?_form=uploads.upload" enctype="multipart/form-data" data-ts-form="`, `[&#34;uploads.upload&#34;,33554432]"`, `<progress max="1" value="0" data-ts-`} {
		if answer.Status != 200 || !strings.Contains(page, want) {
			t.Errorf("%d: no %q in\n%s", answer.Status, want, page)
		}
	}
}

// TestUploads: success is a redirect to the page, which lists the file; a
// file over the rule is an error next to the input, the title kept; the
// framework answers the rest before the function runs.
func TestUploads(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Submit("/", upload, url.Values{"Title": {"Holiday"}}, uitest.File("Files", "beach.jpg", bytes.Repeat([]byte("x"), 3)))
	if answer.Status != http.StatusSeeOther || answer.Redirect() != "/" {
		t.Errorf("success: %d %v", answer.Status, answer.Header)
	}
	page := c.Get(answer.Redirect())
	// The SHA-256 of "xxx".
	if !strings.Contains(page.Body, "<td>beach.jpg</td><td>1 KiB</td><td><code>cd2eb0837c9b4c962c22d2ff8b5441b7b45805887f051d39bf133b583baf6860</code>") {
		t.Errorf("the file is not listed:\n%s", page.Body)
	}
	answer = c.Submit("/", upload, url.Values{"Title": {"Too big"}}, uitest.File("Files", "big.bin", bytes.Repeat([]byte("x"), maxFile+1)))
	if answer.Status != http.StatusUnprocessableEntity ||
		!strings.Contains(answer.Body, "big.bin is larger than 10 MiB") || !strings.Contains(answer.Body, `value="Too big"`) {
		t.Errorf("rule per file: %d\n%s", answer.Status, answer.Body)
	}
	buf, contentType := body(t, "Over the limit", file{"huge.bin", 33 << 20})
	if answer := post(c, buf, contentType, "same-origin"); answer.Status != http.StatusRequestEntityTooLarge {
		t.Errorf("over the limit: %d", answer.Status)
	}
	if answer := post(c, bytes.NewBufferString("Title=x"), "application/x-www-form-urlencoded", "same-origin"); answer.Status != http.StatusUnsupportedMediaType {
		t.Errorf("URL-encoded: %d", answer.Status)
	}
	buf, contentType = body(t, "Forged", file{"a.txt", 1})
	if answer := post(c, buf, contentType, "cross-site"); answer.Status != http.StatusForbidden {
		t.Errorf("cross-site: %d", answer.Status)
	}
}
