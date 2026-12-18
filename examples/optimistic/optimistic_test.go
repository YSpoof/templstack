package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

func init() { delay = 0 }

// TestPage renders each item with its state and the server's count.
func TestPage(t *testing.T) {
	page := uitest.New(t, Handler()).Get("/")
	if page.Status != http.StatusOK {
		t.Fatalf("status %d", page.Status)
	}
	for _, want := range []string{"Buy milk", ">To do<", ">Done<", "1 of 3 done on the server"} {
		if !strings.Contains(page.Clean(), want) {
			t.Errorf("the page lacks %q", want)
		}
	}
}

// TestToggle calls the procedure as the browser does: the answer is the new
// state, and it names the tally for the browser to read again.
func TestToggle(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.ShowingResources(uitest.Shown(tally)).Call(toggle, 1)
	if carried := answer.Carried(tally); carried == nil || uitest.Value[Tally](carried) != (Tally{Done: 2, Total: 3}) {
		t.Errorf("the answer does not carry the tally: %v", carried)
	}
	if answer.Status != http.StatusOK || !uitest.Value[bool](answer) || !answer.Refreshes(tally) {
		t.Errorf("%d %s %q", answer.Status, answer.Body, answer.Header.Get("X-Templstack-Refresh"))
	}
	if got := uitest.Value[Tally](c.Resource(tally)); got != (Tally{Done: 2, Total: 3}) {
		t.Errorf("tally %+v, want 2 of 3 done", got)
	}
	c.Call(toggle, 1) // back as it was
}

// TestBroken: the marked item fails, so the browser shows its old state
// again, and the answer refreshes nothing.
func TestBroken(t *testing.T) {
	answer := uitest.New(t, Handler()).Call(toggle, 3)
	if answer.Status != http.StatusInternalServerError || answer.Header.Get("X-Templstack-Refresh") != "" {
		t.Errorf("status %d, refresh %q", answer.Status, answer.Header.Get("X-Templstack-Refresh"))
	}
}
