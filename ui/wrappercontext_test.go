package ui

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/ui/internal/link"
)

// A wrapper around the generated Handler() (an application's services in
// the request's context, a deadline) reaches every function the framework
// runs for a request: the keys below stand for what it puts there and for
// what the page's own directory chain stores.
type (
	servicesKey struct{}
	chainKey2   struct{}
)

// wrapperDeadline is the deadline withServices sets.
var wrapperDeadline = time.Now().Add(time.Hour)

// withServices wraps h as an application wraps its Handler(): the value
// "svc" under servicesKey, the deadline wrapperDeadline, cancelled when the
// request ends.
func withServices(h http.Handler) http.Handler { return withServicesUntil(wrapperDeadline, h) }

// withServicesUntil is withServices with the deadline until.
func withServicesUntil(until time.Time, h http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithDeadline(context.WithValue(r.Context(), servicesKey{}, "svc"), until)
		defer cancel()
		h.ServeHTTP(rw, r.WithContext(ctx))
	})
}

// ctxRun is what one run of uiCtxTest.read saw of its context.
type ctxRun struct {
	text     string
	deadline time.Time
	ctx      context.Context
}

// ctxSeen holds the runs of uiCtxTest.read and the values its audience
// function saw.
var ctxSeen struct {
	sync.Mutex
	runs      []ctxRun
	audiences []string
}

// takeCtxSeen returns the runs and audience values since the last call.
func takeCtxSeen() (runs []ctxRun, audiences []string) {
	ctxSeen.Lock()
	defer ctxSeen.Unlock()
	runs, audiences = ctxSeen.runs, ctxSeen.audiences
	ctxSeen.runs, ctxSeen.audiences = nil, nil
	return runs, audiences
}

// ctxRead is a live resource that tells what its context holds: the
// wrapper's value from cx and from the request's context, and the value
// the page's chain stored. "wait" ends with the context.
var (
	ctxRead = NewResource1("uiCtxTest.read", func(cx *Cx, how string) (string, error) {
		services, _ := cx.Value(servicesKey{}).(string)
		request, _ := cx.Request().Context().Value(servicesKey{}).(string)
		chain, _ := cx.Value(chainKey2{}).(string)
		deadline, _ := cx.Deadline()
		out := fmt.Sprintf("services=%s request=%s chain=%s", services, request, chain)
		ctxSeen.Lock()
		ctxSeen.runs = append(ctxSeen.runs, ctxRun{out, deadline, cx.Context()})
		ctxSeen.Unlock()
		if how == "wait" {
			<-cx.Done()
			return "", cx.Err()
		}
		return out, nil
	}, Live(Audience(func(ctx context.Context) string {
		services, _ := ctx.Value(servicesKey{}).(string)
		deadline, _ := ctx.Deadline()
		ctxSeen.Lock()
		ctxSeen.audiences = append(ctxSeen.audiences, services+" "+deadline.Format(time.RFC3339Nano))
		ctxSeen.Unlock()
		return "aud-" + services
	})))

	_ = NewProc0("uiCtxTest.save", func(cx *Cx) string { cx.Refresh(ctxRead); return "" }, Refreshes(ctxRead))
	_ = NewForm("uiCtxTest.saveForm", func(cx *Cx, in struct{ Case string }) error {
		cx.Stay()
		cx.Refresh(ctxRead)
		return nil
	}, Refreshes(ctxRead))
)

// ctxChain stores "chain" under chainKey2, as a page's directory chain
// stores what its pages read.
func ctxChain(next http.Handler) http.Handler {
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(rw, r.WithContext(context.WithValue(r.Context(), chainKey2{}, "chain")))
	})
}

// ctxServer is an application whose handlers sit behind a wrapper: the
// endpoints (Assets), the page /posts/{id} reading uiCtxTest.read of its
// id behind the chain m, and a route tree's page with a form behind m.
type ctxServer struct {
	assets, page, form http.Handler
	frame              string
}

func newCtxServer(t *testing.T, wrap func(http.Handler) http.Handler, m *link.Middleware) ctxServer {
	t.Helper()
	withRouteView(t, viewIndex)
	withPageData(t)
	page := behind(m, Page(func(r *http.Request) templ.Component {
		region := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			_, err := io.WriteString(w, "<p>"+ctxRead.Get(render.WithConsumer(ctx), r.PathValue("id"))+"</p>")
			return err
		})
		return Wrap(layoutOf(shownFrame), PageRegion(region))
	}))
	mux := http.NewServeMux()
	mux.Handle("GET /posts/{id}", page)
	mux.Handle("POST /posts/{id}", formPost(page))
	pages := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
	form := formPost(behind(m, editPage(false)))
	forms := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		form.ServeHTTP(rw, r)
	})
	s := ctxServer{assets: wrap(Assets()), page: wrap(pages), form: wrap(forms)}
	_, s.frame = navigation(s.page, "/posts/x", nil)
	return s
}

