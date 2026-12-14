package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"
)

// The procedures and shards of these tests, with names unique in the
// package's tests.
var (
	_                 = NewProc1("uiFailureTest.panic", func(cx *Cx, s string) int { panic("boom") })
	_                 = NewProc0("uiFailureTest.away", func(cx *Cx) int { cx.Redirect("javascript:alert(1)"); return 0 })
	_                 = NewProc0("uiFailureTest.emits", func(cx *Cx) int { cx.Emit("app:toast", "a", "b"); return 0 })
	failurePanicShard = NewShard0("uiFailureTest.panic", func() templ.Component { panic("boom") })
	_                 = NewShard0("uiFailureTest.away", func() templ.Component { return Redirect("//evil.example") })
)

const failureShardBody = `{"instance": "1", "args": [], "signals": {}}`

// Requirement "Procedure failures reach the error hook": scenarios
// "Panicking procedure", "Chosen status", "Refused call", "Refused
// destination" and "Arguments stay out of the report", and refused
// events.
func TestProcedureFailuresTold(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	rw := postAssets(callPath+"uiFailureTest.panic", `["secret"]`, "")
	wantFailures(t, "panic", got(), Failure{Kind: "procedure", Name: "uiFailureTest.panic", Status: 500})
	if f := got()[0]; rw.Code != 500 || strings.Contains(rw.Body.String(), "boom") || f.Panic != "boom" ||
		strings.Contains(f.Err.Error(), "secret") || strings.Contains(f.Stack, "secret") {
		t.Errorf("panic: %d %q %+v", rw.Code, rw.Body, f)
	}

	got = recordFailuresAgain(t)
	postAssets(callPath+"uiFailureTest.away", `[]`, "")
	wantFailures(t, "refused destination", got(), Failure{Kind: "procedure", Name: "uiFailureTest.away", Status: 500})
	if !strings.Contains(got()[0].Err.Error(), "javascript:alert(1)") {
		t.Errorf("refused destination: %v", got()[0].Err)
	}

	got = recordFailuresAgain(t)
	postAssets(callPath+"uiFailureTest.emits", `[]`, "")
	wantFailures(t, "refused events", got(), Failure{Kind: "procedure", Name: "uiFailureTest.emits", Status: 500})

	got = recordFailuresAgain(t)
	if rw := postAssets(callPath+"uiFailTest.value", `[]`, ""); rw.Code != http.StatusConflict {
		t.Errorf("chosen: %d", rw.Code)
	}
	for what, edit := range map[string]func(*http.Request){
		"forged":       func(r *http.Request) { r.Header.Del("X-Templstack-Request") },
		"bad body":     func(r *http.Request) { r.Body = http.NoBody },
		"method":       func(r *http.Request) { r.Method = http.MethodGet },
		"content type": func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") },
	} {
		if rw := postCallTo(Assets(), "uiFailureTest.panic", `["x"]`, edit); rw.Code < 400 || rw.Code > 415 {
			t.Errorf("%s: %d", what, rw.Code)
		}
	}
	if rw := postAssets(callPath+"uiFailureTest.unknown", `[]`, ""); rw.Code != http.StatusNotFound {
		t.Errorf("unknown: %d", rw.Code)
	}
	wantFailures(t, "chosen and refused", got())
}

