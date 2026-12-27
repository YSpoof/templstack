package uitest

import (
	"encoding/json/v2"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest/internal/fixture"
	"github.com/yspoof/templstack/ui/uitest/internal/ownedup"
)

// DirectHook sends one hook request of a direct upload and returns its
// answer whatever the status: the guard's for the plain client, the hook's
// refusal past the guards as a viewer who is not the owner, the hook's
// answer as the owner; abort is answered 204.
func TestDirectHook(t *testing.T) {
	store := startOwnedUp(t)
	c := New(t, ownedup.Handler())
	owner, bob := c.PastGuards(asUp(ownedup.Owner)), c.PastGuards(asUp("bob"))
	begun := map[string]any{"field": "Cover", "name": "a.png", "type": "image/png", "size": 10}

	if a := c.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusUnauthorized {
		t.Errorf("begin, plain client: %d %q", a.Status, a.Body)
	}
	if a := bob.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusNotFound {
		t.Errorf("begin, another viewer: %d %q", a.Status, a.Body)
	}
	a := owner.DirectHook("/", ownedup.Upload, "begin", begun)
	var got begunUpload
	if a.Status != http.StatusOK || json.Unmarshal([]byte(a.Body), &got) != nil || got.Token == "" || got.Parts != 3 {
		t.Fatalf("begin, the owner: %d %q", a.Status, a.Body)
	}

	sign := map[string]any{"token": got.Token, "parts": []int{2, 3}}
	if a := bob.DirectHook("/", ownedup.Upload, "sign", sign); a.Status != http.StatusNotFound {
		t.Errorf("sign, another viewer: %d %q", a.Status, a.Body)
	}
	if a := owner.DirectHook("/", ownedup.Upload, "sign", sign); a.Status != http.StatusOK || strings.Count(a.Body, store.URL) != 2 {
		t.Errorf("sign, the owner: %d %q", a.Status, a.Body)
	}
	complete := map[string]any{"token": got.Token, "tags": []string{"x1", "x2", "x3"}}
	if a := bob.DirectHook("/", ownedup.Upload, "complete", complete); a.Status != http.StatusNotFound {
		t.Errorf("complete, another viewer: %d %q", a.Status, a.Body)
	}
	if a := owner.DirectHook("/", ownedup.Upload, "complete", complete); a.Status != http.StatusOK || !strings.Contains(a.Body, `"stored"`) {
		t.Errorf("complete, the owner: %d %q", a.Status, a.Body)
	}
	abort := map[string]any{"tokens": []string{got.Token}}
	if a := owner.DirectHook("/", ownedup.Upload, "abort", abort); a.Status != http.StatusNoContent || a.Body != "" {
		t.Errorf("abort, the owner: %d %q", a.Status, a.Body)
	}
}

// A hook that is none of begin, sign, complete and abort, a page the client
// cannot reach and a form that is none fail the test.
func TestDirectHookMisuse(t *testing.T) {
	startOwnedUp(t)
	c := New(t, ownedup.Handler())
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("/", ownedup.Upload, "put", nil) }, "uitest.DirectHook", `"put"`)
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("https://elsewhere/", ownedup.Upload, "begin", nil) }, "uitest.DirectHook")
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("/", "no form", "begin", nil) }, "uitest.DirectHook")
}

// beginBody is the body of the begin hook as a struct.
type beginBody struct {
	Field string `json:"field"`
	Name  string `json:"name"`
	Type  string `json:"type"`
	Size  int    `json:"size"`
}

// A struct body and a map body encode alike: the same JSON, so the same
// answer.
func TestDirectHookBodyEncoding(t *testing.T) {
	startOwnedUp(t)
	rec := &bodySpy{spy: spy{h: ownedup.Handler()}}
	owner := New(t, rec).PastGuards(asUp(ownedup.Owner))
	fromMap := owner.DirectHook("/", ownedup.Upload, "begin", map[string]any{"field": "Cover", "name": "a.png", "type": "image/png", "size": 10})
	fromStruct := owner.DirectHook("/", ownedup.Upload, "begin", beginBody{Field: "Cover", Name: "a.png", Type: "image/png", Size: 10})
	fromPointer := owner.DirectHook("/", ownedup.Upload, "begin", &beginBody{Field: "Cover", Name: "a.png", Type: "image/png", Size: 10})
	for name, a := range map[string]*Answer{"map": fromMap, "struct": fromStruct, "pointer": fromPointer} {
		if a.Status != http.StatusOK {
			t.Errorf("%s: %d %q", name, a.Status, a.Body)
		}
	}
	if len(rec.bodies) != 3 {
		t.Fatalf("%d requests, want 3", len(rec.bodies))
	}
	var want map[string]any
	for i, body := range rec.bodies {
		var got map[string]any
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("request %d: %q: %v", i, body, err)
		}
		if i == 0 {
			want = got
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("request %d: %v, want %v", i, got, want)
		}
		if ct := rec.requests[i].Header.Get("Content-Type"); ct != "application/json" {
			t.Errorf("request %d: Content-Type %q", i, ct)
		}
	}
}

