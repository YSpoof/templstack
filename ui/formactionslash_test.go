package ui

import (
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/yspoof/templstack/internal/render"
)

// A form's action beside the tree's spelling of its page's address, an
// action outside its form's guard, another spelling of the action, and a
// known form posted at a path that names no page.

var (
	// slashA's page is /sa/ in a tree whose addresses end in a slash;
	// slashB's is /sb in a tree whose addresses do not.
	actionSlashA = NewForm("uiAction.slashA", func(*Cx, struct{ A string }) error { return nil }, Action("/sa"))
	actionSlashB = NewForm("uiAction.slashB", func(*Cx, struct{ A string }) error { return nil }, Action("/sb/?x=1"))
	actionPlain  = NewForm("uiAction.plain", func(*Cx, struct{ A string }) error { return nil })
	actionQuoted = NewForm("uiAction.quoted", func(*Cx, struct{ A string }) error { return nil }, Action(`/q?a='b"c`))
	actionOther  = NewForm("uiAction.other", func(*Cx, struct{ Email string }) error { return nil }, Action("/other"))
	guardedRuns  atomic.Int64
	guardedOut   = NewForm("uiAction.guardedOut", func(*Cx, struct{ A string }) error { guardedRuns.Add(1); return nil }, Action("/pub"))
	guardedIn    = NewForm("uiAction.guardedIn", func(*Cx, struct{ A string }) error { guardedRuns.Add(1); return nil }, Action("/hidden/x"))
)

// sameAnswers reports how a and b differ, status, body and every header
// but Date, "" for not at all.
func sameAnswers(a, b *httptest.ResponseRecorder) string {
	s, body, h := alikeAnswer(a)
	s0, body0, h0 := alikeAnswer(b)
	if s == s0 && body == body0 && maps.EqualFunc(h, h0, slices.Equal) {
		return ""
	}
	return strings.Join([]string{http.StatusText(s), body, http.StatusText(s0), body0}, " | ") + " " + strings.Join(slices.Sorted(maps.Keys(h)), ",") + " / " + strings.Join(slices.Sorted(maps.Keys(h0)), ",")
}

// An action whose final slash is not the tree's: the tree redirects its
// post to its own spelling, where the form answers as an unknown name; in
// development a warning names the form, its action and the address the
// tree uses, once per form, both ways, and none without development mode.
func TestActionBesideTheTreesSlash(t *testing.T) {
	log := captureCallLog(t)
	h := actionTree()
	reset := func() {
		for _, name := range []string{"uiAction.slashA", "uiAction.slashB"} {
			lookupForm(name).slashWarned.Store(false)
		}
		log.Reset()
	}
	for _, dev := range []bool{true, false} {
		t.Cleanup(render.SwitchDev(dev))
		reset()
		for _, c := range []struct{ target, name, declared, address string }{
			{"/sa/?_form=uiAction.slashA", "uiAction.slashA", "/sa", "/sa/"},
			{"/sb?x=1&_form=uiAction.slashB", "uiAction.slashB", "/sb/?x=1", "/sb?x=1"},
		} {
			for range 2 {
				unknown := sendAction(h, strings.Replace(c.target, c.name, "uiAction.nothing", 1), actionEncoded, "A=1", true)
				if d := sameAnswers(sendAction(h, c.target, actionEncoded, "A=1", true), unknown); d != "" || unknown.Code != http.StatusNotFound {
					t.Errorf("%s: %s", c.target, d)
				}
			}
			got := log.String()
			n := strings.Count(got, "ui: the action of a form is not its page's address as the tree spells it")
			named := strings.Contains(got, c.name) && strings.Contains(got, c.declared) && strings.Contains(got, c.address)
			if dev && (n != 1 || !named) || !dev && n != 0 {
				t.Errorf("dev %t, %s: %d warnings:\n%s", dev, c.target, n, got)
			}
			log.Reset()
		}
	}
}

// The first request in place: the tree answers the post at the action's
// path with its 308 to its own spelling, which the runtime does not
// follow; the warning is logged where the redirect is written.
func TestActionSlashRedirectWarns(t *testing.T) {
	log := captureCallLog(t)
	t.Cleanup(render.SwitchDev(true))
	lookupForm("uiAction.slashA").slashWarned.Store(false)
	r := screen(httptest.NewRecorder(), namesRequest("/sa?_form=uiAction.slashA", actionEncoded, "A=1"))
	if r == nil {
		t.Fatal("the post at the action's path did not pass the checks")
	}
	rw := httptest.NewRecorder()
	routeRedirect(rw, r, "/sa/?_form=uiAction.slashA", http.StatusPermanentRedirect)
	if rw.Code != http.StatusPermanentRedirect || strings.Count(log.String(), "address=/sa/") != 1 {
		t.Errorf("%d:\n%s", rw.Code, log)
	}
}

