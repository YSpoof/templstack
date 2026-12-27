package ui

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type rotatedKey struct{}

// endedChain returns a middleware that rotates the visitor's token, as a
// session's renewal does (OncePerRequest), lets caches keep the answer, and
// hands the request on with a context that end has ended already, while the
// client still reads.
func endedChain(end func(ctx context.Context) (context.Context, context.CancelFunc)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			OncePerRequest(r.Context(), rotatedKey{}, func() bool {
				SetCookie(r.Context(), "refresh", "rotated", time.Hour)
				return true
			})
			rw.Header().Set("Cache-Control", "public, max-age=60")
			ctx, cancel := end(r.Context())
			cancel()
			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	}
}

// passedDeadline returns ctx with a deadline that passed.
func passedDeadline(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithDeadline(ctx, time.Unix(1, 0))
}

// overNetwork returns a handler that has a server of net/http serve h, and
// answers what its client read: with the answer net/http writes for a
// handler that wrote none.
func overNetwork(t *testing.T, h http.Handler) http.Handler {
	t.Helper()
	server := httptest.NewServer(h)
	t.Cleanup(server.Close)
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		out, err := http.NewRequestWithContext(r.Context(), r.Method, server.URL+r.URL.RequestURI(), r.Body)
		if err != nil {
			t.Fatal(err)
		}
		out.Host, out.Header = r.Host, r.Header
		res, err := server.Client().Transport.RoundTrip(out)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		for name, values := range res.Header {
			rw.Header()[name] = values
		}
		rw.WriteHeader(res.StatusCode)
		if _, err := io.Copy(rw, res.Body); err != nil {
			t.Error(err)
		}
	})
}

// endedPaths are the ways a request's own function ends with its context,
// each behind the chain of endedServer, and the status answered to a client
// that still reads: a shard's failed render is a 500 whatever ended it.
func endedPaths() []ctxPath {
	paths := ctxPaths[:4:4] // the reads; a mutation's answer stands (ctxEnds)
	post := func(path, body string) func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return func(s ctxServer, _ string, edit func(r *http.Request)) *httptest.ResponseRecorder {
			return postRuntime(s.assets, path, body, edit)
		}
	}
	return append(paths,
		ctxPath{name: "stream", send: post(streamPath+"uiStreamTest.quiet", `[]`)},
		ctxPath{name: "shard", send: post(shardPath+"uiFailureTest.gone", failureShardBody)},
		ctxPath{name: "procedure", send: post(callPath+"uiCtxTest.save", `[]`)},
	)
}

// endedServer is newCtxServer with every path of endedPaths behind chain,
// and the log of the rest of the test.
func endedServer(t *testing.T, wrap func(http.Handler) http.Handler, chain func(http.Handler) http.Handler) (ctxServer, *bytes.Buffer) {
	t.Helper()
	log := captureCallLog(t)
	for kind, name := range map[string]string{
		resourceEndpoint.key: "uiCtxTest.read",
		streamEndpoint.key:   "uiStreamTest.quiet",
		shardEndpoint.key:    "uiFailureTest.gone",
		procEndpoint.key:     "uiCtxTest.save",
	} {
		withItemChain(t, kind, name, chain)
	}
	return newCtxServer(t, wrap, pageChain(chain)), log
}

// cancelledLine is the log's line of a 503 for a middleware's cancel.
const cancelledLine = `level=WARN msg="ui: a middleware handed on a context it cancelled: answered 503"`