// Requirements "Shard failures reach the error hook" and "Shard answers
// that are not failures".
func TestShardFailuresTold(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	rw := postAssets(shardPath+"uiFailureTest.panic", failureShardBody, "")
	wantFailures(t, "panic", got(), Failure{Kind: "shard", Name: "uiFailureTest.panic", Status: 500})
	if rw.Code != 500 || rw.Body.String() != "500 internal server error\n" {
		t.Errorf("panic: %d %q", rw.Code, rw.Body)
	}

	got = recordFailuresAgain(t)
	postAssets(shardPath+"uiFailureTest.away", failureShardBody, "")
	wantFailures(t, "refused destination", got(), Failure{Kind: "shard", Name: "uiFailureTest.away", Status: 500})

	got = recordFailuresAgain(t)
	if rw := postAssets(shardPath+"uiFailTest.shard", failureShardBody, ""); rw.Code != http.StatusUnauthorized {
		t.Errorf("chosen: %d", rw.Code)
	}
	if rw := postAssets(shardPath+"uiFailureTest.panic", `{"instance": "x"}`, ""); rw.Code != http.StatusBadRequest {
		t.Errorf("refused: %d", rw.Code)
	}
	wantFailures(t, "chosen and refused", got())
}

// Scenario "Shard in a page's first render": a page failure.
func TestShardInAPageTold(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	get(servePage(pageFn(failurePanicShard.Component()), errorPage), http.MethodGet)
	wantFailures(t, "first render", got(), Failure{Kind: "page", Status: 500})
}

// Requirement "Stream failures reach the error hook": before the first
// frame 500, after it 200, a client gone and a chosen status not told.
func TestStreamFailuresTold(t *testing.T) {
	captureCallLog(t)
	for _, c := range []struct {
		name   string
		status int // 0: not told
	}{
		{"uiStreamTest.panicBefore", 500},
		{"uiStreamTest.panicAfter", 200},
		{"uiStreamTest.errAfter", 200},
		{"uiStreamTest.redirectAfter", 200},
		{"uiStreamTest.failAfter", 200},
		{"uiStreamTest.emit", 200},
		{"uiStreamTest.refresh", 200},
		{"uiStreamTest.failBefore", 0},
		{"uiStreamTest.redirectBefore", 0},
		{"uiStreamTest.rows", 0},
	} {
		got := recordFailuresAgain(t)
		body := `[]`
		if c.name == "uiStreamTest.rows" {
			body = `["2"]`
		}
		postAssets(streamPath+c.name, body, "")
		if c.status == 0 {
			wantFailures(t, c.name, got())
			continue
		}
		wantFailures(t, c.name, got(), Failure{Kind: "stream", Name: c.name, Status: c.status})
	}
}

// Scenarios "Function that outlives its limit" and "Client gone".
func TestStreamOutlivedAndGoneTold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		captureCallLog(t)
		got := recordFailures(t)
		streamHold = make(chan struct{})
		postAssets(streamPath+"uiStreamTest.stuck", `[]`, "")
		close(streamHold)
		synctest.Wait()
		wantFailures(t, "outlived", got(), Failure{Kind: "stream", Name: "uiStreamTest.stuck", Status: 200})
	})

	captureCallLog(t)
	got := recordFailuresAgain(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, streamPath+"uiStreamTest.gone", strings.NewReader(`[]`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		Assets().ServeHTTP(httptest.NewRecorder(), r)
	}()
	<-streamWaiting
	cancel()
	streamRelease <- struct{}{}
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the stream did not end")
	}
	wantFailures(t, "client gone", got())
}

// A client that left a stream whose function is slow to notice: the
// function outlives its limit, but the request was over before: no report.
func TestStreamOutlivedAfterTheClientLeftNotTold(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		log := captureCallLog(t)
		got := recordFailures(t)
		streamHold = make(chan struct{})
		ctx, cancel := context.WithCancel(t.Context())
		go func() {
			time.Sleep(100 * time.Millisecond)
			cancel()
		}()
		r := httptest.NewRequestWithContext(ctx, http.MethodPost, streamPath+"uiStreamTest.stuck", strings.NewReader(`[]`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("X-Templstack-Request", "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		Assets().ServeHTTP(httptest.NewRecorder(), r)
		close(streamHold)
		synctest.Wait()
		wantFailures(t, "client gone, slow function", got())
		if strings.Contains(log.String(), "level=ERROR") {
			t.Errorf("logged as an error: %s", log)
		}
	})
}
