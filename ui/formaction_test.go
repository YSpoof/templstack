package ui

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx/ref"
)

// A form's fixed action (Action): its validation, the one address its
// submissions reach, its destinations, the not-found page, its upload
// hooks, the development warning and the address uitest posts to.

var (
	actionRuns atomic.Int64
	actionSave = NewForm("uiAction.save", func(cx *Cx, in struct{ Email string }) error {
		actionRuns.Add(1)
		switch in.Email {
		case "bad":
			return Invalid("Email", "is bad")
		case "stay":
			cx.Stay()
		}
		return nil
	}, Action("/?save"), TimeLimit(2*time.Second))
	actionDirect  = NewForm("uiAction.direct", saveDirect, Direct(directHooks), Action("/"))
	actionNowhere = NewForm("uiAction.nowhere", func(*Cx, struct{ A string }) error { return nil }, Action("/nowhere"))
	actionOpen    = NewForm("uiAction.open", func(*Cx, struct{ A string }) error { return nil }, Action("/open"), TimeLimit(NoLimit))
)

// actionPage writes the <form> of actionSave and its Email's error.
var actionPage = templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
	if _, err := io.WriteString(w, "<form"); err != nil {
		return err
	}
	if err := templruntime.RenderAttributes(ctx, w, w, "form", ref.FormRef(ctx, actionSave)); err != nil {
		return err
	}
	_, err := io.WriteString(w, "></form><p>"+ref.FormError(ctx, actionSave, "Email")+"</p>")
	return err
})

// actionTree serves / and /other, each with actionSave, and every other
// path with an error page that shows it, as a root layout's form shows on
// the not-found page.
func actionTree() http.Handler {
	errorPages := func(*http.Request, int) []func() templ.Component {
		return []func() templ.Component{func() templ.Component { return actionPage }}
	}
	mux := http.NewServeMux()
	for _, path := range []string{"/{$}", "/other"} {
		page := servePage(func(*http.Request) templ.Component { return actionPage }, errorPages)
		mux.Handle("GET "+path, page)
		mux.Handle("POST "+path, formPost(page))
	}
	mux.Handle("/", routeNotFound(errorPages))
	return http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		rw, r = install(rw, r)
		mux.ServeHTTP(rw, r)
	})
}

// sendAction sends a POST to target, of the runtime or a document's.
func sendAction(h http.Handler, target, kind, body string, runtime bool) *httptest.ResponseRecorder {
	r := namesRequest(target, kind, body)
	if !runtime {
		r.Header.Del(requestHeader)
	}
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, r)
	return rw
}

// panicText returns the text f panicked with, "" for no panic.
func panicText(f func()) (text string) {
	defer func() {
		if v := recover(); v != nil {
			text = fmt.Sprint(v)
		}
	}()
	f()
	return ""
}

const actionEncoded = "application/x-www-form-urlencoded"

func TestActionRefused(t *testing.T) {
	ok := func(*Cx, struct{ A string }) error { return nil }
	for i, c := range []struct{ path, want string }{
		{"", "starts with one /"},
		{"save", "starts with one /"},
		{"//evil.example/", "starts with one /"},
		{`/\evil.example/`, "starts with one /"},
		{"https://evil.example/", "starts with one /"},
		{"/a b", "starts with one /"},
		{"/a#b", "a fragment"},
		{"/a%zz", "does not parse"},
		{"/a%2fb", "canonical"},
		{"/%61", "canonical"},
		{"/a%2Db", "canonical"},
		{"/a//b", "canonical"},
		{"/a/./b", "canonical"},
		{"/a/../b", "canonical"},
		{`/a"b`, "canonical"},
		{"/a/%2E%2E/b", "a . or .. segment"},
		{"/{id}", "{ or }"},
		{"/a%7Bb", "{ or }"},
		{"/?q={x}", "{ or }"},
		{"/_templstack/x", "/_templstack/"},
		{"/?_form=x", "_form, _key, _upload or _long"},
		{"/?a=1&_key=1", "_form, _key, _upload or _long"},
		{"/?%5Fupload", "_form, _key, _upload or _long"},
		{"/x?_long=1", "_form, _key, _upload or _long"},
		{"/?a=%zz", "does not parse"},
		{"/" + strings.Repeat("a", render.MaxDestination), "starts with one /"},
	} {
		name := "uiActionRefused.f" + string(rune('a'+i))
		got := panicText(func() { NewForm(name, ok, Action(c.path)) })
		if !strings.Contains(got, "ui: form \""+name+"\": ui.Action(") || !strings.Contains(got, c.want) {
			t.Errorf("Action(%q): %q, want %q", c.path, got, c.want)
		}
		// A refused declaration registers nothing: the name stays free.
		if got := panicText(func() { NewForm(name, ok) }); got != "" {
			t.Errorf("Action(%q) refused, then the name: %s", c.path, got)
		}
	}
	if got := panicText(func() { NewForm("uiActionRefused.twice", ok, Action("/"), Action("/a")) }); !strings.Contains(got, "ui.Action is given 2 times") {
		t.Errorf("twice: %q", got)
	}
	for i, path := range []string{"/", "/?save", "/a/b/", "/caf%C3%A9", "/a?x=1&y", "/a(b)!$&'*+,;=:@~"} {
		name := "uiActionAccepted.f" + string(rune('a'+i))
		if got := panicText(func() { NewForm(name, ok, Action(path), Sensitive("A"), TimeLimit(time.Second)) }); got != "" {
			t.Errorf("Action(%q): %s", path, got)
		}
	}
}