// A middleware that ends the context it hands on, while the client still
// reads, gets an answer written by the framework, 503 as for a deadline: an
// empty 200, which net/http writes for a handler that wrote nothing, goes
// past the writer that sends the request's cookies (cookieWriter), and the
// token the chain rotated would be lost. A cancel is logged, once per
// answer, for nothing else tells of it; a deadline is no mistake. No cache
// keeps the 503, whatever the chain set: it may carry the visitor's token.
func TestChainEndsItsContextAnswered(t *testing.T) {
	setDev(t, false)
	for name, end := range map[string]func(ctx context.Context) (context.Context, context.CancelFunc){
		"cancelled": context.WithCancel,
		"deadline":  passedDeadline,
	} {
		s, log := endedServer(t, func(h http.Handler) http.Handler { return overNetwork(t, h) }, endedChain(end))
		for _, p := range endedPaths() {
			t.Run(name+"/"+p.name, func(t *testing.T) {
				log.Reset()
				rw := p.send(s, "wait", nil)
				status, body := http.StatusServiceUnavailable, "503 service unavailable\n"
				switch p.name {
				case "shard":
					status, body = http.StatusInternalServerError, "500 internal server error\n"
				case "procedure": // it ignores its context: its answer stands
					status, body = http.StatusOK, `["t",""]`
				}
				if rw.Code != status || rw.Body.String() != body {
					t.Errorf("%d %q, want %d %q", rw.Code, rw.Body, status, body)
				}
				if lines := strings.Join(rw.Header().Values("Set-Cookie"), "\n"); !strings.Contains(lines, "refresh=rotated") {
					t.Errorf("Set-Cookie %q, want the chain's cookie", lines)
				}
				if got := rw.Header().Get("Cache-Control"); status == http.StatusServiceUnavailable && got != "no-store" {
					t.Errorf("Cache-Control %q, want no-store", got)
				}
				lines := 0
				if name == "cancelled" && status == http.StatusServiceUnavailable {
					lines = 1
				}
				if strings.Count(log.String(), cancelledLine+" path=/") != lines || strings.Count(log.String(), "level=WARN") != lines {
					t.Errorf("log %s, want %d line of the cancel", log, lines)
				}
			})
		}
	}
}

// A client that went away is answered nothing, also behind a chain that
// ended its own context.
func TestChainEndsItsContextClientGone(t *testing.T) {
	gone, cancel := context.WithCancel(context.Background())
	cancel()
	s, log := endedServer(t, func(h http.Handler) http.Handler { return h }, endedChain(context.WithCancel))
	for _, p := range endedPaths()[:5] { // those that answer nothing
		t.Run(p.name, func(t *testing.T) {
			rw := p.send(s, "wait", parent(gone))
			if rw.Code != http.StatusOK || rw.Body.Len() != 0 || rw.Header().Get("Set-Cookie") != "" {
				t.Errorf("%d %v %q, want nothing written", rw.Code, rw.Header(), rw.Body)
			}
		})
	}
	if strings.Contains(log.String(), cancelledLine) {
		t.Errorf("log %s", log)
	}
}

// A read that rides in a mutation's answer is left out when its chain
// cancels its context, and the mutation's answer stands: no 503 is
// answered, so none is logged. The browser's own request for the read is.
func TestChainEndsItsContextOfARider(t *testing.T) {
	log := captureCallLog(t)
	withResourceChain(t, "uiCtxTest.read", endedChain(context.WithCancel))
	s := newCtxServer(t, func(h http.Handler) http.Handler { return h }, nil)
	for _, p := range ctxPaths[4:] {
		takeCtxSeen()
		rw := p.send(s, "wait", nil)
		runs, _ := takeCtxSeen()
		if want := ctxEnds[p.name]; rw.Code != want.cancelled || rw.Body.String() != want.body || len(runs) != 1 || strings.Contains(log.String(), cancelledLine) {
			t.Errorf("%s: %d %q, %d runs, log %s", p.name, rw.Code, rw.Body, len(runs), log)
		}
	}
}

// A chain that cancels the context it hands on and then writes an answer
// of its own, with no buffer between, comes second: the framework's 503 is
// the answer, as it is for a deadline. What the chain writes after a page
// follows the page's body; after a resource's read it is dropped
// (answerWriter).
func TestChainAnswersAfterItsCancel(t *testing.T) {
	log := captureCallLog(t)
	chain := func(next http.Handler) http.Handler {
		cancelling := endedChain(context.WithCancel)(next)
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			cancelling.ServeHTTP(rw, r)
			http.Error(rw, "504 chain", http.StatusGatewayTimeout)
		})
	}
	withResourceChain(t, "uiCtxTest.read", chain)
	resource := postRuntime(overNetwork(t, Assets()), resourcePath+"uiCtxTest.read", `[["wait"]]`, nil)
	if rw := resource; rw.Code != http.StatusServiceUnavailable || rw.Body.String() != "503 service unavailable\n" || !strings.Contains(log.String(), "wrote after the resource uiCtxTest.read had answered: dropped") {
		t.Errorf("resource: %d %q, log %s", rw.Code, rw.Body, log)
	}
	renders := 0
	h := behind(pageChain(chain), Page(pageFn(contextError(&renders))))
	page := getPage(overNetwork(t, http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(install(rw, r)) // as a generated route handler does
	})), "/x", nil)
	if rw := page; rw.Code != http.StatusServiceUnavailable || rw.Body.String() != "503 service unavailable\n504 chain\n" || renders != 1 {
		t.Errorf("page: %d %q, %d renders", rw.Code, rw.Body, renders)
	}
}
