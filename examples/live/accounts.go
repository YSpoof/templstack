package main

import (
	"context"
	"slices"
	"sync"

	"github.com/yspoof/templstack/ui"
)

// The tool's inboxes, one per account: a live shard with an audience, so a
// message for one account renders again only in that account's open pages
// (ui.Audience, ui.InvalidateFor). Two accounts, chosen by a form that
// starts a session; there is no password, as in a demonstration.

// accounts are the accounts one can sign in as.
var accounts = []string{"ann", "bob"}

// accountNames is the list the sign-in form offers: the page reads it through
// a resource, so the browser has it as the server does.
var accountNames = ui.NewResource0("live.accounts", func(cx *ui.Cx) ([]string, error) {
	return accounts, nil
})

// maxSessions bounds the sessions kept: a full store forgets them all.
const maxSessions = 1000

var store = struct {
	sync.Mutex
	accounts map[string]string // session id -> account
	inboxes  map[string]int    // account -> messages received
}{accounts: map[string]string{}, inboxes: map[string]int{}}

// accountOf returns the account signed in in the session of the request
// ctx belongs to, or "". It is the inbox's audience: cheap, as it runs
// once per placement and once per connect.
func accountOf(ctx context.Context) string {
	id := ui.Session(ctx)
	store.Lock()
	defer store.Unlock()
	return store.accounts[id]
}

// messages returns how many messages account received.
func messages(account string) int {
	store.Lock()
	defer store.Unlock()
	return store.inboxes[account]
}

// inbox shows the signed-in account's messages. Its audience is the
// account: ui.InvalidateFor(inbox, account) renders it in that account's
// pages only, and a page of no one learns nothing.
var inbox = ui.NewShard0("live.inbox", Messages, ui.Live(ui.Audience(accountOf)))

// arrived tells the open pages of one account that a message arrived: a
// server event with the inbox's audience (ui.NewEvent, ui.EmitFor), which
// the inbox page shows as a toast. A page hidden or not connected then
// misses it; its inbox shows the count all the same.
var arrived = ui.NewEvent("live:arrived", ui.Audience(accountOf))

// SignIn is what the sign-in form sends.
type SignIn struct{ Account string }

// signIn starts a new session for the chosen account and goes to the inbox
// again. The answer says the session changed, so the page makes its live
// connection again, for the new account.
var signIn = ui.NewForm("live.signIn", func(cx *ui.Cx, in SignIn) error {
	if !slices.Contains(accounts, in.Account) {
		return ui.Invalid("Account", "is not one of the accounts")
	}
	old := ui.Session(cx)
	id := ui.StartSession(cx, 0)
	store.Lock()
	defer store.Unlock()
	delete(store.accounts, old)
	if len(store.accounts) >= maxSessions {
		clear(store.accounts)
	}
	store.accounts[id] = in.Account
	cx.Redirect("/inbox")
	return nil
})

// signOut ends the session and shows the inbox again, of no one: the
// answer makes the page's live connection again, without an audience.
var signOut = ui.NewProc0("live.signOut", func(cx *ui.Cx) string {
	store.Lock()
	delete(store.accounts, ui.Session(cx))
	store.Unlock()
	ui.EndSession(cx)
	cx.Redirect("/inbox")
	return ""
})

// send gives account one more message: a webhook or a job would do the
// same. Only the pages of that account render the inbox again, and only
// they show the toast.
var send = ui.NewProc1("live.send", func(_ *ui.Cx, account string) string {
	if !slices.Contains(accounts, account) {
		return "No such account."
	}
	store.Lock()
	store.inboxes[account]++
	store.Unlock()
	ui.InvalidateFor(inbox, account)
	ui.EmitFor(arrived, account, "A message for "+account+" arrived.")
	return ""
})
