package treetest_test

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
	"github.com/yspoof/templstack/ui/internal/treetest/lan"
	"github.com/yspoof/templstack/ui/internal/treetest/web"
)

// live sends a live connection request listing names, each with
// generation 0, to h, whose answer ends after its open frame when it
// keeps no name; a name kept by mistake holds it until a deadline.
func live(h http.Handler, names ...string) *httptest.ResponseRecorder {
	var parts []string
	for _, name := range names {
		parts = append(parts, `"`+name+`":0`)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	return send(h, http.MethodPost, "/_templstack/live", "application/json", `{"shards":{`+strings.Join(parts, ",")+`}}`, func(r *http.Request) {
		runtimeRequest(r)
		*r = *r.WithContext(ctx)
	})
}

// Scenarios "Name of another tree" and "Shard that is not live": the LAN
// handler leaves out the desktop tree's live shard and its own shard that
// is not live, with the answer of an unknown name; the desktop handler
// keeps its own live shard.
func TestLiveListsOnlyTheTreesShards(t *testing.T) {
	unknown := live(lanH, "desk.unknown")
	if unknown.Code != http.StatusOK || unknown.Body.String() != "[\"open\",[]]\n" {
		t.Fatalf("unknown: %d %q", unknown.Code, unknown.Body)
	}
	sameAnswer(t, "other tree", live(lanH, "desk.photos"), unknown)
	sameAnswer(t, "not live", live(lanH, "lan.list"), unknown)
	sameAnswer(t, "not live on web", live(webH, "web.clock"), unknown)
}

// Scenario "Upload on the phone listener": a procedure served by the LAN
// handler invalidates the desktop tree's live shard, and the desktop
// handler's connection gets the frame.
func TestLiveInvalidationReachesEveryTree(t *testing.T) {
	lan.Uploaded = func() { ui.Invalidate(web.Photos) }
	t.Cleanup(func() { lan.Uploaded = func() {} })
	// Behind ui.Hosts, as a listener should be: a plain HTTP request
	// without it would take the warning TestPlainHTTPReported expects.
	desktop := httptest.NewUnstartedServer(nil)
	desktop.Config.Handler = ui.Hosts(webH, desktop.Listener.Addr().String())
	desktop.Start()
	defer desktop.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	r, _ := http.NewRequestWithContext(ctx, http.MethodPost, desktop.URL+"/_templstack/live", strings.NewReader(`{"shards":{"desk.photos":0}}`))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	runtimeRequest(r)
	res, err := desktop.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	lines := make(chan string, 10)
	go func() {
		scanner := bufio.NewScanner(res.Body)
		for scanner.Scan() {
			lines <- scanner.Text()
		}
	}()
	next := func() string {
		select {
		case line := <-lines:
			return line
		case <-time.After(5 * time.Second):
			t.Fatal("no frame")
			return ""
		}
	}
	if line := next(); line != `["open",["desk.photos"]]` {
		t.Fatalf("open %s", line)
	}
	// The refresh of generation 0, unless it is the current one, and the
	// rate interval of the first frame.
	for end := time.After(150 * time.Millisecond); ; {
		select {
		case <-lines:
			continue
		case <-end:
		}
		break
	}
	if rw := call(lanH, "lan.upload", nil); rw.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", rw.Code, rw.Body)
	}
	if line := next(); !strings.HasPrefix(line, `["refresh","desk.photos",`) {
		t.Errorf("frame %s", line)
	}
}
