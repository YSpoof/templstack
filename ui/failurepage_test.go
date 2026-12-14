package ui

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

var errorPage = pages(text("<p>error</p>"))

// Requirement "Page failures reach the error hook", scenarios "One hook",
// "Panicking page", "Failing page and failing error page" and "Refused
// destination", and a status outside 400 to 599.
func TestPageFailuresTold(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	rec := get(servePage(failing("panic"), errorPage), http.MethodGet)
	wantFailures(t, "panic", got(), Failure{Kind: "page", Status: 500})
	if rec.Code != 500 || got()[0].Panic != "boom" || got()[0].Name != "" {
		t.Errorf("panic: %d %+v", rec.Code, got())
	}

	got = recordFailuresAgain(t)
	rec = get(servePage(failing("error"), pages(failingComponent("panic"), text("<p>up</p>"))), http.MethodGet)
	wantFailures(t, "page and error page", got(), Failure{Kind: "page", Status: 500}, Failure{Kind: "error page", Status: 500})
	if rec.Code != 500 || rec.Body.String() != "<p>up</p>" {
		t.Errorf("page and error page: %d %q", rec.Code, rec.Body)
	}

	got = recordFailuresAgain(t)
	rec = get(servePage(pageFn(Redirect("//evil.example")), errorPage), http.MethodGet)
	wantFailures(t, "refused destination", got(), Failure{Kind: "page", Status: 500})
	if rec.Code != 500 || len(got()) != 1 || !strings.Contains(got()[0].Err.Error(), `"//evil.example"`) {
		t.Errorf("refused destination: %d %+v", rec.Code, got())
	}

	got = recordFailuresAgain(t)
	get(servePage(pageFn(Fail(302)), errorPage), http.MethodGet)
	wantFailures(t, "status 302", got(), Failure{Kind: "page", Status: 500})

	// The 404 error page fails: told with the status it was tried for.
	got = recordFailuresAgain(t)
	get(servePage(func(*http.Request) templ.Component { return noPage }, pages(failingComponent("error"))), http.MethodGet)
	wantFailures(t, "404 error page", got(), Failure{Kind: "error page", Status: 404})
}

// recordFailuresAgain replaces the recording hook with a new one.
func recordFailuresAgain(t *testing.T) func() []Failure {
	errorHook.Store(nil)
	return recordFailures(t)
}

// Requirement "Answers the application chose are not failures".
func TestChosenPageAnswersNotTold(t *testing.T) {
	log := captureCallLog(t)
	got := recordFailures(t)
	for what, h := range map[string]http.Handler{
		"chosen status":          servePage(pageFn(guarded(Fail(403), text("page"))), errorPage),
		"redirect":               servePage(pageFn(Redirect("/signin")), errorPage),
		"unknown path":           servePage(func(*http.Request) templ.Component { return noPage }, errorPage),
		"error page passed over": servePage(pageFn(Fail(401)), pages(guarded(Fail(403), text("x")), text("ok"))),
		"not found":              servePage(pageFn(NotFound(text("gone"))), errorPage),
	} {
		get(h, http.MethodGet)
		if len(got()) != 0 {
			t.Errorf("%s: told %+v", what, got())
		}
	}
	if log.Len() != 0 {
		t.Errorf("log %s", log)
	}
}

// Requirement "The error hook runs after the answer": the answer is whole
// when the hook runs, the same with and without a hook, the hook reads a
// value a handler around the page put in the context, and cannot set a
// cookie.
func TestHookAfterTheAnswer(t *testing.T) {
	log := captureCallLog(t)
	type idKey struct{}
	page := servePage(failing("panic"), errorPage)
	around := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		page.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), idKey{}, "req-7")))
	})
	without := get(around, http.MethodGet)

	rec := httptest.NewRecorder()
	var code int
	var body, id string
	hookTo(t, func(r *http.Request, f Failure) {
		code, body = rec.Code, rec.Body.String()
		id, _ = r.Context().Value(idKey{}).(string)
		SetCookie(r.Context(), "late", "1", 0)
	})
	around.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/x", nil))
	if code != 500 || body != "<p>error</p>" || id != "req-7" {
		t.Errorf("hook saw %d %q, id %q", code, body, id)
	}
	if rec.Code != without.Code || rec.Body.String() != without.Body.String() || !reflect.DeepEqual(rec.Header(), without.Header()) {
		t.Errorf("with a hook %d %v %q, without %d %v %q", rec.Code, rec.Header(), rec.Body, without.Code, without.Header(), without.Body)
	}
	if !strings.Contains(log.String(), "ui: error hook panicked") || !strings.Contains(log.String(), "already written") {
		t.Errorf("log %s", log)
	}
}

// boomWith panics; its argument is not in the stack.
//
//go:noinline
func boomWith(value string) templ.Component { panic("boom") }

