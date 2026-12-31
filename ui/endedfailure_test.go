package ui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui/internal/link"
)

// endedFails fails by itself; "chosen" and "outside" are cx.Fail with 403
// and with a status it does not take.
var (
	endedFails = NewResource1("uiEndedTest.fails", func(cx *Cx, how string) (string, error) {
		switch how {
		case "panic":
			panic("boom")
		case "chosen":
			cx.Fail(http.StatusForbidden)
			return "", nil
		case "outside":
			cx.Fail(http.StatusFound)
			return "", nil
		}
		return "", errors.New("boom")
	})

	_ = NewProc0("uiEndedTest.save", func(cx *Cx) string { cx.Refresh(endedFails); return "" }, Refreshes(endedFails))
	_ = NewStream1("uiEndedTest.stream", func(cx *Cx, how string, send func(int) error) error {
		switch how {
		case "context":
			return fmt.Errorf("rows: %w", cx.Err())
		case "send":
			return send(1)
		case "chosen":
			cx.Fail(http.StatusForbidden)
			return errors.New("ignored: a status is chosen")
		case "outside":
			cx.Fail(http.StatusFound)
			return nil
		case "redirect":
			cx.Redirect("/")
			return errors.New("ignored: a redirect wins")
		}
		return errors.New("boom")
	})
)

// endedFailures are functions that fail by themselves behind chain, a page's
// and a resource's: a panic and an error that is not the context's.
func endedFailures(t *testing.T, chain func(http.Handler) http.Handler) map[string]struct {
	h    http.Handler
	send func(h http.Handler, edit func(r *http.Request)) *httptest.ResponseRecorder
	want Failure
} {
	t.Helper()
	withResourceChain(t, "uiEndedTest.fails", chain)
	type failure = struct {
		h    http.Handler
		send func(h http.Handler, edit func(r *http.Request)) *httptest.ResponseRecorder
		want Failure
	}
	out := map[string]failure{}
	for _, how := range []string{"panic", "error"} {
		page := behind(pageChain(chain), route(failing(how), pages(templ.NopComponent)))
		out["page, "+how] = failure{
			http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				page.ServeHTTP(install(rw, r)) // as a generated route handler does
			}),
			func(h http.Handler, edit func(r *http.Request)) *httptest.ResponseRecorder {
				return getPage(h, "/x", edit)
			},
			Failure{Kind: "page"},
		}
		out["resource, "+how] = failure{
			Assets(),
			func(h http.Handler, edit func(r *http.Request)) *httptest.ResponseRecorder {
				return postRuntime(h, resourcePath+"uiEndedTest.fails", `[["`+how+`"]]`, edit)
			},
			Failure{Kind: "resource", Name: "uiEndedTest.fails"},
		}
	}
	return out
}

// A failure of the function's own on a request whose context the chain
// ended is told with the status the client is answered, 503, the error and
// the kind as ever; with 500 when the client went away, for nothing is
// answered.
func TestFailureOfAnEndedRequestToldAsAnswered(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	got := recordFailures(t)
	gone, leave := context.WithCancel(context.Background())
	leave()
	for end, chain := range map[string]func(http.Handler) http.Handler{
		"cancelled": endedChain(context.WithCancel),
		"deadline":  endedChain(passedDeadline),
	} {
		for name, f := range endedFailures(t, chain) {
			t.Run(end+"/"+name, func(t *testing.T) {
				told := len(got())
				rw := f.send(overNetwork(t, f.h), nil)
				f.want.Status = http.StatusServiceUnavailable
				wantFailures(t, "client there", got()[told:], f.want)
				if rw.Code != http.StatusServiceUnavailable {
					t.Errorf("answered %d", rw.Code)
				}
				for _, failure := range got()[told:] {
					panicked := strings.HasSuffix(name, "panic")
					if failure.Err == nil || (failure.Err.Error() == "boom") == panicked || (failure.Panic == "boom") != panicked || (failure.Stack != "") != panicked {
						t.Errorf("told %+v, want the function's boom", failure)
					}
				}

				told = len(got())
				rw = f.send(f.h, parent(gone))
				f.want.Status = http.StatusInternalServerError
				wantFailures(t, "client gone", got()[told:], f.want)
				if rw.Body.Len() != 0 {
					t.Errorf("answered %d %q, want nothing", rw.Code, rw.Body)
				}
			})
		}
	}
}

