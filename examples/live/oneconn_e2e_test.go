//go:build e2e

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// lasting counts the requests of the tool that are under way now: live
// connections and stream requests, which may last, and the calls of send.
type lasting struct {
	live, streams, sends atomic.Int64
}

// lastingServer serves the tool over plain HTTP/1.1, where a browser holds
// at most six connections to the origin, and counts its lasting requests.
func lastingServer(t *testing.T) (*httptest.Server, *lasting) {
	l := &lasting{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/_templstack/live":
			l.live.Add(1)
			defer l.live.Add(-1)
		case strings.HasPrefix(r.URL.Path, "/_templstack/stream/"):
			l.streams.Add(1)
			defer l.streams.Add(-1)
		case r.URL.Path == "/_templstack/call/live.send":
			l.sends.Add(1)
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, l
}

// TestOneConnectionPerPage drives three windows of one browser profile on
// /inbox over plain HTTP/1.1, each with a live shard, a server event's
// handler and a restarting stream: all three connect, the stream's values
// and an event reach each, the server holds one lasting request per page,
// and a click's call on the third is answered at once (with a connection
// for the stream beside the live one, the third page's call would wait for
// one of the six). A hidden window's stream stops on the server and starts
// again, quietly, when it is shown.
func TestOneConnectionPerPage(t *testing.T) {
	known(t)
	srv, l := lastingServer(t)
	browser := startChrome(t)
	var pages []*tab
	for range 3 {
		page := browser.open(srv.URL+"/inbox", true)
		page.evaluate(`window.failures = 0; document.addEventListener("templstack:error", () => window.failures++)`)
		pages = append(pages, page)
	}
	for _, page := range pages {
		page.waitFor(`document.documentElement.dataset.templstackLive === "open" && document.querySelector(".progress").textContent.startsWith("Job: ")`)
	}
	within(t, "three streams on the server", func() bool { return watching.Load() == 3 })
	time.Sleep(300 * time.Millisecond)
	if live, streams := l.live.Load(), l.streams.Load(); live != 3 || streams != 0 {
		t.Errorf("lasting requests: %d live connections and %d streams, want 3 and 0", live, streams)
	}

	// The stream's values and an event reach each page.
	job.Lock()
	job.progress = 40
	job.Unlock()
	moved()
	ui.Emit(arrived, "For everyone.")
	for _, page := range pages {
		page.waitFor(`document.querySelector(".progress").textContent === "Job: 40%" && document.querySelector(".toast").textContent === "For everyone."`)
	}

	// A click's call on the third page is answered at once.
	sends := l.sends.Load()
	start := time.Now()
	pages[2].click(".send-ann")
	within(t, "the call reached the server", func() bool { return l.sends.Load() == sends+1 })
	if took := time.Since(start); took > 2*time.Second {
		t.Errorf("the call reached the server after %v", took)
	}

	// Hidden: the stream's context ends on the server; shown: it starts
	// again, quietly.
	pages[0].hide()
	pages[0].waitFor(`document.visibilityState === "hidden"`)
	within(t, "the hidden page's stream ended", func() bool { return watching.Load() == 2 })
	pages[0].show()
	pages[0].waitFor(`document.visibilityState === "visible" && document.documentElement.dataset.templstackLive === "open"`)
	within(t, "the shown page's stream started again", func() bool { return watching.Load() == 3 })
	moved()
	pages[0].waitFor(`document.querySelector(".progress").textContent === "Job: 40%"`)
	for i, page := range pages {
		if failures := page.evaluate(`window.failures`); failures != "0" {
			t.Errorf("page %d: %s templstack:error", i, failures)
		}
	}
}
