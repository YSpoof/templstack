package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage renders the page: an empty list, rendered by the shard, and the
// add button disabled while the title is empty.
func TestPage(t *testing.T) {
	emptyTasks(t)
	answer := uitest.New(t, Handler()).Get("/")
	page := answer.Clean()
	for _, want := range []string{
		`<div class="list"><p class="empty">Nothing to do yet.</p><ul class="tasks"></ul></div>`,
		`<button class="add" disabled>Add</button>`,
	} {
		if answer.Status != http.StatusOK || !strings.Contains(page, want) {
			t.Errorf("status %d; the page lacks %s:\n%s", answer.Status, want, page)
		}
	}
	// The shard takes no argument: the comment names it and its instance only.
	if want := ` refresh.list 0.1 []-->`; !strings.Contains(answer.Body, want) {
		t.Errorf("the page lacks %s:\n%s", want, answer.Body)
	}
}

// TestAdd calls the procedures as the browser does. An added entry names the
// shard in X-Templstack-Refresh, so the browser renders it again; a refused
// title and a toggle name nothing.
func TestAdd(t *testing.T) {
	emptyTasks(t)
	c := uitest.New(t, Handler())
	text := func(a *uitest.Answer) any { return uitest.Value[string](a) }
	flag := func(a *uitest.Answer) any { return uitest.Value[bool](a) }
	for _, tc := range []struct {
		proc, arg any
		read      func(*uitest.Answer) any
		want      any
		refresh   string // the whole X-Templstack-Refresh header
	}{
		{add, "  Write the tests ", text, "", "refresh.list"},
		{add, "Ship it", text, "", "refresh.list"},
		// Refused titles: the answer says why, and nothing is added.
		{add, "   ", text, "Write a title first.", ""},
		{add, strings.Repeat("x", maxTitle+1), text, "That title is too long.", ""},
		{toggle, 1, flag, true, ""},
		{toggle, 99, flag, false, ""},
	} {
		answer := c.Call(tc.proc, tc.arg)
		header := answer.Header.Get("X-Templstack-Refresh")
		if answer.Status != http.StatusOK || tc.read(answer) != tc.want || header != tc.refresh || answer.Refreshes(list) != (tc.refresh != "") {
			t.Errorf("%v: %d %q refresh %q; want %v refresh %q", tc.arg, answer.Status, answer.Body, header, tc.want, tc.refresh)
		}
	}
	// A JSON number for the ID does not decode: the function does not run.
	// The test sends it by hand: no call site can.
	r := httptest.NewRequest(http.MethodPost, "/_templstack/call/refresh.toggle", strings.NewReader(`[1]`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if answer := c.Do(r); answer.Status != http.StatusBadRequest {
		t.Errorf("toggle with a JSON number: status %d, want 400", answer.Status)
	}
}

// TestRenderAgain asks for the list as the browser does after the refresh:
// the entries the procedures changed, the done one checked.
func TestRenderAgain(t *testing.T) {
	emptyTasks(t)
	c := uitest.New(t, Handler())
	c.Call(add, "Write the tests")
	c.Call(add, "Ship it")
	c.Call(toggle, 1)
	answer := c.Refresh(c.Get("/").Shard(list, 1))
	content := answer.Clean()
	for _, want := range []string{
		`<li class="done"><label><input type="checkbox" checked> Write the tests</label></li>`,
		`<li class="open"><label><input type="checkbox"> Ship it</label></li>`,
	} {
		if answer.Status != http.StatusOK || !strings.Contains(content, want) || strings.Contains(content, "Nothing to do") {
			t.Errorf("status %d; the list lacks %s:\n%s", answer.Status, want, content)
		}
	}
}

// TestAddInOneTrip calls add as the browser does on a page that shows the
// list: the call carries the list's request, and the answer its new
// content, so the browser needs no second request. A refused title renders
// nothing.
func TestAddInOneTrip(t *testing.T) {
	emptyTasks(t)
	c := uitest.New(t, Handler())
	shown := c.Get("/").Shard(list, 1)
	answer := c.Showing(shown).Call(add, "Ship it")
	rendered := answer.Rendered(shown)
	if uitest.Value[string](answer) != "" || rendered == nil || !strings.Contains(rendered.Clean(), `<li class="open"><label><input type="checkbox"> Ship it</label></li>`) {
		t.Fatalf("added: %q", answer.Body)
	}
	if answer := c.Showing(shown).Call(add, " "); answer.Rendered(shown) != nil {
		t.Errorf("refused: %q", answer.Body)
	}
}

// TestKeepsRecentEntries checks the cap: the list never holds more than
// maxTasks entries, the newest ones, and IDs are not reused.
func TestKeepsRecentEntries(t *testing.T) {
	emptyTasks(t)
	for i := range maxTasks + 5 {
		addTitle(fmt.Sprint("task ", i))
	}
	items := currentTasks()
	if len(items) != maxTasks || items[0].Title != "task 5" || items[0].ID != 6 || !slices.ContainsFunc(items, func(t task) bool { return t.ID == maxTasks+5 }) {
		t.Errorf("kept %d entries from %+v to %+v", len(items), items[0], items[len(items)-1])
	}
	if toggleID(1) {
		t.Error("toggled an entry that was dropped")
	}
}

// emptyTasks empties the list for one test and puts it back afterwards.
func emptyTasks(t *testing.T) {
	t.Helper()
	tasks.Lock()
	items, next := tasks.items, tasks.next
	tasks.items, tasks.next = nil, 0
	tasks.Unlock()
	t.Cleanup(func() {
		tasks.Lock()
		tasks.items, tasks.next = items, next
		tasks.Unlock()
	})
}
