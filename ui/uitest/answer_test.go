package uitest

import (
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
)

// Requirement "Answers": the redirect answer of a call, and a path that
// names no page.
func TestAnswers(t *testing.T) {
	c := New(t, fixture.App())
	if a := c.Call(fixture.SignOut); a.Status != http.StatusNoContent || a.Redirect() != "/" {
		t.Errorf("redirect in place: %d %q", a.Status, a.Redirect())
	}
	if a := c.Get("/nowhere"); a.Status != http.StatusNotFound || !strings.Contains(a.Clean(), `<h1 class="missing">Not found: /nowhere</h1>`) {
		t.Errorf("not found: %d %q", a.Status, a.Body)
	}
	if a := c.Get("/"); a.Redirect() != "" {
		t.Errorf("a page redirects to %q", a.Redirect())
	}
}

// Requirement "Clean bodies": the framework's markers, attributes, script
// and stylesheet go; a marker attribute of visitor data stays.
func TestClean(t *testing.T) {
	inModes(t, func(t *testing.T) {
		a := New(t, fixture.App()).Get("/")
		clean := a.Clean()
		for _, want := range []string{`<p class="name">Ada</p>`, `<i class="visitor" data-ts-x="b a 1 []"></i>`, `<a href="/theme">Theme</a>`, `<li>golang</li>`, `<p class="card">0</p>`} {
			if !strings.Contains(clean, want) {
				t.Errorf("Clean lacks %s:\n%s", want, clean)
			}
		}
		for _, gone := range []string{"<script", "data-templstack-token", "data-templstack-reload", "<!--", "ts#"} {
			if strings.Contains(clean, gone) {
				t.Errorf("Clean holds %s:\n%s", gone, clean)
			}
		}
		if !strings.Contains(a.Body, "data-templstack-reload") || !strings.Contains(a.Body, "<script") {
			t.Errorf("Body lost the framework's markup:\n%s", a.Body)
		}
	})
}

// Requirement "Reading a result", the call made through Do: the result as
// its type; a redirect or another type fails the test.
func TestValue(t *testing.T) {
	c := New(t, fixture.App())
	call := func(name, body string) *Answer {
		r := httptest.NewRequest(http.MethodPost, "/_templstack/call/"+name, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Sec-Fetch-Site", "same-origin")
		r.Header.Set("X-Templstack-Request", "1")
		return c.Do(r)
	}
	if got := Value[string](call("fixture.greet", `["Ada"]`)); got != "Hello, Ada, from the server." {
		t.Errorf("greet: %q", got)
	}
	if got := Value[bool](call("fixture.signIn", `["ana","wrong"]`)); got {
		t.Error("a wrong password signed in")
	}
	mustFail(t, func(ft testing.TB) { Value[bool](c.With(ft).Call(fixture.SignOut)) }, "uitest.Value", "204")
	mustFail(t, func(ft testing.TB) { Value[int](c.With(ft).Call(fixture.Greet, "Ada")) }, "uitest.Value", "type descriptor")
}

// Scenario "Toast" of "What a call asks of the page", on a hand-made
// answer.
func TestEmitted(t *testing.T) {
	a := &Answer{Status: 200, Header: http.Header{"X-Templstack-Emit": {`[["app:toast","saved: milk"],["app:done",""]]`}}, t: t}
	if got := a.Emitted(); !reflect.DeepEqual(got, []Event{{"app:toast", "saved: milk"}, {"app:done", ""}}) {
		t.Errorf("Emitted = %v", got)
	}
	if got := (&Answer{Header: http.Header{}, t: t}).Emitted(); got != nil {
		t.Errorf("none: %v", got)
	}
	mustFail(t, func(ft testing.TB) {
		(&Answer{Header: http.Header{"X-Templstack-Emit": {`x`}}, t: ft}).Emitted()
	}, "uitest.Emitted")
}

// RefreshesPage reads the header of cx.RefreshPage.
func TestAnswerRefreshesPage(t *testing.T) {
	with := &Answer{t: t, Header: http.Header{"X-Templstack-Refresh-Page": {"1"}}}
	without := &Answer{t: t, Header: http.Header{"X-Templstack-Refresh": {"x.list"}}}
	if !with.RefreshesPage() || without.RefreshesPage() {
		t.Errorf("RefreshesPage: %v %v", with.RefreshesPage(), without.RefreshesPage())
	}
}