// ctxPath is a way a read of uiCtxTest.read runs, with how as its
// argument: send serves it through the server's wrapper, edit changing the
// request first.
type ctxPath struct {
	name string
	// audience is set for a path that asks the live resource's audience:
	// the ones that carry its generation.
	audience bool
	send     func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder
}

var ctxPaths = []ctxPath{
	{"endpoint", false, func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodPost, resourcePath+"uiCtxTest.read", strings.NewReader(`[["`+how+`"]]`))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set(requestHeader, "1")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		return serveWith(s.assets, r, edit)
	}},
	{"page data request", false, func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return postData(s.page, "/posts/"+how, `[["uiCtxTest.read",["`+how+`"]]]`, edit)
	}},
	{"view navigation", true, func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return postView(s.page, "/posts/"+how, `[["uiCtxTest.read",["`+how+`"]]]`, s.frame, "", edit)
	}},
	{"inline render", true, func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return getPage(s.page, "/posts/"+how, edit)
	}},
	{"procedure's answer", true, func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return postCallTo(s.assets, "uiCtxTest.save", rideBody(`[]`, `["uiCtxTest.read",["`+how+`"]]`), edit)
	}},
	{"form's answer", true, func(s ctxServer, how string, edit func(r *http.Request)) *httptest.ResponseRecorder {
		return submit(s.form, "/items?_form=uiCtxTest.saveForm", "Case=stay&"+resourcesValue(`["uiCtxTest.read",["`+how+`"]]`), true, edit)
	}},
}

