//go:build e2e

package visitor

import (
	"strconv"
	"testing"
)

// The layout's shard brought bob's name to a page left open, which locks it.
// The next page the visitor goes to replaces it whole, the layout too, and
// acts for who is signed in by then: bob, or no one again, whose page the one
// left open was rendered as. That page and the next then have one visitor and
// one layout, of which a navigation keeps the layout.
func TestVisitorLockedPageReplacedWhole(t *testing.T) {
	t.Run("bob", func(t *testing.T) {
		one, two, from := twoWindows(t)
		two.clickThrough("#signOut", "nobody")
		two.clickThrough("#bob", "bob")
		one.bringsBob(t, from)
		one.replacedWhole(t, "bob", "ann's own", "by the button")
	})
	t.Run("nobody", func(t *testing.T) {
		s := open(t)
		one := s.window("/?window=1", "nobody")
		from := one.watch()
		one.click("#annHere")
		one.waitFor(text("#polled", "ann"))
		two := s.window("/", "ann")
		two.clickThrough("#signOut", "nobody")
		two.clickThrough("#bob", "bob")
		one.bringsBob(t, from)
		two.clickThrough("#signOut", "nobody")
		one.waitFor(text("#polled", "nobody"))
		one.replacedWhole(t, "nobody", "ann's own", "bob's own")
	})
}

// bringsBob asks the layout's shard of w, a page of ann's, who is signed in.
func (w *window) bringsBob(t *testing.T, from int) {
	t.Helper()
	w.click("#ask")
	w.waitFor(text("#badge", "bob"))
	w.lockedBy(from, "visitor.badge")
	w.notSent(t, byProcedure)
	w.stayed(from, nil, nil)
}

// replacedWhole follows the link of w, whose layout says bob, and fails the
// test unless all of the page shown is account's and it acts: the clients 5
// are named so after it.
func (w *window) replacedWhole(t *testing.T, account, ann, bob string) {
	t.Helper()
	w.waitFor(text("#badge", "bob"))
	w.follow("#toSecond")
	w.address = w.url + "/second"
	if got := w.evaluate(`[document.title, document.querySelector("#badge").textContent.trim()].join()`); got != strconv.Quote("Second,"+account) {
		t.Errorf("the page after the link: %s, want Second with %s in its layout", got, account)
	}
	if got := w.visits(); got != `["navigate body"]` {
		t.Errorf("the link replaced %s, want the whole body", got)
	}
	w.renames(t, ann, bob)
}
