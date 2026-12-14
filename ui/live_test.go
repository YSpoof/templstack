package ui

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// asProduction makes the program neither a test binary nor in development
// mode for the rest of the test.
func asProduction(t *testing.T) {
	t.Helper()
	setDev(t, false)
	old := inTest
	inTest = func() bool { return false }
	t.Cleanup(func() { inTest = old })
}

// Scenario "Development mode", and the same in a test binary.
func TestLiveMisuseDevelopment(t *testing.T) {
	setDev(t, true)
	mustPanic(t, "development", func() { Invalidate(shardNone) }, "uiShardTest.none", "ui.Live")
	setDev(t, false)
	mustPanic(t, "test binary", func() { Invalidate(shardNone) }, "uiShardTest.none", "ui.Live")
	mustPanic(t, "never created", func() { Invalidate(Shard0{name: "x.never"}) }, "x.never", "ui.Live")
}

// Scenario "Production job goroutine": two calls on an error path, one
// error logged, the hook told once with kind live and a nil request.
func TestLiveMisuseProduction(t *testing.T) {
	asProduction(t)
	logged := captureCallLog(t)
	var mu sync.Mutex
	var requests []*http.Request
	var told []Failure
	hookTo(t, func(r *http.Request, f Failure) {
		mu.Lock()
		defer mu.Unlock()
		requests, told = append(requests, r), append(told, f)
	})
	misused.Delete("uiShardTest.plain")
	done := make(chan struct{})
	go func() { // a job's goroutine, without a request
		defer close(done)
		Invalidate(shardPlain)
		Invalidate(shardPlain)
	}()
	<-done
	if n := strings.Count(logged.String(), "is not live"); n != 1 {
		t.Errorf("%d log lines: %s", n, logged)
	}
	mu.Lock()
	defer mu.Unlock()
	wantFailures(t, "hook", told, Failure{Kind: "live", Name: "uiShardTest.plain", Status: 0})
	if len(requests) != 1 || requests[0] != nil || told[0].Err == nil {
		t.Errorf("hook told with requests %v, %+v", requests, told)
	}
}

// A hook that dereferences the request panics for kind live: the panic is
// recovered and logged, and the program goes on.
func TestLiveMisuseHookPanics(t *testing.T) {
	asProduction(t)
	logged := captureCallLog(t)
	hookTo(t, func(r *http.Request, f Failure) { _ = r.URL })
	misused.Delete("uiShardTest.struct")
	Invalidate(shardStruct)
	if !strings.Contains(logged.String(), "error hook panicked") {
		t.Errorf("log: %s", logged)
	}
}

// Scenario "Per-visitor live shard": one warning names the shard, in
// development mode only.
func TestLiveSession(t *testing.T) {
	logged := captureCallLog(t)
	sessionWarned.Delete("uiLiveTest.session")
	local := func(r *http.Request) { r.Host = "localhost" }
	setDev(t, false)
	postShardTo(Assets(), "uiLiveTest.session", emptyShardBody, local)
	if strings.Contains(logged.String(), "uiLiveTest.session") {
		t.Errorf("warned outside development: %s", logged)
	}
	setDev(t, true)
	for range 3 {
		if rw := postShardTo(Assets(), "uiLiveTest.session", emptyShardBody, local); rw.Code != http.StatusOK {
			t.Fatalf("%d %s", rw.Code, rw.Body)
		}
	}
	if n := strings.Count(logged.String(), "uiLiveTest.session"); n != 1 {
		t.Errorf("%d warnings: %s", n, logged)
	}
	if strings.Contains(logged.String(), "uiLiveTest.public") {
		t.Error("a shard that reads no session was named")
	}
	sessionWarned.Delete("uiShardTest.request")
	postShardTo(Assets(), "uiShardTest.request", emptyShardBody, local) // not live
	if strings.Contains(logged.String(), "uiShardTest.request") {
		t.Error("a shard that is not live was named")
	}
}

// Scenario "Guarded shard after sign-out" (task 5.2): the frame of an
// invalidation reaches a connection kept while signed in; the shard
// request the page then sends is answered by the middleware, and none of
// the shard's content reaches it.
func TestLiveSignOut(t *testing.T) {
	withLiveTimes(t, time.Hour, time.Hour)
	var seen []string
	var mu sync.Mutex
	withChain(t, "uiLiveTest.guarded", signInChain(&seen, &mu))
	server := liveServer(t)
	signedIn := func(r *http.Request) { r.Header.Set("X-User", "ann") }
	c := connect(t, server, liveBody("uiLiveTest.guarded"), signedIn)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.guarded"]]` {
		t.Fatalf("open %s", line)
	}
	// The session ends; the connection lives until its maximum age.
	Invalidate(liveGuarded)
	line := c.next(t, 5*time.Second)
	if !strings.HasPrefix(line, `["refresh","uiLiveTest.guarded",`) || strings.Contains(line, "secret") {
		t.Fatalf("frame %s", line)
	}
	r, _ := http.NewRequestWithContext(context.Background(), http.MethodPost, server.URL+shardPath+"uiLiveTest.guarded", strings.NewReader(emptyShardBody))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	res, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode != http.StatusUnauthorized || strings.Contains(string(body), "secret") {
		t.Errorf("shard request after sign-out: %d %s", res.StatusCode, body)
	}
}