// A body that cannot be encoded fails the test with the encoder's message,
// before any request is sent.
func TestDirectHookBodyUnencodable(t *testing.T) {
	startOwnedUp(t)
	s := &spy{h: ownedup.Handler()}
	c := New(t, s)
	mustFail(t, func(ft testing.TB) { c.With(ft).DirectHook("/", ownedup.Upload, "begin", make(chan int)) }, "uitest.DirectHook: the body:", "chan")
	if s.count() != 0 {
		t.Errorf("%d requests were sent", s.count())
	}
}

// Where the answer of a request is what a refusal is, DirectHook does not
// fail: a page that does not exist is the page's own 404 and a form that is
// no direct upload is the form's own answer.
func TestDirectHookOtherTargets(t *testing.T) {
	startOwnedUp(t)
	owner := New(t, ownedup.Handler()).PastGuards(asUp(ownedup.Owner))
	a := owner.DirectHook("/nowhere", ownedup.Upload, "begin", map[string]any{})
	if a.Status != http.StatusNotFound || a.Body != "404 page not found\n" {
		t.Errorf("missing page: %d %q", a.Status, a.Body)
	}
	c := New(t, fixture.App())
	b := c.DirectHook("/signup", fixture.SignUp, "begin", map[string]any{})
	if b.Status != http.StatusNotFound || b.Body != "404 page not found\n" {
		t.Errorf("form that is no upload: %d %q", b.Status, b.Body)
	}
}

// DirectHook on a copy from With or From carries that copy's headers and the
// cookies of the shared jar: the member's cookie admits the copies, a header
// set on one reaches its requests alone, and a cookie set through a copy is
// the original's too (the jar names a cookie on HTTPS with __Host-). The hook
// of a request from another origin is refused, 403, as any request is.
func TestDirectHookCopies(t *testing.T) {
	startOwnedUp(t)
	rec := &bodySpy{spy: spy{h: ownedup.Handler()}}
	c := New(t, rec)
	begun := map[string]any{"field": "Cover", "name": "a.png", "type": "image/png", "size": 10}
	if a := c.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusUnauthorized {
		t.Fatalf("before the cookie: %d %q", a.Status, a.Body)
	}
	c.SetCookie("user", ownedup.Owner)

	with := c.With(t)
	with.Header.Set("X-Probe", "with")
	if a := with.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusOK {
		t.Errorf("With: %d %q", a.Status, a.Body)
	}
	if got := rec.last().Header; got.Get("X-Probe") != "with" || got.Get("Cookie") != "__Host-user="+ownedup.Owner {
		t.Errorf("With: X-Probe %q, Cookie %q", got.Get("X-Probe"), got.Get("Cookie"))
	}

	if a := c.DirectHook("/", ownedup.Upload, "begin", begun); a.Status != http.StatusOK {
		t.Errorf("the original: %d %q", a.Status, a.Body)
	}
	if got := rec.last().Header; got.Get("X-Probe") != "" {
		t.Errorf("the original sent the copy's X-Probe %q", got.Get("X-Probe"))
	}

	from := c.From("https://evil.example")
	from.Header.Set("X-Probe", "from")
	a := from.DirectHook("/", ownedup.Upload, "begin", begun)
	if a.Status != http.StatusForbidden {
		t.Errorf("From: %d %q", a.Status, a.Body)
	}
	if got := rec.last().Header; got.Get("X-Probe") != "from" || got.Get("Origin") != "https://evil.example" || got.Get("Cookie") != "__Host-user="+ownedup.Owner {
		t.Errorf("From: X-Probe %q, Origin %q, Cookie %q", got.Get("X-Probe"), got.Get("Origin"), got.Get("Cookie"))
	}

	with.SetCookie("user", "bob")
	c.DirectHook("/", ownedup.Upload, "begin", begun)
	if got := rec.last().Header; got.Get("Cookie") != "__Host-user=bob" {
		t.Errorf("a cookie set through a copy: the original sent %q", got.Get("Cookie"))
	}
}
