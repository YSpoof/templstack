package ui

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"
)

// The names of the tests of an update of a connection's names: a live
// shard and a server event that only the old names, only the new names, or
// both keep, and a restarting stream that counts its starts.
var (
	namesOld       = NewEvent("uiNamesTest:old")
	namesNew       = NewEvent("uiNamesTest:new")
	namesBoth      = NewEvent("uiNamesTest:both")
	namesOldShard  = NewShard0("uiNamesTest.old", func() templ.Component { return text("<p>old</p>") }, Live())
	namesNewShard  = NewShard0("uiNamesTest.new", func() templ.Component { return text("<p>new</p>") }, Live())
	namesBothShard = NewShard0("uiNamesTest.both", func() templ.Component { return text("<p>both</p>") }, Live())

	namesStarts atomic.Int32
	namesTick   = make(chan int)
	namesEnded  = make(chan struct{}, 8)
	_           = NewStream0("uiNamesTest.ticks", func(cx *Cx, send func(int) error) error {
		namesStarts.Add(1)
		defer func() { namesEnded <- struct{}{} }()
		if err := send(0); err != nil {
			return err
		}
		for {
			select {
			case <-cx.Done():
				return nil
			case n := <-namesTick:
				if err := send(n); err != nil {
					return err
				}
			}
		}
	}, StreamLimits{Duration: NoLimit, Values: NoLimit}, Restart)
)

// namesToken is the token of the tests' updates.
const namesToken = "upd0123456789abcdefABC"

// namesBody lists the shards, each with its generation now, and the
// events, for the connection conn with namesToken; "" leaves both out.
func namesBody(conn string, shards []string, events ...string) string {
	var parts []string
	for _, name := range shards {
		parts = append(parts, fmt.Sprintf("%q:%d", name, hub.generation(name)))
	}
	body := `"shards":{` + strings.Join(parts, ",") + `}`
	if len(events) > 0 {
		body += `,"events":["` + strings.Join(events, `","`) + `"]`
	}
	if conn != "" {
		body = `"conn":"` + conn + `","token":"` + namesToken + `",` + body
	}
	return "{" + body + "}"
}

// postNames sends an update of a connection's names with body to server,
// with the headers the runtime sends; edit changes it first.
func postNames(t *testing.T, server *httptest.Server, body string, edit func(r *http.Request)) *http.Response {
	t.Helper()
	r, _ := http.NewRequest(http.MethodPost, server.URL+namesPath, strings.NewReader(body))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if edit != nil {
		edit(r)
	}
	res, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	return res
}

// Requirement "Names changed in place": the update answers 204 and the
// connection writes the names frame, with the bound of the new names;
// after it, the frames of the new names and none of the old.
func TestLiveNamesInPlace(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.old"}, "uiNamesTest:old", "uiNamesTest:both"), nil)
	res := postNames(t, server, namesBody(id, []string{"uiNamesTest.new"}, "uiNamesTest:both", "uiEventTest:guarded"), nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("update: %d", res.StatusCode)
	}
	if line := c.next(t, 5*time.Second); line != `["names",["uiNamesTest.new"],["uiEventTest:guarded","uiNamesTest:both"],4000,"upd0123456789abcdefABC"]` {
		t.Fatalf("names frame %s", line)
	}
	Emit(namesOld, "old")
	Emit(namesBoth, "both")
	Invalidate(namesOldShard)
	Invalidate(namesNewShard)
	// The connection writes the refreshes it found before the events.
	got := []string{c.next(t, 5*time.Second), c.next(t, 5*time.Second)}
	slices.Sort(got)
	if !strings.HasPrefix(got[1], `["refresh","uiNamesTest.new",`) || got[0] != `["event","uiNamesTest:both","both"]` {
		t.Errorf("after the names frame: %q", got)
	}
	c.nothingWithin(t, 200*time.Millisecond)
}

