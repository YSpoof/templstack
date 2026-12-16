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
	"slices"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// The live connection (design decisions 1, 3, 5, 8 and 10 of
// add-live-shards): POST livePath with the names of the page's live shards
// and the generation it saw of each; the answer is a line of JSON per frame
// until the connection ends.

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
	liveFrameReconnect = "reconnect"
)

// liveCappedLogged is when the last refusal of a full program was logged,
// in Unix nanoseconds: one warning a minute at most.
var liveCappedLogged atomic.Int64

// serveLive serves a live connection. The order of the checks is the
// design's: the request checks of a shard request, then the total count,
// before the body is read and before any middleware runs, so a flood
// beyond it costs only the checks; then the body, then each name's tree
// check and its shard's own chain.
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
		http.Error(rw, "503 service unavailable: too many live connections", http.StatusServiceUnavailable)
		return
	}
	var conn *liveConn
	defer func() { hub.release(conn) }()
	// The body has liveBodyTimeout, unless the server's ReadTimeout, which
	// runs from the request's start, is as short. A writer without
	// deadlines leaves the server's ReadTimeout alone in force.
	rc := http.NewResponseController(rw)
	if srv, _ := r.Context().Value(http.ServerContextKey).(*http.Server); srv == nil || srv.ReadTimeout <= 0 || srv.ReadTimeout > liveBodyTimeout {
		_ = rc.SetReadDeadline(time.Now().Add(liveBodyTimeout))
	}
	sent, err := readLiveBody(http.MaxBytesReader(rw, r.Body, liveMaxBody))
	if err != nil {
		refuseBody(rw, err)
		return
	}
	// Read to its end: the held answer reads nothing more.
	_ = rc.SetReadDeadline(time.Time{})
	// The server's WriteTimeout runs from the request's start; on HTTP/2 it
	// resets the stream when it passes, written or not, so checks slower
	// than it would end the connection before its first frame. Each frame
	// sets its own deadline instead.
	w := &liveWriter{rw: rw, rc: rc}
	_ = w.rc.SetWriteDeadline(time.Time{})
	defer endDeadline(rc)
	kept, audiences := keptNames(r, sent)
	conn = hub.register(kept, audiences)
	// Registered before the first write, so a shutdown that begins right
	// after it still ends the connection.
	shutdown := shutdownOf(r)
	h := rw.Header()
	h.Set("Content-Type", "application/x-ndjson")
	h.Set("Cache-Control", "no-cache, no-transform")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Accel-Buffering", "no") // nginx would deliver the frames at the end
	cause := serveFrames(r.Context(), w, conn, shutdown)
	slog.DebugContext(r.Context(), "ui: live connection ended", "cause", cause, "names", len(kept))
}