// warnNoPage logs nothing without development mode.
func TestActionNamesNoPageQuietInProduction(t *testing.T) {
	t.Cleanup(render.SwitchDev(false))
	log := captureCallLog(t)
	lookupForm("uiAction.nowhere").noPageWarned.Store(false)
	if got := sendAction(actionTree(), "/nowhere?_form=uiAction.nowhere", actionEncoded, "A=1", true); got.Code != http.StatusNotFound || strings.Contains(log.String(), "names no page") {
		t.Errorf("%d:\n%s", got.Code, log)
	}
}

// Security: a form of a guarded directory whose action names a page
// outside the guard is never served there: its post answers as an unknown
// name, its function not run. A visitor its guard refuses at the action
// address gets what an unknown name gets there; one it admits is served.
func TestActionOfAGuardedForm(t *testing.T) {
	captureCallLog(t)
	h := placeTree(t)
	withGuard(t, formEndpoint.key, "uiAction.guardedOut", placeHiddenChain)
	withGuard(t, formEndpoint.key, "uiAction.guardedIn", placeHiddenChain)
	send := func(target string, refused bool) *httptest.ResponseRecorder {
		r := namesRequest(target, actionEncoded, "A=1")
		if refused {
			r.Header.Set("X-Refuse", "page")
		}
		rw := httptest.NewRecorder()
		h.ServeHTTP(rw, r)
		return rw
	}
	guardedRuns.Store(0)
	if d := sameAnswers(send("/pub?_form=uiAction.guardedOut", false), send("/pub?_form=uiAction.nothing", false)); d != "" {
		t.Errorf("outside the guard: %s", d)
	}
	if d := sameAnswers(send("/hidden/x?_form=uiAction.guardedIn", true), send("/hidden/x?_form=uiAction.nothing", true)); d != "" {
		t.Errorf("refused at the action: %s", d)
	}
	if guardedRuns.Load() != 0 {
		t.Errorf("the function ran %d times", guardedRuns.Load())
	}
	if got := send("/hidden/x?_form=uiAction.guardedIn", false); got.Code != http.StatusNoContent || guardedRuns.Load() != 1 {
		t.Errorf("admitted: %d, ran %d", got.Code, guardedRuns.Load())
	}
}

// Another spelling of the action's path gets the 307 to the canonical one
// (ui.Rules writes the generated handler's), where the post is served.
func TestActionOtherSpelling(t *testing.T) {
	captureCallLog(t)
	h := Rules(actionTree())
	first := sendAction(h, "/%6Fther?_form=uiAction.other", actionEncoded, "Email=a", true)
	to := first.Header().Get("Location")
	if first.Code != http.StatusTemporaryRedirect || to != "/other?_form=uiAction.other" {
		t.Fatalf("%d %q", first.Code, to)
	}
	if got := sendAction(h, to, actionEncoded, "Email=a", true); got.Code != http.StatusNoContent {
		t.Errorf("at the canonical spelling: %d %s", got.Code, got.Body.String())
	}
}

// At a path that names no page, a post of a known form and one of a name
// nothing declares, with error pages and without; at a page, an unknown
// name and a form whose action is elsewhere (TestActionOneAddress compares
// every header but Date).
func TestKnownFormAtAPathThatNamesNoPage(t *testing.T) {
	captureCallLog(t)
	plain := http.NewServeMux()
	plain.Handle("/", routeNotFound(nil))
	for what, h := range map[string]http.Handler{"error pages": actionTree(), "no error page": plain} {
		for _, runtime := range []bool{true, false} {
			known := sendAction(h, "/missing?_form=uiAction.plain", actionEncoded, "A=1", runtime)
			unknown := sendAction(h, "/missing?_form=uiAction.nothing", actionEncoded, "A=1", runtime)
			if d := sameAnswers(known, unknown); d != "" {
				t.Errorf("%s, runtime %t: %s", what, runtime, d)
			}
		}
	}
	_, _, _, _ = actionSlashA, actionSlashB, actionPlain, actionOther
	_, _ = guardedOut, guardedIn
}