// Scenario "Update re-checked": every name of the new set passes the tree
// check and its own chain again, the kept ones' too; a name its chain
// refuses is left out, as at the open.
func TestLiveNamesRechecked(t *testing.T) {
	setDev(t, false)
	var mu sync.Mutex
	var seen []string
	withItemChain(t, shardEndpoint.key, "uiNamesTest.new", signInChain(&seen, &mu))
	withItemChain(t, eventKey, "uiNamesTest:both", signInChain(&seen, &mu))
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:both"), func(r *http.Request) { r.Header.Set("X-User", "ana") })
	res := postNames(t, server, namesBody(id, []string{"uiNamesTest.new"}, "uiNamesTest:both", "x:never"), nil)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("update: %d", res.StatusCode)
	}
	if line := c.next(t, 5*time.Second); line != `["names",[],[],30000,"upd0123456789abcdefABC"]` {
		t.Errorf("signed out: %s", line)
	}
	res = postNames(t, server, namesBody(id, []string{"uiNamesTest.new"}, "uiNamesTest:both"), func(r *http.Request) { r.Header.Set("X-User", "ana") })
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("update: %d", res.StatusCode)
	}
	if line := c.next(t, 5*time.Second); line != `["names",["uiNamesTest.new"],["uiNamesTest:both"],30000,"upd0123456789abcdefABC"]` {
		t.Errorf("signed in: %s", line)
	}
	mu.Lock()
	defer mu.Unlock()
	if want := []string{eventPath + "uiNamesTest:both 0", shardPath + "uiNamesTest.new 0", eventPath + "uiNamesTest:both 0", shardPath + "uiNamesTest.new 0", eventPath + "uiNamesTest:both 0"}; !slices.Equal(seen, want) {
		t.Errorf("chains ran for %q, want %q", seen, want)
	}
}

