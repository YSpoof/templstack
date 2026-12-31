package ui

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/rand/v2"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// The live connection (design decisions 1, 3, 5, 8 and 10 of
// add-live-shards, and add-server-events): POST livePath with the names of
// the page's live shards and live resources, with the generation it saw of
// each, and of the server events it listens to; the answer is a line of JSON per frame until
// the connection ends: refresh frames, server events and the frames of the
// restarting streams attached to it (streamattach.go).

// livePath is where live connections arrive.
const livePath = AssetsPath + "live"

const (
	// liveMaxNames is how many names a connection lists at most.
	liveMaxNames = 64
	// liveMaxBody bounds the connection's body.
	liveMaxBody = 64 << 10
	// liveGenMax is the largest generation, 2^53 - 1.
	liveGenMax = 1<<53 - 1
)

// The times of a connection; variables for tests.
var (
	// livePing is the wait between two pings of an idle connection.
	livePing = 15 * time.Second
	// liveMaxAge is the age at which the server asks the page to connect
	// again, plus a random part of up to a tenth.
	liveMaxAge = 10 * time.Minute
	// liveBodyTimeout bounds the reading of the connection's body, which
	// starts after its count: a client that stalls the body would hold
	// its place in the count on a server without ReadTimeout.
	liveBodyTimeout = 10 * time.Second
)

var liveEndpoint = endpoint{refused: "ui: live connection refused", key: "live"}

// The kinds of a live connection's frames, beside framePing and
// frameShutdown, which streams write too (browser/testdata/shards.json).
const (
	liveFrameOpen      = "open"
	liveFrameRefresh   = "refresh"
	liveFrameEvent     = "event"
	liveFrameNames     = "names"
	liveFrameResource  = "resource"
	liveFrameReconnect = "reconnect"
)

// liveCappedLogged is when the last refusal of a full program was logged,
// in Unix nanoseconds: one warning a minute at most.
var liveCappedLogged atomic.Int64

// serveLive serves a live connection. The order of the checks is the
// design's: the request checks of a shard request, then the total count,
// before the body is read and before any middleware runs, so a flood
// beyond it costs only the checks; then the body, then each name's tree
// check and its own chain (keptNames).
func serveLive(rw http.ResponseWriter, r *http.Request, protection *http.CrossOriginProtection) {
	rw.Header().Set("Cache-Control", "no-store")
	if !checkPost(rw, r, protection, liveEndpoint, "") {
		return
	}
	if !hub.acquire() {
		now, last := hub.now().UnixNano(), liveCappedLogged.Load()
		if now-last >= int64(time.Minute) && liveCappedLogged.CompareAndSwap(last, now) {
			slog.WarnContext(r.Context(), "ui: live connection refused: the program holds the most live connections", "limit", liveMaxConns)
		}
		rw.Header().Set("Retry-After", "60")
		answerError(rw, r, "503 service unavailable: too many live connections", http.StatusServiceUnavailable)
		return
	}
	// Begun before the body is read, with the session the request's cookie
	// carried as it arrived: an answer that ends that session while the
	// body arrives, which a client can hold back, or while the checks run,
	// ends this connection too (begin).
	conn := hub.begin(requestSession(r))
	defer hub.release(conn)
	body, ok := readLiveRequest(rw, r, false)
	if !ok {
		return
	}
	rc := http.NewResponseController(rw)
	// The server's WriteTimeout runs from the request's start; on HTTP/2 it
	// resets the stream when it passes, written or not, so checks slower
	// than it would end the connection before its first frame. Each frame
	// sets its own deadline instead.
	w := &liveWriter{rw: rw, rc: rc}
	_ = w.rc.SetWriteDeadline(time.Time{})
	defer endDeadline(rc)
	defer w.close() // before the handler returns: attached streams write no more
	// Every chain runs here, before the header goes out with the first
	// frame: the cookies they set go with it. The connection belongs to
	// the session the answer leaves the browser with.
	kept := keptNames(r, rw.Header(), body)
	kept.listed, kept.w, kept.session = len(body.shards)+len(body.resources)+len(body.events), w, answerSession(r)
	hub.open(conn, kept)
	// Registered before the first write, so a shutdown that begins right
	// after it still ends the connection.
	shutdown := shutdownOf(r)
	h := rw.Header()
	h.Set("Content-Type", "application/x-ndjson")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Accel-Buffering", "no") // nginx would deliver the frames at the end
	cause := serveFrames(r.Context(), w, conn, shutdown)
	slog.DebugContext(r.Context(), "ui: live connection ended", "cause", cause, "names", len(conn.names), "events", len(conn.events))
}