// Scenario "No argument values in the stack".
func TestFailureStackHoldsNoArguments(t *testing.T) {
	log := captureCallLog(t)
	got := recordFailures(t)
	h := servePage(func(r *http.Request) templ.Component { return boomWith(r.URL.Query().Get("v")) }, errorPage)
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/x?v=secret", nil))
	if len(got()) != 1 || !strings.Contains(got()[0].Stack, "ui.boomWith") || strings.Contains(got()[0].Stack, "secret") ||
		strings.Contains(got()[0].Err.Error(), "secret") || strings.Contains(log.String(), "secret") {
		t.Errorf("told %+v, log %s", got(), log)
	}
}

// handTwice hands every request on twice.
func handTwice(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		next.ServeHTTP(w, r)
	})
}

// dropContext hands on a request whose context does not derive from its
// own.
func dropContext(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.Background()))
	})
}

func panicking(http.Handler) http.Handler {
	return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("middleware broke") })
}

func redirectAway(http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "//evil.example", http.StatusSeeOther)
	})
}

// Requirement "Middleware and rule failures reach the error hook":
// scenarios "Handed on twice", "Refused middleware redirect", "Panicking
// middleware", and a lost context, told at once.
func TestMiddlewareFailuresTold(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	page := servePage(pageFn(text("page")), errorPage)
	get(behind(registerChain(nil, "example.com/hook/twice", handTwice), page), http.MethodGet)
	wantFailures(t, "twice", got(), Failure{Kind: "middleware", Status: 500})

	got = recordFailuresAgain(t)
	get(behind(registerChain(nil, "example.com/hook/lost", dropContext), page), http.MethodGet)
	wantFailures(t, "lost context", got(), Failure{Kind: "middleware", Status: 500})

	got = recordFailuresAgain(t)
	func() {
		defer func() { _ = recover() }()
		get(behind(registerChain(nil, "example.com/hook/panic", panicking), page), http.MethodGet)
	}()
	wantFailures(t, "panicking middleware", got())

	got = recordFailuresAgain(t)
	m := registerChain(nil, "example.com/hook/away", redirectAway)
	h := http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		r, report := collectFailures(r)
		defer report()
		serveBehind(rw, r, m, func(http.ResponseWriter, *http.Request) {})
	})
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, httptest.NewRequest(http.MethodPost, callPath+"hello.sign", nil))
	wantFailures(t, "refused middleware redirect", got(), Failure{Kind: "procedure", Name: "hello.sign", Status: 500})
	if rw.Code != 500 || len(got()) != 1 || !strings.Contains(got()[0].Err.Error(), "//evil.example") {
		t.Errorf("refused middleware redirect: %d %+v", rw.Code, got())
	}
}

// A rule's destination refused when it is answered (an origin no longer
// admitted, which Rules cannot see) is a page failure.
func TestRuleFailureTold(t *testing.T) {
	captureCallLog(t)
	got := recordFailures(t)
	admit(t, "https://pay.example")
	rr, err := newRedirectRule(Rule{Path: "/pay", Redirect: "https://pay.example/", Status: http.StatusFound})
	if err != nil {
		t.Fatal(err)
	}
	allowed.Delete("https://pay.example")
	rw := httptest.NewRecorder()
	rr.ServeHTTP(rw, httptest.NewRequest(http.MethodGet, "/pay", nil))
	wantFailures(t, "rule", got(), Failure{Kind: "page", Status: 500})
	if rw.Code != 500 {
		t.Errorf("%d", rw.Code)
	}
}

// A destination refused for its length alone is the visitor's doing (a
// ?next= built from a long request URI): 414, neither told nor logged. One
// refused for anything else stays a 500, told.
func TestTooLongDestinationNotTold(t *testing.T) {
	long := "/signin?next=/?a=" + strings.Repeat("a", 4100)
	log := captureCallLog(t)
	got := recordFailures(t)
	if rec := get(servePage(pageFn(Redirect(long)), errorPage), http.MethodGet); rec.Code != http.StatusRequestURITooLong {
		t.Errorf("page: %d", rec.Code)
	}
	m := registerChain(nil, "example.com/hook/long", func(http.Handler) http.Handler {
		return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) { http.Redirect(rw, r, long, http.StatusSeeOther) })
	})
	rw := httptest.NewRecorder()
	serveBehind(rw, httptest.NewRequest(http.MethodPost, callPath+"hello.sign", nil), m, func(http.ResponseWriter, *http.Request) {})
	if rw.Code != http.StatusRequestURITooLong {
		t.Errorf("middleware: %d", rw.Code)
	}
	wantFailures(t, "too long", got())
	if log.Len() != 0 {
		t.Errorf("logged: %s", log)
	}
	for _, to := range []string{long + `\`, "https://not.admitted.example/" + strings.Repeat("a", 4100)} {
		got = recordFailuresAgain(t)
		if rec := get(servePage(pageFn(Redirect(to)), errorPage), http.MethodGet); rec.Code != http.StatusInternalServerError {
			t.Errorf("%.40s: %d", to, rec.Code)
		}
		wantFailures(t, "refused otherwise", got(), Failure{Kind: "page", Status: 500})
	}
}