// Requirement "Update refused": 409 for a connection unknown, of another
// session or of none when it had one; the request checks and the body's
// form as a connection's; the connection's names unchanged.
func TestLiveNamesRefused(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), withSession(plantedToken))
	good := namesBody(id, nil, "uiNamesTest:new")
	var many []string
	for i := range liveMaxNames + 1 {
		many = append(many, fmt.Sprintf("x:n%d", i))
	}
	for _, tc := range []struct {
		what, body string
		edit       func(r *http.Request)
		status     int
	}{
		{"unknown connection", namesBody("AAAAAAAAAAAAAAAAAAAAAA", nil, "uiNamesTest:new"), withSession(plantedToken), http.StatusConflict},
		{"another session", good, withSession(strings.Repeat("B", 43)), http.StatusConflict},
		{"no session", good, nil, http.StatusConflict},
		{"short id", namesBody(id[1:], nil, "uiNamesTest:new"), withSession(plantedToken), http.StatusBadRequest},
		{"no id", namesBody("", nil, "uiNamesTest:new"), withSession(plantedToken), http.StatusBadRequest},
		{"id twice", `{"conn":"` + id + `","conn":"` + id + `","shards":{}}`, withSession(plantedToken), http.StatusBadRequest},
		{"no shards", `{"conn":"` + id + `","token":"` + namesToken + `"}`, withSession(plantedToken), http.StatusBadRequest},
		{"no token", `{"conn":"` + id + `","shards":{}}`, withSession(plantedToken), http.StatusBadRequest},
		{"short token", `{"conn":"` + id + `","token":"` + namesToken[1:] + `","shards":{}}`, withSession(plantedToken), http.StatusBadRequest},
		{"token of another form", `{"conn":"` + id + `","token":"` + namesToken[1:] + `+","shards":{}}`, withSession(plantedToken), http.StatusBadRequest},
		{"65 names", namesBody(id, nil, many...), withSession(plantedToken), http.StatusBadRequest},
		{"over 64 KiB", `{"conn":"` + id + `","shards":{},"events":["` + strings.Repeat("x", liveMaxBody) + `"]}`, withSession(plantedToken), http.StatusRequestEntityTooLarge},
		{"GET", good, func(r *http.Request) { withSession(plantedToken)(r); r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"no header", good, func(r *http.Request) { withSession(plantedToken)(r); r.Header.Del("X-Templstack-Request") }, http.StatusForbidden},
		{"cross-site", good, func(r *http.Request) { withSession(plantedToken)(r); r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"other build", good, func(r *http.Request) { withSession(plantedToken)(r); r.Header.Set(pageHeader, "b1") }, http.StatusPreconditionFailed},
		{"not JSON", good, func(r *http.Request) { withSession(plantedToken)(r); r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
	} {
		if res := postNames(t, server, tc.body, tc.edit); res.StatusCode != tc.status {
			t.Errorf("%s: %d, want %d", tc.what, res.StatusCode, tc.status)
		}
	}
	Emit(namesNew, "new")
	Emit(namesOld, "old")
	if line := c.next(t, 5*time.Second); line != `["event","uiNamesTest:old","old"]` {
		t.Errorf("after the refusals: %s", line)
	}
	// The id names an update's connection only.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	for _, body := range []string{`{"conn":"` + id + `","shards":{}}`, `{"token":"` + namesToken + `","shards":{}}`} {
		res, err := server.Client().Do(liveRequest(ctx, server.URL, body, nil))
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		if res.StatusCode != http.StatusBadRequest {
			t.Errorf("%s on a connection's request: %d", body, res.StatusCode)
		}
	}
}

// Scenario "Second update while one is checked": 409; once the first
// applied, a new one is checked.
func TestLiveNamesOneAtATime(t *testing.T) {
	setDev(t, false)
	entered, release := make(chan struct{}, 1), make(chan struct{})
	withItemChain(t, eventKey, "uiNamesTest:new", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			select {
			case entered <- struct{}{}:
			default:
			}
			<-release
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), nil)
	first := make(chan int, 1)
	go func() { first <- postNames(t, server, namesBody(id, nil, "uiNamesTest:new"), nil).StatusCode }()
	<-entered
	if status := postNames(t, server, namesBody(id, nil, "uiNamesTest:both"), nil).StatusCode; status != http.StatusConflict {
		t.Errorf("second update: %d", status)
	}
	close(release)
	if status := <-first; status != http.StatusNoContent {
		t.Errorf("first update: %d", status)
	}
	if line := c.next(t, 5*time.Second); line != `["names",[],["uiNamesTest:new"],30000,"upd0123456789abcdefABC"]` {
		t.Errorf("names frame %s", line)
	}
	if status := postNames(t, server, namesBody(id, nil, "uiNamesTest:both"), nil).StatusCode; status != http.StatusNoContent {
		t.Errorf("update after the first applied: %d", status)
	}
	if line := c.next(t, 5*time.Second); line != `["names",[],["uiNamesTest:both"],30000,"upd0123456789abcdefABC"]` {
		t.Errorf("names frame %s", line)
	}
}

// A chain that aborts the handler (http.ErrAbortHandler) during an update's
// checks leaves the connection free for the next update.
func TestLiveNamesAbortedChecks(t *testing.T) {
	setDev(t, false)
	var abort atomic.Bool
	abort.Store(true)
	withItemChain(t, eventKey, "uiNamesTest:new", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			if abort.Load() {
				panic(http.ErrAbortHandler)
			}
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), nil)
	r, _ := http.NewRequest(http.MethodPost, server.URL+namesPath, strings.NewReader(namesBody(id, nil, "uiNamesTest:new")))
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Templstack-Request", "1")
	r.Header.Set("Sec-Fetch-Site", "same-origin")
	if res, err := server.Client().Do(r); err == nil {
		res.Body.Close()
		t.Fatalf("an aborted update answered %d", res.StatusCode)
	}
	abort.Store(false)
	if status := postNames(t, server, namesBody(id, nil, "uiNamesTest:new"), nil).StatusCode; status != http.StatusNoContent {
		t.Fatalf("the update after an aborted one: %d", status)
	}
	if line := c.next(t, 5*time.Second); !strings.HasPrefix(line, `["names",[],["uiNamesTest:new"],30000`) {
		t.Errorf("names frame %s", line)
	}
}

