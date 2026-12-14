package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestStaffRoom: the layout of /staff fails with 401 or 403, and the error
// page shows the status, for a document load and for the runtime's fetch
// alike. The page header makes the runtime show it in place. Nothing of the
// guarded page is sent.
func TestStaffRoom(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		query  string
		status int
		want   string
	}{
		{"", http.StatusUnauthorized, `<h1 class="status">401 Unauthorized</h1>`},
		{"?as=ada", http.StatusForbidden, `<h1 class="status">403 Forbidden</h1>`},
		{"?as=grace", http.StatusOK, `<h1 class="roomTitle">Staff room</h1>`},
	} {
		for _, navigate := range []string{"", "1"} {
			get := client.Get
			if navigate != "" {
				get = client.Navigate
			}
			answer := get("/staff" + c.query)
			page := answer.Body
			if answer.Status != c.status || !strings.Contains(page, c.want) || answer.Header.Get("X-Templstack-Page") == "" {
				t.Errorf("/staff%s, navigate %q: %d %v\n%s", c.query, navigate, answer.Status, answer.Header, page)
			}
			if c.status != http.StatusOK && (strings.Contains(page, "Staff room") || strings.Contains(page, `class="room"`)) {
				t.Errorf("/staff%s: the guarded page was sent:\n%s", c.query, page)
			}
		}
	}
}

// TestChosenStatuses: a page that failed with ui.Fail gets the error page;
// ui.NotFound keeps the page's own HTML; a path that names no page and a page
// whose render failed get the error page too.
func TestChosenStatuses(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		path   string
		status int
		want   string
		not    string
	}{
		{"/gone", http.StatusGone, `<h1 class="status">410 Gone</h1>`, ""},
		{"/notfound", http.StatusNotFound, `<h1 class="noSuch">No such thing</h1>`, `class="status"`},
		{"/nowhere", http.StatusNotFound, `<code>/nowhere</code>`, ""},
		{"/broken", http.StatusInternalServerError, `<h1 class="status">500 Internal Server Error</h1>`, ""},
	} {
		answer := client.Get(c.path)
		page := answer.Body
		if answer.Status != c.status || !strings.Contains(page, c.want) || !strings.Contains(page, "<body>") {
			t.Errorf("GET %s: %d, want %d with %s inside the layout:\n%s", c.path, answer.Status, c.status, c.want, page)
		}
		if c.not != "" && strings.Contains(page, c.not) {
			t.Errorf("GET %s holds %s:\n%s", c.path, c.not, page)
		}
	}
}

// TestBrokenHidesTheDetail: the visitor of a failed page learns the status
// and nothing the failure said.
func TestBrokenHidesTheDetail(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/broken").Body
	for _, secret := range append(strings.Fields(brokenDetail), brokenDetail) {
		if secret != "the" && secret != "at" && strings.Contains(page, secret) {
			t.Errorf("the page holds %q:\n%s", secret, page)
		}
	}
}

// TestJoin: the procedure refuses a name on the team with 409 and the status
// text alone; a new name is accepted. The page reads the failure through
// join.Failed().
func TestJoin(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Call(join, "ada")
	if answer.Status != http.StatusConflict || answer.Body != "Conflict\n" || answer.Header.Get("Cache-Control") != "no-store" {
		t.Errorf("a name on the team: %d %q %v", answer.Status, answer.Body, answer.Header)
	}
	answer = c.Call(join, "linus")
	if joined := uitest.Value[bool](answer); answer.Status != http.StatusOK || !joined {
		t.Errorf("a new name: %d %q", answer.Status, answer.Body)
	}
	if page := c.Get("/").Clean(); !strings.Contains(page, `<p class="failed"></p>`) {
		t.Errorf("the page does not start without a failure:\n%s", page)
	}
}
