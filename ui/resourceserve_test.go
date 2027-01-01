package ui

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// postResource sends body to the resource name with the headers the
// browser runtime sends; edit changes the request before it is served.
func postResource(name, body string, edit func(r *http.Request)) *httptest.ResponseRecorder {
	return postRuntime(newResourceHandler(), resourcePath+name, body, edit)
}

// Scenario "Two sets": one item per set, in order, [TYPE, VALUE] as a
// procedure's result is written; the answer is no one else's.
func TestResourceEndpointAnswer(t *testing.T) {
	rw := postResource("uiResourceTest.rows", `[["1"],["0"],["2"]]`, nil)
	want := `[["[{ID:i,Title:t}]",[{"ID":"1","Title":"row 1 <-->"}]],["[{ID:i,Title:t}]",[]],["[{ID:i,Title:t}]",[{"ID":"1","Title":"row 1 <-->"},{"ID":"2","Title":"row 2 <-->"}]]]`
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("%d %s\nwant %s", rw.Code, rw.Body, want)
	}
	h := rw.Header()
	if h.Get("Content-Type") != "application/json" || h.Get("Cache-Control") != "no-store" || h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers %v", h)
	}
}

// Every check of a procedure call, in its order, before any function
// runs; scenarios "Too many sets" and the other bodies refused.
func TestResourceEndpointRefusals(t *testing.T) {
	set := func(n int) string { return `["` + fmt.Sprint(n) + `"]` }
	many := make([]string, maxResourceSets+1)
	for i := range many {
		many[i] = set(i)
	}
	for _, c := range []struct {
		name, resource, body string
		edit                 func(r *http.Request)
		status               int
	}{
		{"unknown name", "uiResourceTest.none", `[["1"]]`, nil, http.StatusNotFound},
		{"a procedure's name", "uiCallTest.count", `[["1"]]`, nil, http.StatusNotFound},
		{"GET", "uiResourceTest.rows", "", func(r *http.Request) { r.Method = http.MethodGet }, http.StatusMethodNotAllowed},
		{"no request header", "uiResourceTest.rows", `[["1"]]`, func(r *http.Request) { r.Header.Del(requestHeader) }, http.StatusForbidden},
		{"another site", "uiResourceTest.rows", `[["1"]]`, func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }, http.StatusForbidden},
		{"another origin", "uiResourceTest.rows", `[["1"]]`, func(r *http.Request) {
			r.Header.Del("Sec-Fetch-Site")
			r.Header.Set("Origin", "https://evil.example")
		}, http.StatusForbidden},
		{"another build", "uiResourceTest.rows", `[["1"]]`, func(r *http.Request) { r.Header.Set(pageHeader, "old") }, http.StatusPreconditionFailed},
		{"not JSON", "uiResourceTest.rows", `[["1"]]`, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, http.StatusUnsupportedMediaType},
		{"too large", "uiResourceTest.rows", `[["` + strings.Repeat("1", maxBody) + `"]]`, nil, http.StatusRequestEntityTooLarge},
		{"empty", "uiResourceTest.rows", `[]`, nil, http.StatusBadRequest},
		{"33 sets", "uiResourceTest.rows", "[" + strings.Join(many, ",") + "]", nil, http.StatusBadRequest},
		{"a set twice", "uiResourceTest.rows", `[["1"],["2"],["1"]]`, nil, http.StatusBadRequest},
		{"too many arguments", "uiResourceTest.rows", `[["1","2"]]`, nil, http.StatusBadRequest},
		{"too few arguments", "uiResourceTest.rows", `[[]]`, nil, http.StatusBadRequest},
		{"a number", "uiResourceTest.rows", `[[1]]`, nil, http.StatusBadRequest},
		{"not canonical", "uiResourceTest.rows", `[["01"]]`, nil, http.StatusBadRequest},
		{"a set not an array", "uiResourceTest.rows", `["1"]`, nil, http.StatusBadRequest},
		{"an object", "uiResourceTest.rows", `{"args":[["1"]]}`, nil, http.StatusBadRequest},
		{"data after the body", "uiResourceTest.rows", `[["1"]] [["2"]]`, nil, http.StatusBadRequest},
		{"a bad set after good ones", "uiResourceTest.rows", `[["1"],["2"],[true]]`, nil, http.StatusBadRequest},
		{"no body", "uiResourceTest.rows", ``, nil, http.StatusBadRequest},
	} {
		before := resourceRuns.Load()
		rw := postResource(c.resource, c.body, c.edit)
		if rw.Code != c.status {
			t.Errorf("%s: %d %q, want %d", c.name, rw.Code, rw.Body, c.status)
		}
		if runs := resourceRuns.Load() - before; runs != 0 {
			t.Errorf("%s: %d runs", c.name, runs)
		}
	}
	// 32 sets pass.
	if rw := postResource("uiResourceTest.rows", "["+strings.Join(many[:maxResourceSets], ",")+"]", nil); rw.Code != http.StatusOK {
		t.Errorf("32 sets: %d %q", rw.Code, rw.Body)
	}
	// A resource's name is no procedure.
	if rw := postCall("uiResourceTest.rows", `["1"]`, nil); rw.Code != http.StatusNotFound {
		t.Errorf("as a call: %d", rw.Code)
	}
}

