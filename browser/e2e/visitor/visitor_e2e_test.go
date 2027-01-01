//go:build e2e

package visitor

import (
	"strconv"
	"strings"
	"testing"
)

// twoWindows signs in as ann in the second of two windows of one browser
// and opens the first, whose page is then ann's. from is the first request
// to count.
func twoWindows(t *testing.T) (one, two *window, from int) {
	t.Helper()
	s := open(t)
	two = s.window("/", "nobody")
	two.clickThrough("#ann", "ann")
	one = s.window("/?window=1", "ann")
	return one, two, one.watch()
}

// oneWindow is a window signed in as ann, whose page it is.
func oneWindow(t *testing.T) (one *window, from int) {
	t.Helper()
	s := open(t)
	one = s.window("/?window=1", "nobody")
	one.click("#annHere")
	one.waitFor(text("#polled", "ann"))
	one.clickThrough("#refresh", "ann")
	return one, one.watch()
}

// clients fails the test unless the two accounts' clients 5 have these
// names.
func clients(t *testing.T, ann, bob string) {
	t.Helper()
	if a, b := clientOf("ann"), clientOf("bob"); a != ann || b != bob {
		t.Errorf("client 5 is %q of ann and %q of bob, want %q and %q", a, b, ann, bob)
	}
}

// renames presses the button of w and fails the test unless nothing says
// another visitor and the clients 5 are named so after it. It returns the
// request.
func (w *window) renames(t *testing.T, ann, bob string) request {
	t.Helper()
	from := w.log.len()
	w.click("#rename")
	r := w.await(from, "/visitor.rename")
	if r.status != 200 || r.word != "" {
		t.Errorf("the press: %+v, want it answered 200 without a word on the session", r)
	}
	w.waitFor(text("#renamed", "saved") + ` && ` + text("#renameFailed", "") + ` && ` + unmarked)
	clients(t, ann, bob)
	return r
}

// act is what a window does to client 5: a click, the request it makes, and
// where the page tells of its failure.
type act struct{ name, button, request, failed string }

var (
	byProcedure = act{"procedure", "#rename", "/visitor.rename", "#renameFailed"}
	byForm      = act{"form", "#saveButton", "_form=visitor.save", "#saveFailed"}
)

// A page of another visitor is refused its acts twice over. While it holds
// none of the other's content it sends them, and the server refuses (refused).
// Once an answer brought some it is locked, and sends none (lockedBy,
// notSent). Which of the two a press meets depends on the page's reads: a case
// holds them (holdReads) or waits for one (lockedBy).

// refused does a and fails the test unless the server refuses it, tells no
// tag, and the page says so; tag is the one the request is to name. It writes
// to no client.
func (w *window) refused(t *testing.T, a act, tag string) {
	t.Helper()
	ann, bob, from := clientOf("ann"), clientOf("bob"), w.log.len()
	w.click(a.button)
	r := w.await(from, a.request)
	clients(t, ann, bob)
	if r.status != 412 || r.word != "changed" || r.given != "" || r.tag != tag {
		t.Errorf("the act: %+v, want 412, changed, no tag given, and %q named", r, tag)
	}
	w.waitFor(text(a.failed, "visitor changed") + ` && ` + marked)
}

// lockedBy waits until a read of the window, since the first request from,
// brought another visitor's content, and the window has it.
func (w *window) lockedBy(from int, shard string) {
	w.t.Helper()
	w.awaitThat(from, shard+" answered changed", func(r request) bool {
		return strings.Contains(r.line, "/shard/"+shard) && r.status < 300 && r.word == "changed"
	})
	w.settle()
}

// notSent does a and fails the test unless the page, locked, refuses it
// itself: it fails as the server's refusal does, and no request leaves.
func (w *window) notSent(t *testing.T, a act) {
	t.Helper()
	ann, bob, from := clientOf("ann"), clientOf("bob"), w.log.len()
	failures := w.evaluate(`failures.length`)
	w.click(a.button)
	w.waitFor(`failures.length > ` + failures)
	if got := w.evaluate(`failures.slice(` + failures + `).join()`); got != strconv.Quote("412 visitor changed") {
		t.Errorf("the act of a locked page failed as %s, want 412 visitor changed", got)
	}
	w.waitFor(text(a.failed, "visitor changed") + ` && ` + marked)
	w.settle()
	for _, r := range w.log.since(from) {
		if r.page == w.address && strings.Contains(r.line, a.request) {
			t.Errorf("the locked page sent its act: %+v", r)
		}
	}
	clients(t, ann, bob)
}

// refreshed presses the refresh button of w and fails the test unless the
// page is account's then, takes over nothing typed, and acts: the clients 5
// are named so after it.
func (w *window) refreshed(t *testing.T, account, ann, bob string) {
	t.Helper()
	w.clickThrough("#refresh", account)
	w.waitFor(unmarked + ` && ` + value("#name", ""))
	w.renames(t, ann, bob)
}

// A page left open by ann cannot write to bob's client of the same id once
// the browser is bob's: the server refuses the button's procedure and the
// form, and once the page's reads brought bob's content it sends neither. It
// says so, keeps what ann typed and stays.
func TestVisitorActRefused(t *testing.T) {
	for _, a := range []act{byProcedure, byForm} {
		t.Run(a.name, func(t *testing.T) {
			one, two, from := twoWindows(t)
			one.enter("#name", "typed by ann")
			tag, reads := one.tag(), one.holdReads()
			two.clickThrough("#signOut", "nobody")
			two.clickThrough("#bob", "bob")
			one.refused(t, a, tag)
			changed := one.log.len()
			reads.release()
			one.lockedBy(changed, "visitor.polled")
			one.notSent(t, a)
			one.waitFor(value("#name", "typed by ann"))
			one.stayed(from, nil, nil)
			clients(t, "ann's own", "bob's own")
			one.refreshed(t, "bob", "ann's own", "by the button")
		})
	}
}
