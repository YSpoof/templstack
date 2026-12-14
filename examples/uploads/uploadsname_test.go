package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// A file's name over 255 bytes is refused by the framework, 400, before
// the form's function runs: never kept in the list or written into an
// answer.
func TestLongFileNameRefused(t *testing.T) {
	stored.Lock()
	stored.files = nil
	stored.Unlock()
	c := uitest.New(t, Handler())
	long := strings.Repeat("n", 1<<20) + ".jpg"
	for _, size := range []int{3, maxFile + 1} {
		buf, contentType := body(t, "Holiday", file{long, size})
		answer := post(c, buf, contentType, "same-origin")
		if answer.Status != http.StatusBadRequest || strings.Contains(answer.Body, "nnnn") {
			t.Errorf("a file of %d bytes: status %d", size, answer.Status)
		}
		if len(answer.Body) > 1<<16 || len(listed()) != 0 {
			t.Errorf("a file of %d bytes: the answer holds %d bytes, the list %d files", size, len(answer.Body), len(listed()))
		}
	}
}

// A file's name is the visitor's text: listed and in an error message it is
// written escaped in the page, and as a JSON string to the runtime, which
// shows it as text.
func TestFileNameEscaped(t *testing.T) {
	stored.Lock()
	stored.files = nil
	stored.Unlock()
	const name = `<img src=x onerror=alert(1)>"'&.jpg`
	const escaped = `&lt;img src=x onerror=alert(1)&gt;&#34;&#39;&amp;.jpg`
	c := uitest.New(t, Handler())
	buf, contentType := body(t, "Holiday", file{name, 3})
	if answer := post(c, buf, contentType, "same-origin"); answer.Status != http.StatusSeeOther {
		t.Fatalf("status %d", answer.Status)
	}
	if page := c.Get("/").Body; !strings.Contains(page, "<td>"+escaped+"</td>") || strings.Contains(page, "<img") {
		t.Errorf("the name in the list:\n%s", page)
	}
	buf, contentType = body(t, "Too big", file{name, maxFile + 1})
	// A reactive text: the quotes need no escape in text, and the payload
	// of its comment holds the name as JSON without <, > and &.
	if page := post(c, buf, contentType, "same-origin").Body; !strings.Contains(page, `-->&lt;img src=x onerror=alert(1)&gt;"'&amp;.jpg is larger than 10 MiB<!--`) || strings.Contains(page, "<img") {
		t.Errorf("the name in the error:\n%s", page)
	}
	buf, contentType = body(t, "Too big", file{name, maxFile + 1})
	r := httptest.NewRequest(http.MethodPost, "/?_form=uploads.upload", buf)
	r.Header.Set("Content-Type", contentType)
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	r.Header.Set("X-Templstack-Request", "1")
	answer := c.Do(r)
	if want := `{"errors":{"Files":"<img src=x onerror=alert(1)>\"'&.jpg is larger than 10 MiB"}}`; answer.Header.Get("Content-Type") != "application/json" || answer.Body != want {
		t.Errorf("in place: %s %s", answer.Header.Get("Content-Type"), answer.Body)
	}
}
