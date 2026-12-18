package ui

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// Scenario "Production job goroutine" for a resource: Invalidate of a
// resource that is not live, twice, logs one error and tells the hook once,
// with kind live, the name, status 0 and a nil request.
func TestLiveResourceMisuseProduction(t *testing.T) {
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
	misused.Clear()
	done := make(chan struct{})
	go func() { // a job's goroutine, without a request
		defer close(done)
		Invalidate(liveResPlain)
		Invalidate(liveResPlain)
	}()
	<-done
	if n := strings.Count(logged.String(), "is not live"); n != 1 || !strings.Contains(logged.String(), "uiLiveResTest.plain") {
		t.Errorf("%d log lines: %s", n, logged)
	}
	mu.Lock()
	defer mu.Unlock()
	wantFailures(t, "hook", told, Failure{Kind: "live", Name: "uiLiveResTest.plain", Status: 0})
	if len(requests) != 1 || requests[0] != nil || told[0].Err == nil || !strings.Contains(told[0].Err.Error(), "ui.Live") {
		t.Errorf("hook told with requests %v, %+v", requests, told)
	}
}

// An audience that fails while a page reads a live resource, one over 256
// bytes, stops the render: the page answers 500 and the failure names the
// resource and the audience's error.
func TestLiveResourceAudienceFailsRender(t *testing.T) {
	failures := recordFailures(t)
	page := pageOf(readText(func(ctx context.Context) string {
		ctx = context.WithValue(ctx, testAccountKey{}, "long")
		n := liveResAudience.Get(render.WithConsumer(ctx), 7)
		return strings.Repeat("x", n)
	}))
	rw := getPage(page, "/", nil)
	if rw.Code != http.StatusInternalServerError {
		t.Errorf("status %d, body %s", rw.Code, rw.Body)
	}
	if strings.Contains(rw.Body.String(), "xxxxxxx") {
		t.Errorf("the resource's result was written: %s", rw.Body)
	}
	told := failures()
	if len(told) != 1 || told[0].Err == nil ||
		!strings.Contains(told[0].Err.Error(), `ui: resource "uiLiveResTest.mine"`) || !strings.Contains(told[0].Err.Error(), "256 bytes") {
		t.Errorf("told %+v", told)
	}
	// The same read with an audience that fits renders.
	fine := pageOf(readText(func(ctx context.Context) string {
		ctx = context.WithValue(ctx, testAccountKey{}, "a1")
		return strings.Repeat("y", liveResAudience.Get(render.WithConsumer(ctx), 3))
	}))
	if rw := getPage(fine, "/", nil); rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "yyy") {
		t.Errorf("an audience that fits: %d %s", rw.Code, rw.Body)
	}
}
