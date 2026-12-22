package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/uitest"
)

// TestStaffRoom: the layout of /staff fails with 401 or 403, and the error
// page shows the status, for a document load and for the runtime's fetch
// alike. The page header makes the runtime show it in place. Nothing of the
// guarded page is in a refused answer; its markup is public code all the
// same (TestStaffRoomMarkupIsPublicCode).
func TestStaffRoom(t *testing.T) {
	client := uitest.New(t, Handler())
	for _, c := range []struct {
		query  string
		status int
		want   string
	}{
		{"", http.StatusUnauthorized, `<h1 class="status">401 Unauthorized</h1>`},
		{"?as=ada", http.StatusForbidden, `<p>Only the lead of the team may enter this page.</p>`},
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

// TestChosenStatuses: a page whose resource failed with cx.Fail gets the
// error page; ui.NotFound keeps the page's own HTML, also when the page
// decides it from its data; a path that names no page and a page whose
// render failed get the error page too.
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
		{"/thing/lamp", http.StatusOK, `<h1 class="thing">lamp</h1>`, `class="noThing"`},
		{"/thing/sofa", http.StatusNotFound, `<h1 class="noThing">No thing called sofa</h1>`, `class="status"`},
		{"/nowhere", http.StatusNotFound, `<p>Nothing lives at this address.</p>`, "nowhere"},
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

// TestStaffRoomMarkupIsPublicCode: what the layout's guard does not cover.
// The layout decides what the server renders; the page's markup is also in
// the page's view, which the browser renders from once views navigate
// (ui.ServerNavigation(false)): a module of public code, served to a
// visitor the layout refuses. With the default no view is served. What only
// the lead may read therefore comes from a resource that checks the
// visitor, or the directory goes behind a middleware, which guards its code
// (examples/middleware).
func TestStaffRoomMarkupIsPublicCode(t *testing.T) {
	module := regexp.MustCompile(`"/staff":"(view-[0-9a-f]+\.js)"`)
	c := uitest.New(t, Handler())
	_, rest, _ := strings.Cut(c.Get("/").Body, `<script type="module" src="`)
	dir, _, found := strings.Cut(rest, "runtime.js")
	if !found {
		t.Fatal("no runtime script on the home page")
	}
	if list := c.Get("/_templstack/pages.js").Body; module.MatchString(list) {
		t.Fatalf("pages.js names the view of /staff while the server navigates:\n%s", list)
	}
	ui.ServerNavigation(false)
	t.Cleanup(func() { ui.ServerNavigation(true) })
	name := module.FindStringSubmatch(c.Get("/_templstack/pages.js").Body)
	if name == nil {
		t.Fatal("pages.js does not name the view of /staff")
	}
	view := c.Get(dir + name[1])
	if view.Status != http.StatusOK || !strings.Contains(view.Body, "Welcome, lead.") || !strings.HasPrefix(view.Header.Get("Cache-Control"), "public") {
		t.Errorf("the view of /staff, for a visitor the layout refuses: %d %v\n%s", view.Status, view.Header, view.Body)
	}
	// The navigation itself is still the layout's to refuse.
	if answer := c.Navigate("/staff"); answer.Status != http.StatusUnauthorized || strings.Contains(answer.Body, "Staff room") {
		t.Errorf("the navigation to /staff: %d\n%s", answer.Status, answer.Body)
	}
}
