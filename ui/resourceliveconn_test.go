package ui

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// The live resources of the connection's tests: one open to all, one
// behind a chain, one per account, one that is not live.
var (
	connResOpen = NewResource0("uiLiveResConn.open", func(cx *Cx) (int, error) { return 1, nil }, Live())
	_           = NewResource0("uiLiveResConn.guarded", func(cx *Cx) (int, error) { return 2, nil }, Live())
	connResMine = NewResource0("uiLiveResConn.mine", func(cx *Cx) (int, error) { return 3, nil }, Live(Audience(testAccountOf)))
	_           = NewResource0("uiLiveResConn.plain", func(cx *Cx) (int, error) { return 4, nil })
)

// resourcesBody lists no shard and the resources, each with gen, or with
// its generation now for audience when gen is negative.
func resourcesBody(gen int64, audience string, names ...string) string {
	var parts []string
	for _, name := range names {
		g := uint64(gen)
		if gen < 0 {
			g = hub.generationFor(liveResourceKey(name), audience)
		}
		parts = append(parts, fmt.Sprintf("%q:%d", name, g))
	}
	return `{"shards":{},"resources":{` + strings.Join(parts, ",") + `}}`
}

// The open frame names the resources kept last; an invalidation writes a
// resource frame to their listeners, and a shard of the same name is
// apart.
func TestLiveResourceConnect(t *testing.T) {
	time.Sleep(2 * liveFrameEvery) // a trailing frame of an earlier test fires first
	server := liveServer(t)
	body := fmt.Sprintf(`{"shards":{"uiLiveResTest.same":%d},"resources":{"uiLiveResTest.same":%d,"uiLiveResConn.open":%d}}`,
		hub.generation("uiLiveResTest.same"), hub.generation(liveResourceKey("uiLiveResTest.same")), hub.generation(liveResourceKey("uiLiveResConn.open")))
	c := connect(t, server, body, nil)
	if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",["uiLiveResTest.same"],[],30000,"ID",["uiLiveResConn.open","uiLiveResTest.same"]]` {
		t.Fatalf("open frame %s", line)
	}
	Invalidate(liveResSame)
	if line, want := c.next(t, 5*time.Second), fmt.Sprintf(`["resource","uiLiveResTest.same",%d]`, hub.generation(liveResourceKey("uiLiveResTest.same"))); line != want {
		t.Errorf("frame %s, want %s", line, want)
	}
	Invalidate(liveShardSame)
	if line, want := c.next(t, 5*time.Second), fmt.Sprintf(`["refresh","uiLiveResTest.same",%d]`, hub.generation("uiLiveResTest.same")); line != want {
		t.Errorf("frame %s, want %s", line, want)
	}
	c.nothingWithin(t, 300*time.Millisecond)
}

// A resource its chain refuses, one that is not live, an unknown name and
// a shard's name are left out alike; the chain runs once, with an empty
// body at the resource's path; signed in, the resource is kept.
func TestLiveResourceWhoMayListen(t *testing.T) {
	var seen []string
	var mu sync.Mutex
	withResourceChain(t, "uiLiveResConn.guarded", signInChain(&seen, &mu))
	server := liveServer(t)
	c := connect(t, server, resourcesBody(-1, "", "uiLiveResConn.open", "uiLiveResConn.guarded", "uiLiveResConn.plain", "x.unknown", "uiLiveTest.public"), nil)
	if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",[],[],30000,"ID",["uiLiveResConn.open"]]` {
		t.Errorf("open frame %s", line)
	}
	mu.Lock()
	if len(seen) != 1 || seen[0] != resourcePath+"uiLiveResConn.guarded 0" {
		t.Errorf("the chain saw %q", seen)
	}
	mu.Unlock()
	c = connect(t, server, resourcesBody(-1, "", "uiLiveResConn.guarded"), func(r *http.Request) { r.Header.Set("X-User", "ann") })
	if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",[],[],30000,"ID",["uiLiveResConn.guarded"]]` {
		t.Errorf("signed in: %s", line)
	}
}

// A page that lists a resource with another generation than the current
// one gets one resource frame after the open frame, and no more.
func TestLiveResourceStaleAtConnect(t *testing.T) {
	server := liveServer(t)
	c := connect(t, server, resourcesBody(0, "", "uiLiveResConn.open"), nil)
	if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",[],[],30000,"ID",["uiLiveResConn.open"]]` {
		t.Fatalf("open frame %s", line)
	}
	if line, want := c.next(t, 5*time.Second), fmt.Sprintf(`["resource","uiLiveResConn.open",%d]`, hub.generation(liveResourceKey("uiLiveResConn.open"))); line != want {
		t.Errorf("frame %s, want %s", line, want)
	}
	c.nothingWithin(t, 300*time.Millisecond)
}

