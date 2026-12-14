package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestPage checks what the page starts from: the field, the placeholders
// for the progress, the failure and "done", and the stream's name in the
// handler's payload.
func TestPage(t *testing.T) {
	c := uitest.New(t, Handler())
	response := c.Get("/")
	if response.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", response.Status)
	}
	page := response.Body
	for _, want := range []string{`class="query"`, `class="reading" hidden`, `class="failed"`, `streams.feed`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestFeed calls the stream as the browser does: one frame for each value,
// in order, one line each, then the frame that ends the stream. The frames
// and the content type are the point, so they are read on the wire.
func TestFeed(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Stream(feed, "stre")
	want := `["value","t","stream"]
["value","t","street"]
["value","t","streak"]
["end"]
`
	if answer.Status != http.StatusOK || answer.Header.Get("Content-Type") != "application/x-ndjson" || answer.Body != want {
		t.Errorf("%d %s %q, want 200 application/x-ndjson %q", answer.Status, answer.Header.Get("Content-Type"), answer.Body, want)
	}
}

// TestFeedFails shows a stream that fails: the function returns an error,
// and the answer ends with the frame that makes Failed() read
// "stream failed" in the browser. The error itself stays in the log.
func TestFeedFails(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Stream(feed, "boom")
	values, failed := uitest.Frames[string](answer)
	if answer.Status != http.StatusOK || len(values) != 0 || !failed {
		t.Errorf("%d %q failed %v, want 200 no values, failed", answer.Status, values, failed)
	}
}

// TestNoWords shows a query that matches nothing: the stream ends at once.
func TestNoWords(t *testing.T) {
	c := uitest.New(t, Handler())
	answer := c.Stream(feed, "zzz")
	values, failed := uitest.Frames[string](answer)
	if answer.Status != http.StatusOK || len(values) != 0 || failed {
		t.Errorf("%d %q failed %v, want 200 no values, ended", answer.Status, values, failed)
	}
}