// Scenario "Update token": the names frame carries the token of the update
// it ends, so another update's frame, also one of the same connection,
// never ends the page's; the shared table's update and frame.
func TestLiveNamesToken(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), nil)
	for _, token := range []string{"AAAAAAAAAAAAAAAAAAAAAA", "foreign_-update9876543"} {
		body := `{"conn":"` + id + `","token":"` + token + `","shards":{},"events":["uiNamesTest:new"]}`
		if status := postNames(t, server, body, nil).StatusCode; status != http.StatusNoContent {
			t.Fatalf("update: %d", status)
		}
		if line := c.next(t, 5*time.Second); line != `["names",[],["uiNamesTest:new"],30000,"`+token+`"]` {
			t.Errorf("names frame %s", line)
		}
	}
	var table struct {
		LiveUpdate struct {
			Conn           string `json:"conn"`
			Token          string `json:"token"`
			Frame          string `json:"frame"`
			ResourcesFrame string `json:"resourcesFrame"`
		} `json:"liveUpdate"`
	}
	data, err := os.ReadFile("../browser/testdata/shards.json")
	if err == nil {
		err = json.Unmarshal(data, &table)
	}
	if err != nil {
		t.Fatal(err)
	}
	u := table.LiveUpdate
	body, err := readLiveBody(strings.NewReader(`{"conn":"`+u.Conn+`","token":"`+u.Token+`","shards":{"tool.cards":1}}`), true)
	if err != nil || body.token != u.Token || body.conn != u.Conn {
		t.Errorf("the table's update: %+v %v", body, err)
	}
	if frame := keptFrame(liveFrameNames, []string{"tool.cards"}, nil, u.Token, false); string(frame) != u.Frame+"\n" {
		t.Errorf("names frame %s, the table's %s", frame, u.Frame)
	}
	if frame := keptFrame(liveFrameNames, []string{"@queue.rows", "tool.cards"}, nil, u.Token, true); string(frame) != u.ResourcesFrame+"\n" {
		t.Errorf("names frame with resources %s, the table's %s", frame, u.ResourcesFrame)
	}
}

// Scenario "Session ended by the update's checks": the answer tells the
// page to connect again, and the connection ends with ["reconnect"].
func TestLiveNamesSessionEnded(t *testing.T) {
	setDev(t, false)
	withItemChain(t, eventKey, "uiNamesTest:new", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			EndSession(r.Context())
			next.ServeHTTP(rw, r)
		})
	})
	server := liveServer(t)
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), withSession(plantedToken))
	res := postNames(t, server, namesBody(id, nil, "uiNamesTest:new"), withSession(plantedToken))
	if res.Header.Get(liveSessionHeader) != "reconnect" {
		t.Errorf("answer %d %v", res.StatusCode, res.Header)
	}
	line := c.next(t, 5*time.Second)
	if strings.HasPrefix(line, `["names",`) { // applied before the session's end reached it
		line = c.next(t, 5*time.Second)
	}
	if line != `["reconnect"]` {
		t.Errorf("%s, want the reconnect frame", line)
	}
}

// Scenario "Stream across an update": an attached stream keeps its run
// across two updates, its values go on under its id, and the connection's
// end still ends it.
func TestLiveNamesKeepStreams(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	starts := namesStarts.Load()
	c, id := openRaw(t, server, namesBody("", nil, "uiNamesTest:old"), nil)
	wantAttach(t, "attach", attachTo(t, server, "uiNamesTest.ticks", `[]`, id+".1", nil), http.StatusOK, attachAttached)
	for _, want := range []string{`["attach",1,"i"]`, `["value",1,"0"]`} {
		if line := c.next(t, 5*time.Second); line != want {
			t.Fatalf("%s, want %s", line, want)
		}
	}
	for _, events := range [][]string{{"uiNamesTest:new"}, {"uiNamesTest:both"}} {
		if status := postNames(t, server, namesBody(id, nil, events...), nil).StatusCode; status != http.StatusNoContent {
			t.Fatalf("update: %d", status)
		}
		if line := c.next(t, 5*time.Second); line != `["names",[],["`+events[0]+`"],30000,"upd0123456789abcdefABC"]` {
			t.Fatalf("names frame %s", line)
		}
	}
	namesTick <- 7
	if line := c.next(t, 5*time.Second); line != `["value",1,"7"]` {
		t.Errorf("%s after the updates", line)
	}
	if n := namesStarts.Load() - starts; n != 1 || streamsOf(id) != 1 {
		t.Errorf("%d starts, %d streams held", n, streamsOf(id))
	}
	c.cancel()
	select {
	case <-namesEnded:
	case <-time.After(5 * time.Second):
		t.Error("the connection's end did not end the stream")
	}
}