// endedPage serves page as a route tree's handler does, its POST too,
// behind chain, below the chain of the resources it reads, with the page
// data request on for the rest of the test.
func endedPage(t *testing.T, parent *link.Middleware, chain func(http.Handler) http.Handler, page templ.Component) http.Handler {
	t.Helper()
	withRouteView(t, viewIndex)
	withPageData(t)
	m := pageChain(chain)
	m.Parent = parent
	get := behind(m, route(pageFn(page), nil))
	h := http.NewServeMux()
	h.Handle("GET /x", get)
	h.Handle("POST /x", formPost(get))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(install(rw, r)) // as a generated route handler does
	})
}

// endedAtEndpoints is endedChain for the requests of endpoints alone: a
// page below it runs on.
func endedAtEndpoints(next http.Handler) http.Handler {
	ended := endedChain(context.WithCancel)(next)
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, AssetsPath) {
			ended.ServeHTTP(rw, r)
			return
		}
		next.ServeHTTP(rw, r)
	})
}

// endedRead is a page that reads endedFails and, as generated templ code,
// stops on its context's error first.
var endedRead = templ.ComponentFunc(func(ctx context.Context, _ io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	endedFails.Get(ctx, "error")
	return nil
})

// What the hook is told on every way a request runs a function whose
// context a chain ended, the client still there: the status answered, the
// function's own error, and nothing for a chosen status, a redirect or the
// context's error. A read that rides in a mutation's answer is told with
// 500: it is left out of an answer that is sent. In a view navigation the
// page's chain may end the context of the render alone: the read that
// failed before it is told with the 503 of the render's end.
func TestEndedRequestToldOnEveryPath(t *testing.T) {
	setDev(t, false)
	captureCallLog(t)
	const read = `[["uiEndedTest.fails",["error"]]]`
	ended, open := endedChain(context.WithCancel), passOn
	resource := Failure{Kind: "resource", Name: "uiEndedTest.fails", Status: 503}
	stream := Failure{Kind: "stream", Name: "uiEndedTest.stream", Status: 503}
	endpoint := func(path string) func(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
		return func(t *testing.T, _ http.Handler) *httptest.ResponseRecorder {
			path, how, _ := strings.Cut(path, " ")
			return postRuntime(overNetwork(t, Assets()), path, how, nil)
		}
	}
	document := func(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
		return getPage(overNetwork(t, h), "/x", nil)
	}
	view := func(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
		return postView(overNetwork(t, h), "/x", read, "frame", "", nil)
	}
	for _, c := range []struct {
		name        string
		page, chain func(http.Handler) http.Handler // the page's chain, the endpoints'
		shows       templ.Component
		send        func(t *testing.T, h http.Handler) *httptest.ResponseRecorder
		status      int
		err         string
		want        []Failure
	}{
		{"page data request", open, endedAtEndpoints, endedRead, func(t *testing.T, h http.Handler) *httptest.ResponseRecorder {
			return postData(overNetwork(t, h), "/x", read, nil)
		}, 503, "boom", []Failure{resource}},
		{"view navigation, the read's chain", open, endedAtEndpoints, endedRead, view, 503, "boom", []Failure{resource}},
		{"view navigation, the page's chain", ended, open, endedRead, view, 503, "boom", []Failure{resource}},
		{"rider", open, endedAtEndpoints, endedRead, endpoint(callPath + "uiEndedTest.save " + rideBody(`[]`, `["uiEndedTest.fails",["error"]]`)), 200, "boom",
			[]Failure{{Kind: "resource", Name: "uiEndedTest.fails", Status: 500}}},
		{"page, chosen", ended, open, Fail(403), document, 503, "", nil},
		{"page, outside", ended, open, Fail(302), document, 503, "status 302 is not from 400 to 599", []Failure{{Kind: "page", Status: 503}}},
		{"resource, chosen", open, endedAtEndpoints, endedRead, endpoint(resourcePath + `uiEndedTest.fails [["chosen"]]`), 503, "", nil},
		{"resource, outside", open, endedAtEndpoints, endedRead, endpoint(resourcePath + `uiEndedTest.fails [["outside"]]`), 503, "status 302 is not from 400 to 599", []Failure{resource}},
		{"stream", open, endedAtEndpoints, endedRead, endpoint(streamPath + `uiEndedTest.stream ["error"]`), 503, "boom", []Failure{stream}},
		{"stream, outside", open, endedAtEndpoints, endedRead, endpoint(streamPath + `uiEndedTest.stream ["outside"]`), 503, "status 302 is not from 400 to 599", []Failure{stream}},
		{"stream, chosen", open, endedAtEndpoints, endedRead, endpoint(streamPath + `uiEndedTest.stream ["chosen"]`), 503, "", nil},
		{"stream, redirect", open, endedAtEndpoints, endedRead, endpoint(streamPath + `uiEndedTest.stream ["redirect"]`), 503, "", nil},
		{"stream, the context's", open, endedAtEndpoints, endedRead, endpoint(streamPath + `uiEndedTest.stream ["context"]`), 503, "", nil},
		{"stream, send's", open, endedAtEndpoints, endedRead, endpoint(streamPath + `uiEndedTest.stream ["send"]`), 503, "", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := withResourceChain(t, "uiEndedTest.fails", c.chain)
			withItemChain(t, streamEndpoint.key, "uiEndedTest.stream", c.chain)
			got := recordFailures(t)
			rw := c.send(t, endedPage(t, m, c.page, c.shows))
			if rw.Code != c.status {
				t.Errorf("answered %d %q, want %d", rw.Code, rw.Body, c.status)
			}
			wantFailures(t, "told", got(), c.want...)
			for _, f := range got() {
				if !strings.Contains(f.Err.Error(), c.err) {
					t.Errorf("told %v, want %q", f.Err, c.err)
				}
			}
		})
	}
}