// readLiveRequest reads the body of a live connection's request, or of an
// update of its names, within its deadline, liveBodyTimeout unless the
// server's ReadTimeout, which runs from the request's start, is as short (a
// writer without deadlines leaves the server's ReadTimeout alone in force),
// to its end, so the answer reads nothing more; a body refused is answered,
// and ok is false. The body's session is the one the request's cookie
// carried as it arrived: never one a chain sets during the checks.
func readLiveRequest(rw http.ResponseWriter, r *http.Request, update bool) (body liveRequestBody, ok bool) {
	rc := http.NewResponseController(rw)
	if srv, _ := r.Context().Value(http.ServerContextKey).(*http.Server); srv == nil || srv.ReadTimeout <= 0 || srv.ReadTimeout > liveBodyTimeout {
		_ = rc.SetReadDeadline(time.Now().Add(liveBodyTimeout))
	}
	body, err := readLiveBody(http.MaxBytesReader(rw, r.Body, liveMaxBody), update)
	if err != nil {
		refuseBody(rw, r, err)
		return body, false
	}
	_ = rc.SetReadDeadline(time.Time{})
	body.session = requestSession(r)
	return body, true
}

// requestSession returns the id of the session r's cookie carried as it
// arrived, "" for none.
func requestSession(r *http.Request) string {
	if rec := render.RequestFrom(r.Context()); rec != nil {
		return incomingSession(rec)
	}
	return ""
}

// answerSession returns the id of the session r's answer leaves the
// browser with: one a chain of r started, "" for one it ended, else the
// one r's cookie carried.
func answerSession(r *http.Request) string {
	if rec := render.RequestFrom(r.Context()); rec != nil {
		return currentSession(rec)
	}
	return ""
}

// serveFrames writes the frames of the connection c and returns the cause
// of its end. One that kept nothing of the names it listed gets its open
// frame alone, or no frame when its session ended meanwhile.
func serveFrames(ctx context.Context, w *liveWriter, c *liveConn, shutdown <-chan struct{}) string {
	events := slices.Sorted(maps.Keys(c.events))
	refused := c.listed > 0 && len(c.names) == 0 && len(events) == 0
	if refused && hub.ending(c) {
		// Its session ended before its checks did, which may be why they
		// kept nothing: an open frame without a name refuses the page for
		// good, and the page reads no frame after it. An answer that ends
		// without a frame is a loss to the page (browser/liveConnection.js,
		// read), which connects again, with the session it has now. Its
		// header is written here: the one net/http writes for a handler
		// that returned without writing goes past the writer that sends
		// the request's cookies (cookieWriter), those of the checks.
		w.header()
		return "reconnect"
	}
	if !w.write(keptFrame(liveFrameOpen, c.names, events, c.id, c.withResources)) {
		return "lost"
	}
	if refused {
		return "refused" // the page closes it; nothing would come
	}
	age := time.NewTimer(liveMaxAge + rand.N(liveMaxAge/10+1))
	defer age.Stop()
	ping := time.NewTicker(livePing)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return "lost"
		case <-shutdown:
			w.write(liveFrame(frameShutdown))
			return "shutdown"
		case <-age.C:
			w.write(liveFrame(liveFrameReconnect))
			return "reconnect"
		case <-ping.C:
			// One that keeps no name and holds no attached stream gives its
			// place in the count back; a page that still wants it connects
			// again at once.
			if len(c.names) == 0 && len(c.events) == 0 && !hub.holdsStreams(c) {
				w.write(liveFrame(liveFrameReconnect))
				return "reconnect"
			}
			if !w.write(liveFrame(framePing)) {
				return "lost"
			}
		case <-c.wake:
			work := hub.take(c)
			switch work.kick {
			case liveFrameReconnect:
				w.write(liveFrame(liveFrameReconnect))
				return "reconnect"
			case "lost": // its queue was full: the page connects again
				return "lost"
			}
			for _, f := range work.refreshes {
				if !w.write(refreshFrame(f)) {
					return "lost"
				}
			}
			for _, frame := range work.events {
				if !w.write(frame) {
					return "lost"
				}
			}
			if work.names != nil && !w.write(work.names) {
				return "lost"
			}
		}
	}
}