// Security: a submission of a form with an action reaches its function at
// the action's path alone; at any other path it answers, byte for byte,
// as a name nothing declares, its function not run; the action's query is
// not compared. Without JavaScript its default destination is the action
// without _form, and a failure renders the action's page with 422; in
// place a failure's errors come as data, and a stay stays.
func TestActionOneAddress(t *testing.T) {
	captureCallLog(t)
	h := actionTree()
	for _, runtime := range []bool{false, true} {
		for _, page := range []string{"/other", "/other?save", "/missing", "/other/"} {
			actionRuns.Store(0)
			sep := "?"
			if strings.Contains(page, "?") {
				sep = "&"
			}
			unknown := sendAction(h, page+sep+"_form=uiAction.nothing", actionEncoded, "Email=a", runtime)
			got := sendAction(h, page+sep+"_form=uiAction.save", actionEncoded, "Email=a", runtime)
			s, b, hd := alikeAnswer(got)
			s0, b0, hd0 := alikeAnswer(unknown)
			if s != http.StatusNotFound || s != s0 || b != b0 || !maps.EqualFunc(hd, hd0, slices.Equal) || actionRuns.Load() != 0 {
				t.Errorf("%s, runtime %t: %d %q %v, ran %d\nunknown: %d %q %v", page, runtime, s, b, hd, actionRuns.Load(), s0, b0, hd0)
			}
		}
	}
	for _, c := range []struct {
		target, body string
		runtime      bool
		status       int
		location     string
		contains     string
	}{
		{"/?save&_form=uiAction.save", "Email=a", false, http.StatusSeeOther, "/?save", ""},
		{"/?_form=uiAction.save", "Email=a", false, http.StatusSeeOther, "/", ""},
		{"/?save&_form=uiAction.save", "Email=bad", false, http.StatusUnprocessableEntity, "", "<p>is bad</p>"},
		{"/?save&_form=uiAction.save", "Email=bad", true, http.StatusUnprocessableEntity, "", `{"errors":{"Email":"is bad"}}`},
		{"/?save&_form=uiAction.save", "Email=a", true, http.StatusNoContent, "", ""},
		{"/?save&_form=uiAction.save", "Email=stay", true, http.StatusNoContent, "", ""},
	} {
		rw := sendAction(h, c.target, actionEncoded, c.body, c.runtime)
		if rw.Code != c.status || rw.Header().Get("Location") != c.location || !strings.Contains(rw.Body.String(), c.contains) {
			t.Errorf("%s %s runtime %t: %d %q %q", c.target, c.body, c.runtime, rw.Code, rw.Header().Get("Location"), rw.Body.String())
		}
		switch {
		case c.runtime && c.body == "Email=a" && rw.Header().Get("X-Templstack-Redirect") != "/?save":
			t.Errorf("%s: redirect %q, want /?save", c.target, rw.Header().Get("X-Templstack-Redirect"))
		case c.body == "Email=stay" && rw.Header().Get(stayHeader) != "1":
			t.Errorf("%s: stay %q", c.target, rw.Header().Get(stayHeader))
		}
	}
}