// A stream's own error is not told once its client went away, as nothing
// else of a stream is then: any client can leave.
func TestEndedStreamClientGoneNotTold(t *testing.T) {
	captureCallLog(t)
	withItemChain(t, streamEndpoint.key, "uiEndedTest.stream", endedChain(context.WithCancel))
	got := recordFailures(t)
	gone, leave := context.WithCancel(context.Background())
	leave()
	rw := postRuntime(Assets(), streamPath+"uiEndedTest.stream", `["error"]`, parent(gone))
	if wantFailures(t, "told", got()); rw.Body.Len() != 0 {
		t.Errorf("answered %d %q", rw.Code, rw.Body)
	}
}

// leavingLog is a log whose first line at level error has the client leave.
type leavingLog struct {
	slog.Handler
	leave func()
}

func (l leavingLog) Handle(ctx context.Context, line slog.Record) error {
	if line.Level == slog.LevelError {
		l.leave()
	}
	return nil
}

// A client that leaves between the log's line and the answer changes
// neither: the status told is the one written.
func TestClientLeavesWhileTheFailureIsTold(t *testing.T) {
	setDev(t, false)
	captureCallLog(t) // restores the log
	quiet := slog.Default().Handler()
	got := recordFailures(t)
	chain := endedChain(context.WithCancel)
	withItemChain(t, streamEndpoint.key, "uiEndedTest.stream", chain)
	paths := endedFailures(t, chain)
	for name, send := range map[string]func(edit func(r *http.Request)) *httptest.ResponseRecorder{
		"page": func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return paths["page, error"].send(paths["page, error"].h, edit)
		},
		"resource": func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return paths["resource, error"].send(Assets(), edit)
		},
		"stream": func(edit func(r *http.Request)) *httptest.ResponseRecorder {
			return postRuntime(Assets(), streamPath+"uiEndedTest.stream", `["error"]`, edit)
		},
	} {
		client, leave := context.WithCancel(context.Background())
		slog.SetDefault(slog.New(leavingLog{quiet, leave}))
		told := len(got())
		rw := send(parent(client))
		if list := got()[told:]; client.Err() == nil || len(list) != 1 || list[0].Status != 503 || rw.Code != 503 || rw.Body.Len() == 0 {
			t.Errorf("%s: answered %d %q, told %+v", name, rw.Code, rw.Body, list)
		}
		leave()
	}
}