// liveFrame returns one frame: a line of the JSON array of fields. Names
// are valid UTF-8 (the body decoded), so it cannot fail.
func liveFrame(fields ...any) []byte {
	frame, _ := json.Marshal(fields)
	return append(frame, '\n')
}

// liveWriter writes frames, each flushed under its own write deadline,
// which replaces the server's WriteTimeout for the answer and is cleared
// after the flush: on HTTP/2 a deadline left set resets the stream when it
// passes, though no write is pending.
type liveWriter struct {
	mu     sync.Mutex // one frame at a time: streams write from their goroutines
	rw     http.ResponseWriter
	rc     *http.ResponseController
	closed bool // the handler returns: nothing writes any more
}

// close has every later write fail, before the handler returns.
func (w *liveWriter) close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
}

// header writes the header of an answer that carries no frame, 200, with
// the request's cookies.
func (w *liveWriter) header() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.rw.WriteHeader(http.StatusOK)
}

// write writes and flushes frame and reports whether the client still
// reads. A writer without deadlines keeps the server's WriteTimeout; one
// without Flush delivers the frames late, and the page's missing pings
// make it connect again.
func (w *liveWriter) write(frame []byte) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return false
	}
	_ = w.rc.SetWriteDeadline(time.Now().Add(writeTimeout()))
	if _, err := w.rw.Write(frame); err != nil {
		return false
	}
	if err := w.rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return false
	}
	_ = w.rc.SetWriteDeadline(time.Time{})
	return true
}

// The forms of a connection's body and of an update's, for messages.
const (
	liveBodyForm  = `the body is {"shards": {NAME: GEN}, "resources": {NAME: GEN}, "events": [NAME]}, resources and events optional`
	namesBodyForm = `the body is {"conn": CONN, "token": TOKEN, "shards": {NAME: GEN}, "resources": {NAME: GEN}, "events": [NAME]}, resources and events optional`
)

// liveIDForm is the form of a connection's id and of an update's token:
// 16 bytes in base64url.
var liveIDForm = regexp.MustCompile(`^[A-Za-z0-9_-]{22}$`)

// liveRequestBody is the body of a connection or of an update of its
// names: the connection's id and the update's token, an update's only, the
// live shards and the live resources with the generation the page saw of
// each, nil resources for a body without them, and the server events; and
// the session the request carried.
type liveRequestBody struct {
	conn      string
	token     string
	shards    map[string]uint64
	resources map[string]uint64
	events    []string
	session   string
}

// readLiveBody reads {"shards": {NAME: GEN, ...}, "resources": {NAME: GEN,
// ...}, "events": [NAME, ...]}, with "conn": CONN and "token": TOKEN for an
// update, strictly, the resources and the events optional, the keys in any
// order, to its end, so the server's background read runs without a read
// deadline afterwards: at most liveMaxNames names of the three kinds
// together, each once in its kind, GEN a whole number from 0 to
// liveGenMax.
func readLiveBody(r io.Reader, update bool) (body liveRequestBody, err error) {
	form := liveBodyForm
	if update {
		form = namesBodyForm
	}
	dec := jsontext.NewDecoder(r) // refuses repeated names and invalid UTF-8
	if err := expect(dec, '{', "an object"); err != nil {
		return body, err
	}
	names := 0
	count := func() error {
		if names++; names > liveMaxNames {
			return fmt.Errorf("more than %d names", liveMaxNames)
		}
		return nil
	}
	for dec.PeekKind() != '}' {
		tok, err := dec.ReadToken()
		if err != nil {
			return body, err
		}
		switch tok.String() {
		case "shards":
			body.shards, err = readLiveGens(dec, count, "an object of shards")
		case "resources":
			body.resources, err = readLiveGens(dec, count, "an object of resources")
		case "events":
			body.events, err = readLiveEvents(dec, count)
		case "conn":
			body.conn, err = readLiveID(dec, update, form)
		case "token":
			body.token, err = readLiveID(dec, update, form)
		default:
			err = errors.New(form)
		}
		if err != nil {
			return body, err
		}
	}
	if body.shards == nil || update && (body.conn == "" || body.token == "") {
		return body, errors.New(form)
	}
	if _, err := dec.ReadToken(); err != nil { // the closing brace
		return body, err
	}
	return body, bodyEnd(dec, "the object")
}

