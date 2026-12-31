package members

import "github.com/yspoof/templstack/ui"

// Inbox shows the messages of the signed-in account, live: its audience is
// the account Guard let through.
var Inbox = ui.NewShard0("ownSession.inbox", Messages, ui.Live(ui.Audience(accountOf)))

// send gives the signed-in account one more message, which every page of the
// account shows.
var send = ui.NewProc0("ownSession.send", func(cx *ui.Cx) string {
	account := accountOf(cx)
	store.Lock()
	store.inboxes[account]++
	store.Unlock()
	ui.InvalidateFor(Inbox, account)
	return ""
})

// received returns how many messages account received.
func received(account string) int {
	store.Lock()
	defer store.Unlock()
	return store.inboxes[account]
}
