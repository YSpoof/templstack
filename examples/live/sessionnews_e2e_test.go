//go:build e2e

package main

import "testing"

// TestSessionNewsReachesTheOtherTab drives /inbox in two windows of one
// browser with no session: signing in by the form in one shows the account's
// inbox in the other, which nobody touches. The server cannot tell the
// other: it holds the connection of no session.
func TestSessionNewsReachesTheOtherTab(t *testing.T) {
	known(t)
	srv, _ := inboxServer(t)
	browser := startChrome(t)
	one := browser.open(srv.URL+"/inbox", true)
	two := browser.open(srv.URL+"/inbox", true)
	for _, page := range []*tab{one, two} {
		page.waitFor(shows("Sign in to see an inbox."))
		page.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
	}
	one.evaluate(`document.querySelector("select[name=Account]").value = "ann"`)
	one.click(".sign-in")
	one.waitFor(shows("ann: "))
	two.waitFor(shows("ann: "))
}