// The hub's side: claim refuses an unknown connection, another session,
// an ended one and one whose update is checked or not yet applied; take
// writes the old names' work, then the names frame; a name kept for the
// same audience keeps its listener entries, the others move; a shard
// whose generation the page does not have is marked after the frame,
// unless a refresh before it told the page.
func TestLiveNamesHub(t *testing.T) {
	h, _ := fakeHub()
	c := h.register(liveKept{names: map[string]uint64{"x.s": 0, "x.old": 0, "x.aud": 0}, audiences: map[string]string{"x.aud": "a1"},
		events: map[string]string{"x:both": "a1", "x:old": ""}, session: "s1", w: &liveWriter{}})
	<-c.wake
	h.take(c)
	aud, both, shared := h.names["x.aud"].audiences["a1"], h.events["x:both"].audiences["a1"], h.names["x.s"]
	for what, got := range map[string]*liveConn{"another session": h.claim(c.id, "s2"), "unknown": h.claim("AAAAAAAAAAAAAAAAAAAAAA", "s1")} {
		if got != nil {
			t.Errorf("%s: claimed", what)
		}
	}
	if h.claim(c.id, "s1") != c || h.claim(c.id, "s1") != nil {
		t.Fatal("claim while checked")
	}
	seen := h.generation("x.s")
	h.invalidate("x.s")
	h.emit("x:old", "", "o")
	h.emit("x:both", "", "b")
	if !h.rename(c, liveKept{names: map[string]uint64{"x.s": seen, "x.aud": h.generationFor("x.aud", "a1"), "x.new": 0},
		audiences: map[string]string{"x.aud": "a1"}, events: map[string]string{"x:both": "a1", "x:new": ""}, listed: 6, token: namesToken}) {
		t.Fatal("rename refused")
	}
	if h.claim(c.id, "s1") != nil {
		t.Error("claimed with an update not yet applied")
	}
	<-c.wake
	work := h.take(c)
	if want := []liveRefresh{{"x.s", h.generation("x.s")}}; !slices.Equal(work.refreshes, want) || len(work.events) != 2 {
		t.Errorf("work before the names frame: %v %q", work.refreshes, work.events)
	}
	if string(work.names) != `["names",["x.aud","x.new","x.s"],["x:both","x:new"],30000,"upd0123456789abcdefABC"]`+"\n" {
		t.Errorf("names frame %q", work.names)
	}
	// The count of names listed serves the open frame's checks alone.
	if !reflect.DeepEqual(c.pending, map[string]bool{"x.new": true}) || c.listed != 0 {
		t.Errorf("marked after the frame %v, listed %d", c.pending, c.listed)
	}
	_, inAud := aud.conns[c]
	_, inShared := shared.conns[c]
	_, inNew := h.events["x:new"].all[c]
	if h.names["x.aud"].audiences["a1"] != aud || reflect.ValueOf(h.events["x:both"].audiences["a1"]).UnsafePointer() != reflect.ValueOf(both).UnsafePointer() || !inAud || !inShared || !inNew {
		t.Error("a kept name's listener entries were not kept")
	}
	if _, old := h.names["x.old"].conns[c]; old || h.events["x:old"] != nil {
		t.Error("a dropped name still listened")
	}
	h.emit("x:old", "", "o")
	h.emit("x:new", "", "n")
	if work := h.take(c); len(work.events) != 1 || work.names != nil {
		t.Errorf("after the frame: %q %q", work.events, work.names)
	}
	// Ended before its claim, or during its checks.
	kicked := h.register(liveKept{session: "s1", w: &liveWriter{}})
	h.mu.Lock()
	kicked.end("lost")
	h.mu.Unlock()
	released := h.register(liveKept{w: &liveWriter{}})
	if h.claim(kicked.id, "s1") != nil || h.claim(released.id, "") != released {
		t.Fatal("claims")
	}
	h.conns = 3
	h.release(released)
	if h.rename(released, liveKept{}) {
		t.Error("renamed a released connection")
	}
	h.release(c)
	h.release(kicked)
	if len(h.events) != 0 || len(h.names["x.aud"].audiences) != 0 || len(h.byID) != 0 {
		t.Errorf("left after the releases: %v %v %v", h.events, h.names["x.aud"].audiences, h.byID)
	}
}

