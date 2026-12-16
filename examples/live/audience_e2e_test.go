//go:build e2e

package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/yspoof/templstack/ui"
)

// inboxLog counts the inbox's shard requests by the account of their
// session, "" for no one.
type inboxLog struct {
	mu        sync.Mutex
	byAccount map[string]int
}

func (l *inboxLog) count(account string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.byAccount[account]
}

// inboxServer serves the tool and logs the inbox's shard requests.
func inboxServer(t *testing.T) (*httptest.Server, *inboxLog) {
	log := &inboxLog{byAccount: map[string]int{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/_templstack/shard/live.inbox" {
			account := ""
			if c, err := r.Cookie("__Host-session"); err == nil {
				sum := sha256.Sum256([]byte(c.Value))
				store.Lock()
				account = store.accounts[hex.EncodeToString(sum[:])]
				store.Unlock()
			}
			log.mu.Lock()
			log.byAccount[account]++
			log.mu.Unlock()
		}
		Handler().ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	return srv, log
}

// openIsolated opens url in a new window of a browser context of its own,
// with its own cookies.
func (b *browserSession) openIsolated(url string) *tab {
	b.t.Helper()
	var context struct {
		ID string `json:"browserContextId"`
	}
	json.Unmarshal(b.must("", "Target.createBrowserContext", map[string]any{}), &context)
	var created struct {
		TargetID string `json:"targetId"`
	}
	json.Unmarshal(b.must("", "Target.createTarget", map[string]any{"url": "about:blank", "newWindow": true, "browserContextId": context.ID}), &created)
	return b.attach(created.TargetID, url, true)
}

// deliver gives account one more message, as a webhook would, and returns
// the text its inbox shows then.
func deliver(account string) string {
	store.Lock()
	store.inboxes[account]++
	n := store.inboxes[account]
	store.Unlock()
	ui.InvalidateFor(inbox, account)
	return account + ": " + strconv.Itoa(n) + " messages"
}

// shows is the condition of a page whose inbox reads text.
func shows(text string) string {
	return `document.querySelector(".messages").textContent.includes(` + quote(text) + `)`
}

// TestLiveAudienceInTheBrowser drives /inbox in headless Chrome: two
// browser contexts sign in as ann and bob by the form, in place, and one
// stays signed out. A message for ann renders ann's inbox only: the
// server's log shows no shard request of the others. A page of ann hidden
// during a message shows it when shown again; bob's page, hidden too,
// asks for nothing.
func TestLiveAudienceInTheBrowser(t *testing.T) {
	known(t)
	srv, log := inboxServer(t)
	browser := startChrome(t)
	pages := map[string]*tab{}
	for _, account := range []string{"ann", "bob", ""} {
		page := browser.openIsolated(srv.URL + "/inbox")
		page.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
		if account != "" {
			// Signed in by the form in place: the answer says the session
			// changed, and the page connects again for the account.
			page.evaluate(`document.querySelector("select[name=Account]").value = ` + quote(account))
			page.click(".sign-in")
			page.waitFor(shows(account + ": "))
			page.waitFor(`document.documentElement.dataset.templstackLive === "open"`)
		}
		pages[account] = page
	}
	time.Sleep(300 * time.Millisecond) // the connections made again are open

	asked := func() (int, int, int) { return log.count("ann"), log.count("bob"), log.count("") }
	ann, bob, nobody := asked()
	pages["ann"].waitFor(shows(deliver("ann")))
	time.Sleep(500 * time.Millisecond)
	if a, b, n := asked(); a != ann+1 || b != bob || n != nobody {
		t.Errorf("shard requests after a message for ann: ann %d, bob %d, no one %d; want 1, 0, 0", a-ann, b-bob, n-nobody)
	}

	// The toast, a server event for ann's account (ui.EmitFor): bob's page
	// sends, ann's page shows it, bob's and no one's do not.
	pages["bob"].click(".send-ann")
	pages["ann"].waitFor(`document.querySelector(".toast").textContent === "A message for ann arrived."`)
	time.Sleep(300 * time.Millisecond)
	for _, account := range []string{"bob", ""} {
		if got := pages[account].evaluate(`document.querySelector(".toast").textContent`); got != `""` {
			t.Errorf("the toast of %q's page: %s", account, got)
		}
	}

	// Hidden during the message: ann's page renders it when shown; bob's,
	// hidden and shown too, asks for nothing.
	for _, account := range []string{"ann", "bob"} {
		pages[account].hide()
		pages[account].waitFor(`document.documentElement.dataset.templstackLive === "hidden"`)
	}
	ann, bob, nobody = asked()
	text := deliver("ann")
	time.Sleep(500 * time.Millisecond)
	if a, b, n := asked(); a != ann || b != bob || n != nobody {
		t.Errorf("shard requests while hidden: ann %d, bob %d, no one %d", a-ann, b-bob, n-nobody)
	}
	for _, account := range []string{"ann", "bob"} {
		pages[account].show()
		pages[account].waitFor(`document.visibilityState === "visible" && document.documentElement.dataset.templstackLive === "open"`)
	}
	pages["ann"].waitFor(shows(text))
	time.Sleep(500 * time.Millisecond)
	if a, b, n := asked(); a != ann+1 || b != bob || n != nobody {
		t.Errorf("shard requests once shown: ann %d, bob %d, no one %d; want 1, 0, 0", a-ann, b-bob, n-nobody)
	}

	// Signed out: the page's connection is made again without an audience,
	// and a message for ann makes no request from it.
	pages["ann"].click(".sign-out")
	pages["ann"].waitFor(shows("Sign in to see an inbox."))
	time.Sleep(500 * time.Millisecond)
	ann, bob, nobody = asked()
	deliver("ann")
	time.Sleep(500 * time.Millisecond)
	if a, b, n := asked(); a != ann || b != bob || n != nobody {
		t.Errorf("shard requests after the sign-out: ann %d, bob %d, no one %d; want none", a-ann, b-bob, n-nobody)
	}
}