// readLiveID reads a connection's id or an update's token, which only an
// update's body has; form is the body's form, for the error.
func readLiveID(dec *jsontext.Decoder, update bool, form string) (string, error) {
	tok, err := dec.ReadToken()
	if err == nil && (!update || tok.Kind() != '"' || !liveIDForm.MatchString(tok.String())) {
		err = errors.New(form)
	}
	return tok.String(), err
}

// readLiveGens reads the object of shards or of resources of a
// connection's body, what for its error, calling count for each name.
func readLiveGens(dec *jsontext.Decoder, count func() error, what string) (map[string]uint64, error) {
	if err := expect(dec, '{', what); err != nil {
		return nil, err
	}
	sent := map[string]uint64{}
	for dec.PeekKind() != '}' {
		if err := count(); err != nil {
			return nil, err
		}
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		name := tok.String()
		raw, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}
		if !exactNumber(raw) {
			return nil, fmt.Errorf("generation %.40s of %.40q is not a whole number from 0 to 2^53-1", raw, name)
		}
		sent[name], _ = strconv.ParseUint(string(raw), 10, 64)
	}
	_, err := dec.ReadToken() // the closing brace
	return sent, err
}

// readLiveEvents reads the array of server events of a connection's body,
// each a string once, calling count for each.
func readLiveEvents(dec *jsontext.Decoder, count func() error) ([]string, error) {
	if err := expect(dec, '[', "an array of events"); err != nil {
		return nil, err
	}
	events := []string{}
	for dec.PeekKind() != ']' {
		if err := count(); err != nil {
			return nil, err
		}
		tok, err := dec.ReadToken()
		if err != nil {
			return nil, err
		}
		if tok.Kind() != '"' || slices.Contains(events, tok.String()) {
			return nil, errors.New("the events are names, each once")
		}
		events = append(events, tok.String())
	}
	_, err := dec.ReadToken() // the closing bracket
	return events, err
}

