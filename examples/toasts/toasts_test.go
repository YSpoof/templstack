package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestNoScriptOfItsOwn: the page carries the stack's triggers and no script
// but the framework's (the runtime's and recover.js); the stack renders its slots hidden while empty.
func TestNoScriptOfItsOwn(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/")
	clean := page.Clean()
	if page.Status != http.StatusOK || strings.Contains(clean, "<script") || strings.Count(page.Body, "<script") != 2 {
		t.Errorf("a script of the page's own:\n%s", page.Body)
	}
	for _, want := range []string{" t flash [", " t failure [", " t interval/every:1000 ["} {
		if !strings.Contains(page.Body, want) {
			t.Errorf("the page lacks the trigger %q", want)
		}
	}
	if n := strings.Count(clean, `<li class="toast" hidden data-kind="">`); n != maxToasts {
		t.Errorf("%d empty slots, want %d:\n%s", n, maxToasts, clean)
	}
}

// TestRedirectFlashInFirstRender: the flash of a redirect is the stack's
// first state, rendered by the destination; a stay carries its flash in a
// header for on.Flash; the procedure fails for on.Failure.
func TestRedirectFlashInFirstRender(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Submit("/", publish, url.Values{"Title": {"Tea"}}, uitest.InPlace())
	if answer.Status != http.StatusNoContent || answer.Redirect() != "/" {
		t.Fatalf("publish: %d %v", answer.Status, answer.Header)
	}
	page := c.Get("/").Clean()
	if !strings.Contains(page, `<li class="toast" data-kind="info"><span class="text">Published “Tea”.</span>`) {
		t.Errorf("the redirect's flash is not in the first render:\n%s", page)
	}
	stay := c.Submit("/", note, url.Values{"Text": {"milk"}}, uitest.InPlace())
	if stayed, _ := stay.Stayed(); !stayed {
		t.Errorf("note: %d %v", stay.Status, stay.Header)
	}
	if kind, text := stay.Flash(); kind != "success" || text != "Saved “milk”." {
		t.Errorf("note's flash: %q %q", kind, text)
	}
	if failed := c.Call(broken); failed.Status != http.StatusServiceUnavailable {
		t.Errorf("broken: %d", failed.Status)
	}
}

// TestStack: the stack's functions, which the browser runs translated.
func TestStack(t *testing.T) {
	var ts []Toast
	for _, text := range []string{"a", "b", "c", "d"} {
		ts = pushed(ts, Toast{Kind: "info", Text: text, Left: 2})
	}
	if len(ts) != maxToasts || ts[0].Text != "b" || at(ts, 3) != (Toast{}) {
		t.Errorf("pushed: %v", ts)
	}
	ts = ticked(ts)
	if len(ts) != maxToasts || ts[0].Left != 1 {
		t.Errorf("ticked once: %v", ts)
	}
	if ts = ticked(ts); len(ts) != 0 {
		t.Errorf("ticked twice: %v", ts)
	}
	if firstToasts("", "") != nil || len(firstToasts("info", "x")) != 1 {
		t.Error("firstToasts")
	}
}