// serveWith serves r, edit changing it first, through h.
func serveWith(h http.Handler, r *http.Request, edit func(r *http.Request)) *httptest.ResponseRecorder {
	if edit != nil {
		edit(r)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// parent returns an edit that gives the request the context parent.
func parent(ctx context.Context) func(r *http.Request) {
	return func(r *http.Request) { *r = *r.WithContext(ctx) }
}

// Scenario "A wrapper around Handler() puts a value in the context": the
// resource's function reads it, from cx and from cx.Request(), on the
// endpoint, in a page data request, in a view navigation, inline in the
// page's render and in the answer of a procedure and of a form that carry
// it; and so does the audience function of the live resource, which the
// paths that carry its generation ask. The value is the wrapper's alone.
func TestWrapperValueReachesEveryRead(t *testing.T) {
	s := newCtxServer(t, withServices, nil)
	for _, p := range ctxPaths {
		t.Run(p.name, func(t *testing.T) {
			takeCtxSeen()
			rw := p.send(s, "x", nil)
			runs, audiences := takeCtxSeen()
			if want := "services=svc request=svc chain="; !strings.Contains(rw.Body.String(), want) || rw.Code != http.StatusOK {
				t.Errorf("%d %v\n%s\nwant %q", rw.Code, rw.Header(), rw.Body, want)
			}
			if len(runs) == 0 || (len(audiences) == 0) == p.audience {
				t.Fatalf("%d runs, %d audience calls", len(runs), len(audiences))
			}
			for _, run := range runs {
				if run.text != "services=svc request=svc chain=" {
					t.Errorf("the function saw %q", run.text)
				}
			}
			for _, a := range audiences {
				if !strings.HasPrefix(a, "svc ") {
					t.Errorf("the audience function saw %q", a)
				}
			}
		})
	}
}

// Scenario "The wrapper's value at a live connect": the audience function
// of a live resource, asked when a connection lists it, sees the wrapper's
// value and deadline; the generation it names is the audience's, so no
// stale frame follows the open frame.
func TestWrapperValueAtLiveConnect(t *testing.T) {
	server := httptest.NewServer(withServices(Assets()))
	t.Cleanup(server.Close)
	takeCtxSeen()
	c := connect(t, server, resourcesBody(-1, "aud-svc", "uiCtxTest.read"), nil)
	if line := withoutConnID(c.next(t, 5*time.Second)); line != `["open",[],[],30000,"ID",["uiCtxTest.read"]]` {
		t.Fatalf("open frame %s", line)
	}
	c.nothingWithin(t, 200*time.Millisecond)
	_, audiences := takeCtxSeen()
	if want := "svc " + wrapperDeadline.Format(time.RFC3339Nano); len(audiences) == 0 || audiences[0] != want {
		t.Errorf("the audience function saw %q, want %q first", audiences, want)
	}
}

// Scenario "What the page's chain stored": a value the page's directory
// chain put in the request's context is there inline in the page's render
// only. The endpoint, a page data request, a view navigation and the
// answers of a procedure and of a form (whose rider is built from the
// request as it entered the page's middleware) never see it.
func TestPageChainValueOnlyInline(t *testing.T) {
	s := newCtxServer(t, withServices, pageChain(ctxChain))
	for _, p := range ctxPaths {
		t.Run(p.name, func(t *testing.T) {
			takeCtxSeen()
			rw := p.send(s, "x", nil)
			runs, _ := takeCtxSeen()
			want := "services=svc request=svc chain="
			if p.name == "inline render" {
				want += "chain"
			}
			if !strings.Contains(rw.Body.String(), want+"\"") && !strings.Contains(rw.Body.String(), want+"<") {
				t.Errorf("%d\n%s\nwant %q", rw.Code, rw.Body, want)
			}
			for _, run := range runs {
				if run.text != want {
					t.Errorf("the function saw %q, want %q", run.text, want)
				}
			}
		})
	}
}

// Scenario "The wrapper's deadline": it is the deadline of the context of
// every read, and of the audience function's; the wrapper's cancel when
// the request ends cancels it.
func TestWrapperDeadlineAndCancel(t *testing.T) {
	s := newCtxServer(t, withServices, nil)
	for _, p := range ctxPaths {
		t.Run(p.name, func(t *testing.T) {
			takeCtxSeen()
			p.send(s, "x", nil)
			runs, audiences := takeCtxSeen()
			if len(runs) == 0 {
				t.Fatal("no run")
			}
			for _, run := range runs {
				if !run.deadline.Equal(wrapperDeadline) {
					t.Errorf("deadline %v, want %v", run.deadline, wrapperDeadline)
				}
				if err := run.ctx.Err(); err != context.Canceled {
					t.Errorf("after the request: %v, want context canceled", err)
				}
			}
			for _, a := range audiences {
				if want := "svc " + wrapperDeadline.Format(time.RFC3339Nano); a != want {
					t.Errorf("the audience function saw %q, want %q", a, want)
				}
			}
		})
	}
}

// What a read that waits on its context gives each path once the context
// is done, for a client that went away (a cancelled parent) and for a
// deadline that passed: the status, whether the function ran (a mutation's
// rider does not run behind a context that ended), and the body.
type ctxEnded struct {
	cancelled, deadline int
	ran                 int
	body                string
}

var ctxEnds = map[string]ctxEnded{
	// The endpoint's answers: nothing to a client gone, 503 for a deadline.
	"endpoint":          {http.StatusOK, http.StatusServiceUnavailable, 1, ""},
	"page data request": {http.StatusOK, http.StatusServiceUnavailable, 1, ""},
	"view navigation":   {http.StatusOK, http.StatusServiceUnavailable, 1, ""},
	// An inline read that ends with its context fails the render, which
	// answers as the endpoint does: nothing to a client gone, 503 for a
	// deadline, no error page tried, and not told to the error hook.
	"inline render": {http.StatusOK, http.StatusServiceUnavailable, 1, ""},
	// The mutation's answer stands without the rider, which does not run:
	// the browser asks for the read (X-Templstack-Resources).
	"procedure's answer": {http.StatusOK, http.StatusOK, 0, `["t",""]`},
	"form's answer":      {http.StatusNoContent, http.StatusNoContent, 0, ""},
}

// Scenario "The request's context ends": a read that waits on its context
// returns when the client's request context is cancelled, on each path
// (the parent here is cancelled already; nothing sleeps). Nothing is
// answered to a client that went away, the 503 of a deadline is not.
func TestWrapperCancelledParent(t *testing.T) {
	s := newCtxServer(t, withServices, nil)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, p := range ctxPaths {
		t.Run(p.name, func(t *testing.T) {
			told := recordFailures(t)
			takeCtxSeen()
			rw := p.send(s, "wait", parent(ctx))
			runs, _ := takeCtxSeen()
			want := ctxEnds[p.name]
			if rw.Code != want.cancelled || rw.Body.String() != want.body || len(runs) != want.ran {
				t.Errorf("%d %q, %d runs; want %d %q, %d", rw.Code, rw.Body, len(runs), want.cancelled, want.body, want.ran)
			}
			for _, run := range runs {
				if run.ctx.Err() == nil {
					t.Error("the function returned with its context not done")
				}
			}
			if len(told()) != 0 {
				t.Errorf("told %v", told())
			}
		})
	}
}

// Scenario "The wrapper's deadline passed": the read sees its context done
// with the deadline's error and the answers are those of ctxEnds.
func TestWrapperDeadlinePassed(t *testing.T) {
	s := newCtxServer(t, func(h http.Handler) http.Handler { return withServicesUntil(time.Now().Add(-time.Second), h) }, nil)
	for _, p := range ctxPaths {
		t.Run(p.name, func(t *testing.T) {
			told := recordFailures(t)
			takeCtxSeen()
			rw := p.send(s, "wait", nil)
			runs, _ := takeCtxSeen()
			want := ctxEnds[p.name]
			body := rw.Body.String()
			if want.deadline == http.StatusServiceUnavailable {
				want.body = "503 service unavailable\n"
			}
			if rw.Code != want.deadline || body != want.body || len(runs) != want.ran {
				t.Errorf("%d %q, %d runs; want %d %q, %d", rw.Code, body, len(runs), want.deadline, want.body, want.ran)
			}
			for _, run := range runs {
				if err := run.ctx.Err(); err == nil {
					t.Error("the function returned with its context not done")
				}
			}
			if len(told()) != 0 {
				t.Errorf("told %v", told())
			}
		})
	}
}