// Scenario "One set fails": each set gets its own item; a failure is
// logged once per set, with kind resource; nothing of one set reaches
// another.
func TestResourceEndpointItems(t *testing.T) {
	failures := recordFailures(t)
	rw := postResource("uiResourceTest.how", `[["a"],["fail"],["error"],["panic"],["bad status"],["fail and error"],["b"]]`, nil)
	if want := `[["t","a"],[404],[500],[500],[500],[410],["t","b"]]`; rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("%d %s, want %s", rw.Code, rw.Body, want)
	}
	if strings.Contains(rw.Body.String(), "secret") || strings.Contains(rw.Body.String(), "store down") {
		t.Errorf("a failure's detail in the answer: %s", rw.Body)
	}
	wantFailures(t, "items", failures(),
		Failure{Kind: "resource", Name: "uiResourceTest.how", Status: 500},
		Failure{Kind: "resource", Name: "uiResourceTest.how", Status: 500},
		Failure{Kind: "resource", Name: "uiResourceTest.how", Status: 500})
}

// A redirect ends the request: the sets after it do not run, and the
// answer is a call's redirect answer.
func TestResourceEndpointRedirect(t *testing.T) {
	before := resourceRuns.Load()
	rw := postResource("uiResourceTest.how", `[["a"],["redirect"],["b"]]`, nil)
	if rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/signin" || rw.Body.Len() != 0 {
		t.Errorf("%d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 2 {
		t.Errorf("%d runs, want 2", runs)
	}
}

// Scenario "Middleware first": the chain runs before the body is read; its
// refusal and its redirect are the answer, and nothing runs.
func TestResourceEndpointMiddleware(t *testing.T) {
	withResourceChain(t, "uiResourceTest.rows", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			switch r.Header.Get("X-Test") {
			case "refuse":
				http.Error(rw, "403 forbidden", http.StatusForbidden)
			case "redirect":
				http.Redirect(rw, r, "/signin", http.StatusSeeOther)
			default:
				next.ServeHTTP(rw, r)
			}
		})
	})
	before := resourceRuns.Load()
	if rw := postResource("uiResourceTest.rows", `not json`, func(r *http.Request) { r.Header.Set("X-Test", "refuse") }); rw.Code != http.StatusForbidden {
		t.Errorf("refused: %d %q", rw.Code, rw.Body)
	}
	if rw := postResource("uiResourceTest.rows", `[["1"]]`, func(r *http.Request) { r.Header.Set("X-Test", "redirect") }); rw.Code != http.StatusNoContent || rw.Header().Get(redirectHeader) != "/signin" {
		t.Errorf("redirect: %d %v", rw.Code, rw.Header())
	}
	if runs := resourceRuns.Load() - before; runs != 0 {
		t.Errorf("%d runs", runs)
	}
	if rw := postResource("uiResourceTest.rows", `[["1"]]`, nil); rw.Code != http.StatusOK {
		t.Errorf("handed on: %d %q", rw.Code, rw.Body)
	}
}

