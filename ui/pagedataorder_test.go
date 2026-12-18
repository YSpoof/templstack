package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// orderRuns counts the reads orderChain runs in a goroutine of their own.
var orderRuns sync.WaitGroup

// orderChain is the middleware of uiResourceTest.how in these tests: it
// runs next in a goroutine of its own against a buffer, as
// http.TimeoutHandler does, and answers 503 itself, without a timer: the
// mode its request names in X-Order says when.
//
//	ended: once the read ended, its context ended by the chain (a read that
//	       ends the request writes into the buffer, which is never sent)
//	first: before the read runs, which runs once the chain returned
func orderChain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		mode := r.Header.Get("X-Order")
		if r.URL.Path != resourcePath+"uiResourceTest.how" || mode == "" {
			next.ServeHTTP(rw, r)
			return
		}
		ctx, cancel := context.WithCancel(r.Context())
		defer cancel()
		release, done := make(chan struct{}), make(chan struct{})
		orderRuns.Add(1)
		go func() {
			defer orderRuns.Done()
			defer close(done)
			<-release
			next.ServeHTTP(httptest.NewRecorder(), r.WithContext(ctx))
		}()
		switch mode {
		case "ended":
			cancel()
			close(release)
			<-done
			http.Error(rw, "503 chain", http.StatusServiceUnavailable)
		case "first":
			http.Error(rw, "503 chain", http.StatusServiceUnavailable)
			cancel()
			close(release)
		}
	})
}

// A resource's chain that answers by itself before its read answered
// answers the whole request, in a page data request and in a view
// navigation, whichever of the two ends first: the chain's answer after a
// read that ended (its context ended), or a read that runs once the chain
// answered, which then gives nothing to the answer (run with -race).
func TestBatchChainAnswersBeforeItsRead(t *testing.T) {
	m := withResourceChain(t, "uiResourceTest.how", orderChain)
	dh, vh := dataHandler(t, m), viewNavHandler(t, m)
	_, frame := navigation(vh, "/posts/3", nil)
	for _, mode := range []string{"ended", "first"} {
		for _, how := range []string{"wait", "3"} {
			edit := func(r *http.Request) { r.Header.Set("X-Order", mode) }
			reads := `[["uiResourceTest.how",["` + how + `"]],["uiResourceTest.rows",["1"]]]`
			data := postData(dh, "/posts/1", reads, edit)
			view := postView(vh, "/posts/3", reads, frame, "", edit)
			for path, rw := range map[string]*httptest.ResponseRecorder{"page data": data, "view navigation": view} {
				if rw.Code != http.StatusServiceUnavailable || rw.Body.String() != "503 chain\n" || rw.Header().Get(viewHeader) != "" {
					t.Errorf("%s, %s, %s: %d %v %q", path, mode, how, rw.Code, rw.Header(), rw.Body)
				}
			}
			orderRuns.Wait()
		}
	}
}

// The endpoint answers the chain's own answer alike: its read wrote into
// the chain's buffer, never through the chain's writer.
func TestEndpointChainAnswersBeforeItsRead(t *testing.T) {
	withResourceChain(t, "uiResourceTest.how", orderChain)
	for _, mode := range []string{"ended", "first"} {
		rw := postResource("uiResourceTest.how", `[["wait"]]`, func(r *http.Request) { r.Header.Set("X-Order", mode) })
		orderRuns.Wait()
		if rw.Code != http.StatusServiceUnavailable || rw.Body.String() != "503 chain\n" || strings.Contains(rw.Body.String(), "late") {
			t.Errorf("%s: %d %q", mode, rw.Code, rw.Body)
		}
	}
}
