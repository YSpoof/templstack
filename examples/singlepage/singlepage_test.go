package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage renders the page with and without a name in the query: the value
// of the request is escaped, and the state starts at zero.
func TestPage(t *testing.T) {
	c := uitest.New(t, Handler())
	for path, want := range map[string]string{
		"/":                    `<h1>Hello, </h1>`,
		"/?name=Ada":           `<h1>Hello, Ada</h1>`,
		"/?name=%3Cb%3EAda":    `<h1>Hello, &lt;b&gt;Ada</h1>`,
		"/?name=Ada&other=any": `<h1>Hello, Ada</h1>`,
	} {
		answer := c.Get(path)
		page := answer.Clean()
		if answer.Status != http.StatusOK || !strings.Contains(page, want) || !strings.Contains(page, `<span class="count">0</span>`) {
			t.Errorf("GET %s: status %d, want 200 with %s and a count of 0:\n%s", path, answer.Status, want, page)
		}
	}
}

// TestServedBy: ui.Page sends the page with the build header the runtime
// checks, and the browser files the page's script loads are served at the
// path the page names.
func TestServedBy(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	if page.Status != http.StatusOK || page.Header.Get("X-Templstack-Page") == "" || page.Header.Get("Content-Type") != "text/html; charset=utf-8" {
		t.Errorf("GET /: status %d, headers %v", page.Status, page.Header)
	}
	element := regexp.MustCompile(render.RuntimeScriptPattern).FindString(page.Body)
	if element == "" {
		t.Fatalf("no script element in\n%s", page.Body)
	}
	src := strings.TrimSuffix(strings.TrimPrefix(element, `<script type="module" src="`), `"`)
	if script := c.Get(src); script.Status != http.StatusOK {
		t.Errorf("GET %s: status %d, want 200", src, script.Status)
	}
}

// TestOtherPaths: the page answers GET and HEAD at / only; with no route
// tree there is no error page, the mux gives its plain answers.
func TestOtherPaths(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		method, path string
		status       int
	}{
		{http.MethodHead, "/", http.StatusOK},
		{http.MethodPost, "/", http.StatusMethodNotAllowed},
		{http.MethodGet, "/other", http.StatusNotFound},
	} {
		if answer := client.Do(httptest.NewRequest(c.method, c.path, nil)); answer.Status != c.status {
			t.Errorf("%s %s: status %d, want %d", c.method, c.path, answer.Status, c.status)
		}
	}
}