// Scenarios "A flash on the wire" and the other writes: each set that
// writes is a [500], logged naming the resource; the answer carries no
// cookie, flash, event or refresh. Scenario "Reading the session": reads
// work.
func TestResourceEndpointReadOnly(t *testing.T) {
	failures := recordFailures(t)
	for what := range resourceWrites {
		seen := len(failures())
		rw := postAssets(resourcePath+"uiResourceTest.how", `[[`+fmt.Sprintf("%q", what)+`],["after"]]`, "")
		if rw.Body.String() != `[[500],["t","after"]]` {
			t.Errorf("%s: %d %q", what, rw.Code, rw.Body)
		}
		for _, h := range []string{"Set-Cookie", flashHeader, emitHeader, refreshHeader, resourcesHeader, refreshPageHeader} {
			if rw.Header().Get(h) != "" {
				t.Errorf("%s: %s %q", what, h, rw.Header().Get(h))
			}
		}
		if told := failures()[seen:]; len(told) != 1 || told[0].Kind != "resource" || !strings.Contains(fmt.Sprint(told[0].Err), `resource "uiResourceTest.how" only reads`) {
			t.Errorf("%s: told %+v", what, told)
		}
	}
	// A carried flash stays for the page that shows it: no deleting cookie.
	flash, _ := testCookie(flashCookie, "info:saved", false)
	if rw := postAssets(resourcePath+"uiResourceTest.how", `[["ui.Flashed"]]`, flash.Name+"="+flash.Value); rw.Body.String() != `[[500]]` || len(rw.Result().Cookies()) != 0 {
		t.Errorf("flash carried: %q %v", rw.Body, rw.Header())
	}
	cookie := wireName(false, "pref") + "=dark; " + wireName(false, sessionCookie) + "=" + plantedToken
	rw := postAssets(resourcePath+"uiResourceTest.how", `[["cookie"],["session"]]`, cookie)
	if want := `[["t","dark"],["t","` + id(plantedToken) + `"]]`; rw.Body.String() != want {
		t.Errorf("reads: %q, want %s", rw.Body, want)
	}
}

// A deadline a middleware set that passes during the batch, the client
// still there, answers 503: the sets after it do not run.
func TestResourceEndpointDeadline(t *testing.T) {
	withResourceChain(t, "uiResourceTest.how", func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			ctx, cancel := context.WithTimeout(r.Context(), 20*time.Millisecond)
			defer cancel()
			next.ServeHTTP(rw, r.WithContext(ctx))
		})
	})
	before := resourceRuns.Load()
	rw := postResource("uiResourceTest.how", `[["a"],["wait"],["b"]]`, nil)
	if rw.Code != http.StatusServiceUnavailable || strings.Contains(rw.Body.String(), "late") {
		t.Errorf("%d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if runs := resourceRuns.Load() - before; runs != 2 {
		t.Errorf("%d runs, want 2", runs)
	}
	// The deadline passes during the last set, whose function returns the
	// context's error: 503 too, and no failure logged.
	failures := recordFailures(t)
	if rw := postResource("uiResourceTest.how", `[["a"],["wait error"]]`, nil); rw.Code != http.StatusServiceUnavailable {
		t.Errorf("last set: %d %v %q", rw.Code, rw.Header(), rw.Body)
	}
	if told := failures(); len(told) != 0 {
		t.Errorf("told %+v", told)
	}
	// A function that panics there failed for a reason of its own: 503 as
	// well, nothing of the panic in the answer, and the failure logged and
	// told once, as a procedure's is, with the status answered.
	failures = recordFailuresAgain(t)
	rw = postResource("uiResourceTest.how", `[["a"],["wait panic"],["b"]]`, nil)
	if rw.Code != http.StatusServiceUnavailable || strings.Contains(rw.Body.String(), "secret") {
		t.Errorf("a late panic: %d %q", rw.Code, rw.Body)
	}
	wantFailures(t, "a late panic", failures(), Failure{Kind: "resource", Name: "uiResourceTest.how", Status: 503})
}

// A resource of another visitor's page is read and marked.
func TestResourceVisitor(t *testing.T) {
	testReadVisitor(t, http.StatusOK, func(edit func(r *http.Request)) (int, http.Header) {
		rw := postRuntime(Assets(), resourcePath+"uiVisitorTest.resource", `[["1"]]`, edit)
		return rw.Code, rw.Result().Header
	})
}