// keptNames returns what a connection of r keeps of the names of body: of
// its shards and resources, the live ones, under their keys in the hub
// (liveResourceKey), with the generation the page saw of each, and of its
// events, the server events the page listens to, with the audience of each
// that has one: those of live shards, live resources and declared events
// that r's handler serves and whose own chain hands on a request to the
// item's path. Unknown, not live, other-tree and refused names are left
// out alike. The chain runs are those of one HTTP request, r (handsOn):
// they share its record, and the Set-Cookie lines they add are added to
// h, the header of r's answer, the last line of each cookie
// (lastCookieLines); the record's own cookies follow when the header is
// written, so a name set both ways ends with the record's. A run's
// failures are told before the first frame.
func keptNames(r *http.Request, h http.Header, body liveRequestBody) liveKept {
	fs := &failures{}
	defer fs.report()
	r = r.WithContext(context.WithValue(r.Context(), failuresKey{}, fs))
	kept := liveKept{names: map[string]uint64{}, audiences: map[string]string{}, events: map[string]string{}, withResources: body.resources != nil}
	// keep keeps the live shard or resource of key, which the page saw at
	// seen, when its chain hands on.
	keep := func(kind, name, path, key string, seen uint64, audienceFn func(ctx context.Context) string) {
		if audience, handed := handsOn(r, h, kind, name, path, audienceFn); handed {
			kept.names[key] = seen
			if audience != "" {
				kept.audiences[key] = audience
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(body.shards)) {
		if sh := lookupShard(name); sh != nil && sh.live {
			keep(shardEndpoint.key, name, shardPath+name, name, body.shards[name], sh.audience)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(body.resources)) {
		if p, live := lookupLiveResource(name); live {
			keep(resourceEndpoint.key, name, resourcePath+name, liveResourceKey(name), body.resources[name], p.audience)
		}
	}
	for _, name := range slices.Sorted(slices.Values(body.events)) {
		if ev := lookupEvent(name); ev != nil {
			if audience, handed := handsOn(r, h, eventKey, name, eventPath+name, ev.audience); handed {
				kept.events[name] = audience
			}
		}
	}
	if lines := h.Values("Set-Cookie"); len(lines) > 0 {
		h["Set-Cookie"] = lastCookieLines(lines)
	}
	return kept
}

// lastCookieLines returns of the Set-Cookie lines the last one of each
// cookie, a name with a path and a domain, in the order of these last
// lines: a middleware that sets a fresh value on every run sends one line,
// whatever the number of names, and the header stays bounded. A line that
// does not parse stands for itself.
func lastCookieLines(lines []string) []string {
	ids := make([]string, len(lines))
	for i, line := range lines {
		ids[i] = line
		if c, err := http.ParseSetCookie(line); err == nil {
			ids[i] = c.Name + "\x00" + c.Path + "\x00" + strings.ToLower(c.Domain)
		}
	}
	var last []string
	for i, line := range lines {
		if !slices.Contains(ids[i+1:], ids[i]) {
			last = append(last, line)
		}
	}
	return last
}

// handsOn runs the chain of name, a live shard, a live resource or a
// server event as kind says, that the handler of r serves (servedHere:
// else it refuses), once for a copy of r with path, the item's own, and an
// empty body, discarding its answer, and reports whether it handed the
// request on, and the audience of the page by audienceFn (nil for none)
// for the context it handed on. A panic of the chain, or a failed
// audience, is logged and told, and refuses.
//
// The run is one of the chain runs of the HTTP request r, as a resource's
// run is in a page data request: it shares r's record, so it reads the
// cookies an earlier run set (Cookie), the session it started (Session)
// and the values kept (OncePerRequest), and what it sets with SetCookie,
// StartSession or EndSession goes out with r's answer; the Set-Cookie
// lines it adds to its writer are added to h, the rest of its answer goes
// nowhere. A refusing run's cookies go out too: whether a middleware sets
// a cookie is its own decision, as on every other path, and no item's
// value is involved. A failed run sends none of its own (but those of
// OncePerRequest): one that panics, whose audience fails or whose chain
// answers 5xx, which also leaves the item out. The audience's
// context is the request as it arrived with what this run's chain handed
// on: nothing of another item's chain but what the record shares.
func handsOn(r *http.Request, h http.Header, kind, name, path string, audienceFn func(ctx context.Context) string) (audience string, handed bool) {
	if !servedHere(r.Context(), kind, name) {
		return "", false
	}
	var failed, dropped error // dropped: the run failed, its cookies are dropped
	defer dropCookies(r, &dropped)()
	// A chain may hand on from a goroutine of its own after it returned
	// (http.TimeoutHandler past its deadline): what such a late run gives
	// is ignored.
	var mu sync.Mutex
	ended := false
	listen := func(_ http.ResponseWriter, r *http.Request) {
		var got string
		var err error
		func() {
			defer recoverPanic(&err) // a panic of the audience's function
			got, err = audienceOf(r.Context(), audienceFn)
		}()
		mu.Lock()
		defer mu.Unlock()
		if !ended {
			handed, audience, failed = true, got, err
		}
	}
	if m := chainOf(kind, name); m == nil {
		listen(nil, r)
	} else {
		check := r.Clone(r.Context())
		check.URL.Path, check.URL.RawPath, check.RequestURI = path, "", path
		check.Body, check.ContentLength, check.GetBody = http.NoBody, 0, nil
		run := &discardWriter{header: http.Header{}}
		var err error
		func() {
			defer recoverPanic(&err)
			serveChain(run, check, m, listen)
		}()
		mu.Lock()
		ended = true
		mu.Unlock()
		if err != nil {
			dropped = err
			logFailure(check, Failure{Kind: kind, Name: name, Status: http.StatusInternalServerError, Err: err},
				"ui: a "+kind+"'s middleware panicked during a live connection's checks", kind, name, "error", err)
			return "", false
		}
		if run.status >= http.StatusInternalServerError {
			dropped = fmt.Errorf("the chain answered %d", run.status)
			return "", false
		}
		if failed == nil {
			for _, line := range run.header.Values("Set-Cookie") {
				h.Add("Set-Cookie", line)
			}
		}
	}
	if failed != nil {
		dropped = failed
		logFailure(r, Failure{Kind: kind, Name: name, Status: http.StatusInternalServerError, Err: failed},
			"ui: the audience of a live "+kind+" failed during a live connection's checks", kind, name, "error", failed)
		return "", false
	}
	return audience, handed
}

// discardWriter is the writer of a chain's run during the checks: its
// answer goes nowhere but its header and its status, 0 until written.
type discardWriter struct {
	header http.Header
	status int
}

func (w *discardWriter) Header() http.Header { return w.header }

func (w *discardWriter) Write(b []byte) (int, error) {
	w.WriteHeader(http.StatusOK)
	return len(b), nil
}

func (w *discardWriter) WriteHeader(status int) {
	if w.status == 0 && status >= 200 {
		w.status = status
	}
}