// The not-found page shows a root layout's form with its action, which
// accepts the submission; the missing path does not.
func TestActionOnTheNotFoundPage(t *testing.T) {
	captureCallLog(t)
	h := actionTree()
	rw := httptest.NewRecorder()
	h.ServeHTTP(rw, htmlRequest(http.MethodGet, "/missing/path?q=1"))
	if rw.Code != http.StatusNotFound || !strings.Contains(rw.Body.String(), `action="/?save&amp;_form=uiAction.save"`) {
		t.Fatalf("not-found page: %d %s", rw.Code, rw.Body.String())
	}
	if got := sendAction(h, "/?save&_form=uiAction.save", actionEncoded, "Email=a", true); got.Code != http.StatusNoContent {
		t.Errorf("posted at the action: %d %s", got.Code, got.Body.String())
	}
	if got := sendAction(h, "/missing/path?_form=uiAction.save", actionEncoded, "Email=a", true); got.Code != http.StatusNotFound {
		t.Errorf("posted at the missing path: %d %s", got.Code, got.Body.String())
	}
}

// An upload hook of a form with an action is served at the action's path
// alone, and answers as a name nothing declares elsewhere.
func TestActionUploadHooks(t *testing.T) {
	captureCallLog(t)
	h := actionTree()
	const begin = `{"field":"Cover","name":"a.png","type":"image/png","size":3}`
	unknown := sendAction(h, "/other?_upload=begin&_form=uiAction.nothing", "application/json", begin, true)
	got := sendAction(h, "/other?_upload=begin&_form=uiAction.direct", "application/json", begin, true)
	s, b, hd := alikeAnswer(got)
	s0, b0, hd0 := alikeAnswer(unknown)
	if s != http.StatusNotFound || s != s0 || b != b0 || !maps.EqualFunc(hd, hd0, slices.Equal) {
		t.Errorf("hook at another path: %d %q %v\nunknown: %d %q %v", s, b, hd, s0, b0, hd0)
	}
	if got := sendAction(h, "/?_upload=begin&_form=uiAction.direct", "application/json", begin, true); got.Code == http.StatusNotFound {
		t.Errorf("hook at the action: %d %s", got.Code, got.Body.String())
	}
}

// In development, a submission that reaches its action's path where that
// path names no page is logged, once per form.
func TestActionNamesNoPage(t *testing.T) {
	t.Cleanup(render.SwitchDev(true))
	log := captureCallLog(t)
	h := actionTree()
	for range 2 {
		if got := sendAction(h, "/nowhere?_form=uiAction.nowhere", actionEncoded, "A=1", true); got.Code != http.StatusNotFound {
			t.Errorf("%d %s", got.Code, got.Body.String())
		}
	}
	if n := strings.Count(log.String(), "ui: the action of a form names no page"); n != 1 || !strings.Contains(log.String(), "uiAction.nowhere") {
		t.Errorf("%d warnings:\n%s", n, log)
	}
	if got := sendAction(h, "/missing?_form=uiAction.save", actionEncoded, "A=1", true); got.Code != http.StatusNotFound || strings.Count(log.String(), "names no page") != 1 {
		t.Errorf("a path other than the action warned: %s", log)
	}
}

// uitest posts where the browser does: to the action, whatever the page.
func TestActionFormTarget(t *testing.T) {
	for _, c := range []struct {
		page string
		form any
		want string
	}{
		{"/other?x=1", actionSave, "/?save&_form=uiAction.save"},
		{"/missing", actionSave.At("k 1"), "/?save&_form=uiAction.save&_key=k+1"},
		{"/a", actionDirect, "/?_form=uiAction.direct"},
	} {
		if target, name, err := formTarget(c.page, c.form); err != nil || target != c.want || name == "" {
			t.Errorf("formTarget(%q) = %q %q %v, want %q", c.page, target, name, err, c.want)
		}
	}
	_ = actionNowhere
}

// The time limit before a form's action, in its marker and its descriptor
// alike: null for the default, 0 for none (NoLimit), the milliseconds
// declared; never a negative number.
func TestActionTimeLimitWire(t *testing.T) {
	_ = actionOpen
	for _, c := range []struct{ name, last string }{
		{"uiAction.open", `,0,"/open"]`},
		{"uiAction.direct", `,null,"/"]`},
		{"uiAction.save", `,2000,"/?save"]`},
	} {
		d := render.DescribeForm(c.name)
		for _, v := range []any{d.Marker(""), d.Wire()} {
			raw, err := json.Marshal(v, json.FormatNilSliceAsNull(true))
			if err != nil || !strings.HasSuffix(string(raw), c.last) {
				t.Errorf("%s: %s %v, want it to end in %s", c.name, raw, err, c.last)
			}
		}
	}
}