// Scenario "Exact cut": events and invalidations of names only the old set
// keeps, only the new set keeps, and both keep, race an update; nothing of
// an old-only name follows the names frame, nothing of a new-only name
// precedes it, the old-only events are a prefix of the emitted ones, the
// new-only a suffix, and each shared event arrives exactly once.
func TestLiveNamesExactCut(t *testing.T) {
	setDev(t, false)
	server := liveServer(t)
	const emits = 60
	for range 3 {
		c, id := openRaw(t, server, namesBody("", []string{"uiNamesTest.old", "uiNamesTest.both"}, "uiNamesTest:old", "uiNamesTest:both"), nil)
		var mu sync.Mutex
		var lines []string
		collected := make(chan struct{})
		go func() {
			defer close(collected)
			for line := range c.lines {
				mu.Lock()
				lines = append(lines, line)
				mu.Unlock()
			}
		}()
		var wg sync.WaitGroup
		wg.Go(func() {
			for i := range emits {
				detail := strconv.Itoa(i)
				Emit(namesOld, detail)
				Emit(namesNew, detail)
				Emit(namesBoth, detail)
				Invalidate(namesOldShard)
				Invalidate(namesNewShard)
				Invalidate(namesBothShard)
				time.Sleep(time.Millisecond)
			}
		})
		wg.Go(func() {
			time.Sleep(15 * time.Millisecond)
			if status := postNames(t, server, namesBody(id, []string{"uiNamesTest.new", "uiNamesTest.both"}, "uiNamesTest:new", "uiNamesTest:both"), nil).StatusCode; status != http.StatusNoContent {
				t.Errorf("update: %d", status)
			}
		})
		wg.Wait()
		Emit(namesBoth, "end")
		last := `["event","uiNamesTest:both","end"]`
		for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(10 * time.Millisecond) {
			mu.Lock()
			done := slices.Contains(lines, last)
			mu.Unlock()
			if done || time.Now().After(deadline) {
				break
			}
		}
		c.cancel()
		<-collected
		checkCut(t, lines, emits)
	}
}