// A body without resources gets the open frame of five elements; one with
// an empty object gets the sixth, empty.
func TestLiveResourceOpenFrameForm(t *testing.T) {
	server := liveServer(t)
	c := connect(t, server, liveBody("uiLiveTest.public"), nil)
	if line := c.next(t, 5*time.Second); line != `["open",["uiLiveTest.public"],[],30000,"ID"]` {
		t.Errorf("without resources: %s", line)
	}
	c = connect(t, server, fmt.Sprintf(`{"shards":{"uiLiveTest.public":%d},"resources":{}}`, hub.generation("uiLiveTest.public")), nil)
	if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",["uiLiveTest.public"],[],30000,"ID",[]]` {
		t.Errorf("with none: %s", line)
	}
}

// The 64 names of a connection count shards, resources and events
// together.
func TestLiveResourceNameLimit(t *testing.T) {
	server := liveServer(t)
	body := func(shards, resources, events int) string {
		var s, r, e []string
		for i := range shards {
			s = append(s, fmt.Sprintf(`"s.%d":0`, i))
		}
		for i := range resources {
			r = append(r, fmt.Sprintf(`"r.%d":0`, i))
		}
		for i := range events {
			e = append(e, fmt.Sprintf(`"e:%d"`, i))
		}
		return `{"shards":{` + strings.Join(s, ",") + `},"resources":{` + strings.Join(r, ",") + `},"events":[` + strings.Join(e, ",") + `]}`
	}
	status := func(b string) int {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		res, err := server.Client().Do(liveRequest(ctx, server.URL, b, nil))
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		return res.StatusCode
	}
	if got := status(body(30, 30, 5)); got != http.StatusBadRequest {
		t.Errorf("65 names: %d", got)
	}
	if got := status(body(0, 65, 0)); got != http.StatusBadRequest {
		t.Errorf("65 resources: %d", got)
	}
	if got := status(body(30, 30, 4)); got != http.StatusOK {
		t.Errorf("64 names: %d", got)
	}
	for _, bad := range []string{`{"shards":{},"resources":[]}`, `{"shards":{},"resources":{"a":-1}}`, `{"shards":{},"resources":{"a":1,"a":2}}`, `{"resources":{}}`} {
		if got := status(bad); got != http.StatusBadRequest {
			t.Errorf("%s: %d", bad, got)
		}
	}
}

// InvalidateFor reaches the connection of its audience only; the audience
// is the resource's at connect, by its chain's context.
func TestLiveResourceAudienceServe(t *testing.T) {
	withResourceChain(t, "uiLiveResConn.mine", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), testAccountKey{}, r.Header.Get("X-Account"))))
		})
	})
	server := liveServer(t)
	conns := map[string]*liveConnection{}
	for _, account := range []string{"r1", "r2"} {
		c := connect(t, server, resourcesBody(-1, account, "uiLiveResConn.mine"), as(account))
		if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",[],[],30000,"ID",["uiLiveResConn.mine"]]` {
			t.Fatalf("%s: open %s", account, line)
		}
		conns[account] = c
	}
	InvalidateFor(connResMine, "r1")
	if line, want := conns["r1"].next(t, 5*time.Second), fmt.Sprintf(`["resource","uiLiveResConn.mine",%d]`, hub.generationFor(liveResourceKey("uiLiveResConn.mine"), "r1")); line != want {
		t.Errorf("r1: %s, want %s", line, want)
	}
	conns["r2"].nothingWithin(t, 300*time.Millisecond)
}

// A names update that adds a resource whose generation moved writes its
// frame after the names frame, which names the resources as the update's
// body listed them; an update without resources writes five elements.
func TestLiveResourceNamesUpdate(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	c, id := openRaw(t, server, liveBody("uiLiveTest.public"), nil)
	body := fmt.Sprintf(`{"conn":%q,"token":%q,"shards":{},"resources":{"uiLiveResConn.open":0}}`, id, namesToken)
	if res := postNames(t, server, body, nil); res.StatusCode != http.StatusNoContent {
		t.Fatalf("update: %d", res.StatusCode)
	}
	if line := c.next(t, 5*time.Second); line != `["names",[],[],30000,"`+namesToken+`",["uiLiveResConn.open"]]` {
		t.Fatalf("names frame %s", line)
	}
	if line, want := c.next(t, 5*time.Second), fmt.Sprintf(`["resource","uiLiveResConn.open",%d]`, hub.generation(liveResourceKey("uiLiveResConn.open"))); line != want {
		t.Errorf("frame %s, want %s", line, want)
	}
	Invalidate(connResOpen)
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["resource","uiLiveResConn.open",`) {
		t.Errorf("after the update: %s", line)
	}
	body = fmt.Sprintf(`{"conn":%q,"token":%q,"shards":{}}`, id, namesToken)
	if res := postNames(t, server, body, nil); res.StatusCode != http.StatusNoContent {
		t.Fatalf("second update: %d", res.StatusCode)
	}
	if line := c.next(t, 5*time.Second); line != `["names",[],[],30000,"`+namesToken+`"]` {
		t.Errorf("names frame without resources %s", line)
	}
}
