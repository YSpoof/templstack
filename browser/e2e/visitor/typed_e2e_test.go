//go:build e2e

package visitor

import "testing"

// What ann typed after signing in on a page of no one, which stayed, is not
// carried into bob's page by a refresh, also when the page holds nothing of
// bob's yet.
func TestVisitorTypedAfterASignInThatStays(t *testing.T) {
	s := open(t)
	one := s.window("/?window=1", "nobody")
	one.click("#annHere")
	one.waitFor(text("#polled", "ann"))
	one.enter("#name", "typed by ann")
	two := s.window("/", "ann")
	one.holdReads()
	two.clickThrough("#signOut", "nobody")
	two.clickThrough("#bob", "bob")
	one.clickThrough("#refresh", "bob")
	if got := one.evaluate(`document.querySelector("#name").value`); got != `""` {
		t.Errorf("bob's page holds %s in the name field", got)
	}
}