// Scenario "Exact cut" with the work of both sets waiting: the writer
// blocks on a frame while frames of the old names are queued and marked,
// an update is checked, and more come; once it writes again, the old
// work comes first, then the names frame, then the refresh of a new name
// the page has not seen; a shared shard refreshed before the frame is not
// refreshed again. In a bubble.
func TestLiveNamesCutBlocked(t *testing.T) {
	liveBubble(t, func(t *testing.T) {
		gate := make(chan struct{})
		c := openBlocking(gate, namesBody("", []string{"uiNamesTest.old", "uiNamesTest.both"}, "uiNamesTest:old", "uiNamesTest:both"))
		synctest.Wait()
		Emit(namesBoth, "1") // taken: its write waits at the gate
		synctest.Wait()
		Emit(namesOld, "2")
		Emit(namesNew, "2")
		Emit(namesBoth, "2")
		c.mu.Lock()
		r := httptest.NewRequest(http.MethodPost, namesPath, strings.NewReader(namesBody(c.id, []string{"uiNamesTest.new", "uiNamesTest.both"}, "uiNamesTest:new", "uiNamesTest:both")))
		c.mu.Unlock()
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		rw := httptest.NewRecorder()
		Assets().ServeHTTP(rw, r)
		if rw.Code != http.StatusNoContent {
			t.Fatalf("update: %d %s", rw.Code, rw.Body)
		}
		Invalidate(namesOldShard)
		Invalidate(namesNewShard)
		Invalidate(namesBothShard)
		Emit(namesOld, "3")
		Emit(namesBoth, "3")
		close(gate)
		synctest.Wait()
		Emit(namesOld, "4")
		Emit(namesNew, "4")
		synctest.Wait()
		c.cancel()
		<-c.done
		gen := func(name string) string { return strconv.FormatUint(hub.generation(name), 10) }
		want := []string{
			`["open",["uiNamesTest.both","uiNamesTest.old"],["uiNamesTest:both","uiNamesTest:old"],30000,"ID"]`,
			`["event","uiNamesTest:both","1"]`,
			`["refresh","uiNamesTest.both",` + gen("uiNamesTest.both") + `]`,
			`["refresh","uiNamesTest.old",` + gen("uiNamesTest.old") + `]`,
			`["event","uiNamesTest:old","2"]`, `["event","uiNamesTest:both","2"]`,
			`["event","uiNamesTest:old","3"]`, `["event","uiNamesTest:both","3"]`,
			`["names",["uiNamesTest.both","uiNamesTest.new"],["uiNamesTest:both","uiNamesTest:new"],30000,"upd0123456789abcdefABC"]`,
			`["refresh","uiNamesTest.new",` + gen("uiNamesTest.new") + `]`,
			`["event","uiNamesTest:new","4"]`,
		}
		c.mu.Lock()
		defer c.mu.Unlock()
		if !slices.Equal(c.frames, want) {
			t.Errorf("frames\n%q\nwant\n%q", c.frames, want)
		}
	})
}

// checkCut checks the frames lines of TestLiveNamesExactCut.
func checkCut(t *testing.T, lines []string, emits int) {
	t.Helper()
	cut := slices.IndexFunc(lines, func(l string) bool { return strings.HasPrefix(l, `["names",`) })
	if cut < 0 || lines[cut] != `["names",["uiNamesTest.both","uiNamesTest.new"],["uiNamesTest:both","uiNamesTest:new"],30000,"upd0123456789abcdefABC"]` {
		t.Fatalf("names frame at %d: %q", cut, lines)
	}
	got := map[string][]int{}
	for i, line := range lines {
		var kind, name string
		switch {
		case strings.HasPrefix(line, `["event","`):
			kind, name = "event", strings.Split(line, `"`)[3]
			n, _ := strconv.Atoi(strings.Split(line, `"`)[5])
			got[name] = append(got[name], n)
		case strings.HasPrefix(line, `["refresh","`):
			kind, name = "refresh", strings.Split(line, `"`)[3]
		default:
			continue
		}
		if strings.HasSuffix(name, "old") && i > cut || strings.HasSuffix(name, "new") && i < cut {
			t.Errorf("%s of %s at %d, the names frame at %d", kind, name, i, cut)
		}
	}
	old, fresh, shared := got["uiNamesTest:old"], got["uiNamesTest:new"], got["uiNamesTest:both"]
	for i, n := range old {
		if n != i {
			t.Errorf("old-only events %v are no prefix", old)
			break
		}
	}
	for i, n := range fresh {
		if n != emits-len(fresh)+i {
			t.Errorf("new-only events %v are no suffix", fresh)
			break
		}
	}
	// The shared ones: each once, in order, and the last, "end", as 0.
	if len(shared) != emits+1 {
		t.Errorf("%d shared events, want %d", len(shared), emits+1)
	}
	for i := range min(len(shared), emits) {
		if shared[i] != i {
			t.Errorf("shared events %v", shared)
			break
		}
	}
}
