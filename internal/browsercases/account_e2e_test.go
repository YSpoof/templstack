//go:build e2e

package browsercases

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/yspoof/templstack/internal/browsercases/account"
	"github.com/yspoof/templstack/internal/testscale"
	"github.com/yspoof/templstack/ui"
)

// sameActions compares the actions of the layout's forms on screen with
// those the server renders for the address shown, "same" when equal.
const sameActions = `(async () => {
	const actions = (doc) => [...doc.querySelectorAll("#signOut, #letter")].map((form) => form.getAttribute("action")).join(" ");
	const loaded = new DOMParser().parseFromString(await (await fetch(location.href)).text(), "text/html");
	return actions(document) === actions(loaded) ? "same" : actions(document) + " for " + actions(loaded);
})()`

// A layout whose forms post to the page on screen stays across a navigation
// to another path and another query, its State with it, by the server's
// render and by the page's view; the forms' actions are those of the
// address shown, also once URL state wrote it and after back, so a submit
// the browser makes itself reaches the page on screen.
func TestLayoutFormFollowsTheAddress(t *testing.T) {
	for _, driver := range []struct{ name, before string }{{"api", ""}, {"history", `delete globalThis.NavigateEvent;`}} {
		for _, server := range []bool{true, false} {
			t.Run(driver.name+map[bool]string{true: "Server", false: "View"}[server], func(t *testing.T) {
				ui.ServerNavigation(server)
				t.Cleanup(func() { ui.ServerNavigation(true) })
				srv := httptest.NewServer(Handler())
				t.Cleanup(srv.Close)
				c := openPageWith(t, srv.URL+"/account", driver.before)
				c.click("#count")
				c.waitFor(`document.querySelector("#count").textContent === "1"`)
				c.evaluate(`(() => {
					globalThis.e2eSwaps = [];
					document.addEventListener("templstack:navigate", (e) => e2eSwaps.push(e.detail.swap));
				})()`)
				shown := func(what, address string) {
					t.Helper()
					c.waitFor(`location.pathname + location.search === ` + quote(address))
					time.Sleep(200 * time.Millisecond)
					c.expect(what+": the layout's State", `document.querySelector("#count").textContent`, "1")
					c.expect(what+": the actions", sameActions, "same")
				}
				c.click("#toOther")
				c.waitFor(`document.querySelector("#title").textContent === "Other"`)
				shown("another path", "/account/other")
				c.click("#toQuery")
				shown("another query", "/account/other?x=1&y=%22")
				c.evaluate(`history.back()`)
				shown("back", "/account/other")
				c.evaluate(`history.forward()`)
				shown("forward", "/account/other?x=1&y=%22")
				c.expect("the swaps", `[...new Set(e2eSwaps)].join()`, "page")
				c.click("#note")
				c.typeKeys("ab")
				shown("a write of URL state", "/account/other?x=1&y=%22&note=ab")
				c.noErrors()

				c.click("#native")
				posted := ""
				for start := time.Now(); posted == "" && time.Since(start) < testscale.Limit(10*time.Second); posted = account.TakePosted() {
					time.Sleep(25 * time.Millisecond)
				}
				if got, want := posted, "/account/other?x=1&y=%22&note=ab&_form=account.signOut"; got != want {
					t.Errorf("the browser's own submit went to %q, want %q", got, want)
				}
				c.waitFor(`document.querySelector("#count").textContent === "0"`) // a document again
				c.expect("the page after it", `location.pathname + location.search`, "/account/other?x=1&y=%22&note=ab")
			})
		}
	}
}
