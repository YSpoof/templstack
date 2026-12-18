package main

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage checks that the page loads its own script after the runtime's,
// and holds the two shards, the buttons and the hidden message.
func TestPage(t *testing.T) {
	response := uitest.New(t, app()).Get("/")
	if response.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", response.Status)
	}
	page := response.Body
	for _, want := range []string{`<script type="module" src="/events.js"></script>`, `<p class="trouble" hidden></p>`, ` runtimeevents.stamp 0.1 []-->`, `data-stamp`, `<div class="ticker">`, ` runtimeevents.ticker 0.2 every=1000 []-->`, `class="press"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestScript checks that events.js is served as JavaScript and listens to
// the runtime's four events on the document.
func TestScript(t *testing.T) {
	response := uitest.New(t, app()).Get("/events.js")
	if response.Status != http.StatusOK || !strings.HasPrefix(response.Header.Get("Content-Type"), "text/javascript") {
		t.Fatalf("GET /events.js: %d %s", response.Status, response.Header.Get("Content-Type"))
	}
	body := response.Body
	for _, want := range []string{`"templstack:shard"`, `"templstack:navigate"`, `"templstack:error"`, `"templstack:beforeshard"`} {
		if !strings.Contains(body, want) {
			t.Errorf("events.js does not listen to %s", want)
		}
	}
}

// TestRequests calls the procedure and the shard as the browser does: the
// procedure answers 500, which the browser reports as templstack:error with
// status 500; the shard renders again with the next stamp; a press is
// counted and shown by the ticker's next render.
func TestRequests(t *testing.T) {
	c := uitest.New(t, app())
	if response := c.Call(broken); response.Status != http.StatusInternalServerError {
		t.Errorf("call: status %d, want 500", response.Status)
	}
	placement := c.Get("/").Shard(stamp, 1)
	before := renders.Load()
	response := c.Refresh(placement)
	if response.Status != http.StatusOK || !strings.Contains(response.Body, `data-stamp`) || renders.Load() != before+1 {
		t.Errorf("shard: %d %s, renders %d after %d", response.Status, response.Body, renders.Load(), before)
	}
	pressed := presses.Load()
	if response := c.Call(press); response.Status != http.StatusOK || presses.Load() != pressed+1 {
		t.Errorf("press: status %d, presses %d after %d", response.Status, presses.Load(), pressed)
	}
	tick := c.Refresh(c.Get("/").Shard(ticker, 1))
	if want := "pressed " + strconv.FormatInt(pressed+1, 10) + " times"; tick.Status != http.StatusOK || !strings.Contains(tick.Body, want) {
		t.Errorf("ticker: %d %s, want %s", tick.Status, tick.Body, want)
	}
}
