package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/a-h/templ"
)

// failureRow is an answer of a chosen failure in browser/testdata/protocol.json,
// which the node tests that fake the server answer with.
type failureRow struct {
	// Request is the request kind: document, navigate (a page fetched for
	// navigation in place), procedure or shard.
	Request string `json:"request"`
	// ErrorPage marks a page answer whose body is an error page rendered
	// with Status; Body is the body of any other.
	ErrorPage bool   `json:"errorPage"`
	Status    int    `json:"status"`
	Type      string `json:"type"`
	Body      string `json:"body"`
	// Headers holds a header's value, BUILD for the build, or null for a
	// header the answer does not carry.
	Headers map[string]*string `json:"headers"`
	// Failed is what the runtime's Failed() shows for the answer, given
	// for the stale answer and another visitor's only (browser/stale.js).
	Failed string `json:"failed"`
}

// The procedure and shard that fail with the status they are given.
var (
	failStatusProc  = NewProc1("uiFailTest.status", func(cx *Cx, status int) int { cx.Fail(status); return 0 })
	failStatusShard = NewShard1("uiFailTest.shardStatus", func(status int) templ.Component { return Fail(status) })
)

// answerTo answers the request row describes with the server's handlers.
func answerTo(t *testing.T, row failureRow) *httptest.ResponseRecorder {
	t.Helper()
	switch row.Request {
	case "procedure":
		return postCall("uiFailTest.status", fmt.Sprintf(`["%d"]`, row.Status), nil)
	case "shard":
		return postShard("uiFailTest.shardStatus", fmt.Sprintf(`{"instance":"1","args":["%d"],"signals":{}}`, row.Status), nil)
	case "document", "navigate":
		var errorPages func(*http.Request, int) []func() templ.Component
		if row.ErrorPage {
			errorPages = statusPages(showStatus("error"))
		}
		return serve(route(pageFn(Fail(row.Status)), errorPages), http.MethodGet, row.Request == "navigate")
	}
	t.Fatalf("unknown request kind %q", row.Request)
	return nil
}

func TestSharedFailureAnswers(t *testing.T) {
	var protocol struct {
		// Checked by TestSharedProtocolNames.
		Headers      []string `json:"headers"`
		HeadMarker   string   `json:"headMarker"`
		RegionMarker string   `json:"regionMarker"`
		Attributes   []string `json:"attributes"`
		// Checked by TestStaleSharedAnswer.
		Stale failureRow `json:"stale"`
		// Checked by TestVisitorSharedAnswer.
		Visitor failureRow `json:"visitor"`
		// Read by the runtime's tests only (browser/transition.js).
		TransitionTypes []string `json:"transitionTypes"`

		Failures []failureRow `json:"failures"`
	}
	readShared(t, "protocol.json", &protocol)
	withTokens(t, true)
	kinds := map[string]bool{}
	for _, row := range protocol.Failures {
		what := fmt.Sprintf("%s %d, error page %v", row.Request, row.Status, row.ErrorPage)
		kinds[row.Request] = true
		rec := answerTo(t, row)
		body := row.Body
		if row.ErrorPage {
			body = fmt.Sprintf("<h1>error %d</h1>", row.Status)
		}
		if rec.Code != row.Status || rec.Body.String() != body || rec.Header().Get("Content-Type") != row.Type {
			t.Errorf("%s: %d %q %q", what, rec.Code, rec.Header().Get("Content-Type"), rec.Body)
		}
		for name, value := range row.Headers {
			want := ""
			switch {
			case value == nil:
			case *value == "BUILD":
				want = currentBuild()
			default:
				want = *value
			}
			if got := rec.Header().Get(name); got != want {
				t.Errorf("%s: %s %q, want %q", what, name, got, want)
			}
		}
	}
	if len(kinds) != 4 || len(protocol.Failures) < 6 {
		t.Errorf("%d rows of %d request kinds", len(protocol.Failures), len(kinds))
	}
}