// serveFrames writes the frames of the connection c and returns the cause
// of its end.
func serveFrames(ctx context.Context, w *liveWriter, c *liveConn, shutdown <-chan struct{}) string {
	if !w.write(openFrame(c.names)) {
		return "lost"
	}
	if len(c.names) == 0 {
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
			if !w.write(liveFrame(framePing)) {
				return "lost"
			}
		case <-c.wake:
			for _, f := range hub.take(c) {
				if !w.write(liveFrame(liveFrameRefresh, f.name, f.gen)) {
					return "lost"
				}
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
	rw http.ResponseWriter
	rc *http.ResponseController
}

// write writes and flushes frame and reports whether the client still
// reads. A writer without deadlines keeps the server's WriteTimeout; one
// without Flush delivers the frames late, and the page's missing pings
// make it connect again.
func (w *liveWriter) write(frame []byte) bool {
	_ = w.rc.SetWriteDeadline(time.Now().Add(streamWriteTimeout))
	if _, err := w.rw.Write(frame); err != nil {
		return false
	}
	if err := w.rc.Flush(); err != nil && !errors.Is(err, http.ErrNotSupported) {
		return false
	}
	_ = w.rc.SetWriteDeadline(time.Time{})
	return true
}

// readLiveBody reads {"shards": {NAME: GEN, ...}} strictly, to its end, so
// the server's background read runs without a read deadline afterwards:
// at most liveMaxNames names, each once, GEN a whole number from 0 to
// liveGenMax.
func readLiveBody(body io.Reader) (map[string]uint64, error) {
	dec := jsontext.NewDecoder(body) // refuses repeated names and invalid UTF-8
	if err := expect(dec, '{', "an object"); err != nil {
		return nil, err
	}
	tok, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	if tok.Kind() != '"' || tok.String() != "shards" {
		return nil, errors.New(`the body is {"shards": {NAME: GEN}}`)
	}
	if err := expect(dec, '{', "an object of shards"); err != nil {
		return nil, err
	}
	sent := map[string]uint64{}
	for dec.PeekKind() != '}' {
		if len(sent) == liveMaxNames {
			return nil, fmt.Errorf("more than %d names", liveMaxNames)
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
		if !pageCounterForm.Match(raw) || (len(raw) == 16 && string(raw) > strconv.FormatUint(liveGenMax, 10)) {
			return nil, fmt.Errorf("generation %.40s of %.40q is not a whole number from 0 to 2^53-1", raw, name)
		}
		sent[name], _ = strconv.ParseUint(string(raw), 10, 64)
	}
	for range 2 { // the closing braces
		if _, err := dec.ReadToken(); err != nil {
			return nil, err
		}
	}
	if _, err := dec.ReadToken(); err != io.EOF {
		if readError(err) != nil {
			return nil, err
		}
		return nil, errors.New("data after the object")
	}
	return sent, nil
}

// keptNames returns the names of sent a connection of r keeps, with the
// generation the page saw, and the audience of each that has one: those
// of live shards that r's handler serves and whose own chain hands on a
// request to the shard's endpoint path. Unknown, not live, other-tree and
// refused names are left out alike. The cookies a chain sets are dropped
// after each run, but for a deletion of the session cookie; a run's
// failures are told before the first frame.
func keptNames(r *http.Request, sent map[string]uint64) (kept map[string]uint64, audiences map[string]string) {
	fs := &failures{}
	defer fs.report()
	ctx := context.WithValue(r.Context(), failuresKey{}, fs)
	kept, audiences = map[string]uint64{}, map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(sent)) {
		sh := lookupShard(name)
		if sh == nil || !sh.live || !servedHere(ctx, shardEndpoint.key, name) {
			continue
		}
		if audience, handed := handsOn(r.WithContext(ctx), sh, name); handed {
			kept[name] = sent[name]
			if audience != "" {
				audiences[name] = audience
			}
		}
	}
	return kept, audiences
}

// handsOn runs the chain of shard name, sh, once for a copy of r with the
// shard's endpoint path and an empty body, discarding its answer, and
// reports whether it handed the request on, and the audience of the page
// (Audience) for the context it handed on. A panic of the chain, or a
// failed audience, is logged and told, and refuses. The request record's
// cookies are restored afterwards.
func handsOn(r *http.Request, sh *shard, name string) (audience string, handed bool) {
	var failed error
	listen := func(_ http.ResponseWriter, r *http.Request) {
		handed = true
		defer recoverPanic(&failed) // a panic of the audience's function
		audience, failed = sh.audienceOf(r.Context())
	}
	if m := chainOf(shardEndpoint.key, name); m == nil {
		listen(nil, r)
	} else {
		if rec := render.RequestFrom(r.Context()); rec != nil {
			saved := rec.Cookies()
			defer rec.Reset(saved) // keeps a deletion of the session cookie
		}
		check := r.Clone(r.Context())
		check.URL.Path, check.URL.RawPath, check.RequestURI = shardPath+name, "", shardPath+name
		check.Body, check.ContentLength, check.GetBody = http.NoBody, 0, nil
		var err error
		func() {
			defer recoverPanic(&err)
			serveChain(&discardWriter{header: http.Header{}}, check, m, listen)
		}()
		if err != nil {
			logFailure(check, Failure{Kind: shardEndpoint.key, Name: name, Status: http.StatusInternalServerError, Err: err},
				"ui: a shard's middleware panicked during a live connection's checks", "shard", name, "error", err)
			return "", false
		}
	}
	if failed != nil {
		logFailure(r, Failure{Kind: shardEndpoint.key, Name: name, Status: http.StatusInternalServerError, Err: failed},
			"ui: a live shard's audience failed during a live connection's checks", "shard", name, "error", failed)
		return "", false
	}
	return audience, handed
}

// discardWriter is the writer of a chain's run during the checks: its
// answer goes nowhere.
type discardWriter struct{ header http.Header }

func (w *discardWriter) Header() http.Header       { return w.header }
func (*discardWriter) Write(b []byte) (int, error) { return len(b), nil }
func (*discardWriter) WriteHeader(int)             {}
