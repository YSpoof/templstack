package main

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui/uitest"
)

// known starts a test from no job, not stopping, with short steps and
// grace, and puts it all back at its end. The grace is longer than the
// 100 ms between two refresh frames of a shard, so the frame of a stop
// that has to wait for its turn still comes before the shutdown.
func known(t *testing.T) {
	t.Helper()
	abortAll()
	stopping.Store(false)
	stopped = make(chan struct{})
	job.Lock()
	job.progress = 0
	job.Unlock()
	oldStep, oldGrace := step, grace
	step, grace = 20*time.Millisecond, 250*time.Millisecond
	t.Cleanup(func() {
		abortAll()
		stopping.Store(false)
		server.Store(nil)
		step, grace = oldStep, oldGrace
	})
}

// openID is the random id that ends an open frame.
var openID = regexp.MustCompile(`^(\["open",.*),"[A-Za-z0-9_-]{22}"\]$`)

var generationForm = regexp.MustCompile(` live\.cards 0\.1 live=([0-9]+) `)

// connect opens a live connection to url listing the cards with the
// generation of a page rendered now, and returns its lines.
func connect(t *testing.T, url string, c *uitest.Client) <-chan string {
	t.Helper()
	found := generationForm.FindStringSubmatch(c.Get("/").Body)
	if found == nil {
		t.Fatal("the page carries no generation of live.cards")
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	r, _ := http.NewRequestWithContext(ctx, http.MethodPost, url+"/_templstack/live", strings.NewReader(`{"shards":{"live.cards":`+found[1]+`}}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	lines := make(chan string, 100)
	go func() {
		defer close(lines)
		defer res.Body.Close()
		scanner := bufio.NewScanner(res.Body)
		for scanner.Scan() {
			lines <- openID.ReplaceAllString(scanner.Text(), `$1,"ID"]`)
		}
	}()
	if line := next(t, lines); line != `["open",["live.cards"],[],2000,"ID"]` {
		t.Fatalf("open frame %s", line)
	}
	return lines
}

func next(t *testing.T, lines <-chan string) string {
	t.Helper()
	select {
	case line := <-lines:
		return line
	case <-time.After(5 * time.Second):
		t.Fatal("no frame")
		return ""
	}
}

// TestPage renders the page: no job yet, the cards placed live.
func TestPage(t *testing.T) {
	known(t)
	answer := uitest.New(t, Handler()).Get("/")
	if want := `<p class="state">No job yet.</p>`; answer.Status != http.StatusOK || !strings.Contains(answer.Clean(), want) {
		t.Errorf("status %d; the page lacks %s:\n%s", answer.Status, want, answer.Clean())
	}
	if !generationForm.MatchString(answer.Body) {
		t.Errorf("the cards are not live:\n%s", answer.Body)
	}
}

// TestTwoWindows: two pages' connections receive the frames of a running
// job, and the card renders its progress.
func TestTwoWindows(t *testing.T) {
	known(t)
	ts := httptest.NewServer(Handler())
	t.Cleanup(ts.Close) // after the connections' own cleanups, which end them
	c := uitest.New(t, Handler())
	one, two := connect(t, ts.URL, c), connect(t, ts.URL, c)
	if answer := c.Call(start); uitest.Value[string](answer) != "" {
		t.Fatalf("start: %q", answer.Body)
	}
	for _, lines := range []<-chan string{one, two} {
		for range 3 {
			if line := next(t, lines); !strings.HasPrefix(line, `["refresh","live.cards",`) {
				t.Fatalf("frame %s", line)
			}
		}
	}
	card := c.Refresh(c.Get("/").Shard(cards, 1)).Clean()
	if !strings.Contains(card, "Running: ") && !strings.Contains(card, "Done.") {
		t.Errorf("card %s", card)
	}
}

// TestAbortedJob: a job aborted between its wait and its step takes the
// step no more, or it would run again with nothing to run it, and the next
// abort would close its channel twice.
func TestAbortedJob(t *testing.T) {
	known(t)
	run(make(chan struct{}), 0) // no job runs: abortAll left it so
	if running, progress := snapshot(); running || progress != 0 {
		t.Errorf("running %v, progress %d after the abort", running, progress)
	}
}

// TestStop: the stop button sends this page to /stopped, the card of
// every other page redirects there, and after the grace every connection
// gets ["shutdown"] and the server stops.
func TestStop(t *testing.T) {
	known(t)
	ts := httptest.NewServer(Handler())
	t.Cleanup(ts.Close) // after the connections' own cleanups, which end them
	server.Store(ts.Config)
	c := uitest.New(t, Handler())
	lines := connect(t, ts.URL, c)
	placed := c.Get("/").Shard(cards, 1)
	started := time.Now()
	if answer := c.Call(stop); answer.Redirect() != "/stopped" {
		t.Fatalf("stop: %d %v", answer.Status, answer.Header)
	}
	const refresh = `["refresh","live.cards",`
	line := next(t, lines)
	if !strings.HasPrefix(line, refresh) {
		t.Fatalf("frame %s", line)
	}
	if answer := c.Refresh(placed); answer.Redirect() != "/stopped" {
		t.Errorf("the card of another page: %d %q", answer.Status, answer.Body)
	}
	// The first refresh may be the one an earlier test's job was still
	// owed: a call within 100 ms of a frame gets its own at the end of
	// them. The one of the stop then follows it.
	for strings.HasPrefix(line, refresh) {
		line = next(t, lines)
	}
	if line != `["shutdown"]` {
		t.Errorf("frame %s", line)
	}
	if elapsed := time.Since(started); elapsed < grace {
		t.Errorf("shutdown after %v, before the grace", elapsed)
	}
	// main waits for this before it returns: Shutdown has ended.
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Error("stopped was not closed after Shutdown")
	}
	if res, err := http.Get(ts.URL + "/stopped"); err == nil {
		res.Body.Close()
		t.Error("the server still answers")
	}
}

// TestStopTwice: the stop button of two windows, or a visitor who calls
// the procedure again within the grace, quits the tool once: a second
// quit would close stopped again and crash the program in place of the
// shutdown.
func TestStopTwice(t *testing.T) {
	known(t)
	ts := httptest.NewServer(Handler())
	t.Cleanup(ts.Close)
	server.Store(ts.Config)
	c := uitest.New(t, Handler())
	for range 2 {
		if answer := c.Call(stop); answer.Redirect() != "/stopped" {
			t.Fatalf("stop: %d %v", answer.Status, answer.Header)
		}
	}
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("stopped was not closed after Shutdown")
	}
	time.Sleep(3 * grace) // a second quit would have run by now
}
