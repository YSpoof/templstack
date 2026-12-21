package main

import (
	"context"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

// maxSessions bounds the store, since anyone who knows the password can sign
// in: a full store forgets everyone. examples/sessions keeps expiries and
// forgets the session that ends first; a real application keeps sessions in
// its database.
const maxSessions = 1000

// sessions holds who signed in, by session id, in this process.
var sessions = struct {
	sync.Mutex
	names map[string]string
}{names: map[string]string{}}

// whoIs returns the name of who is signed in in the request's session, or "".
func whoIs(ctx context.Context) string {
	id := ui.Session(ctx)
	sessions.Lock()
	defer sessions.Unlock()
	return sessions.names[id]
}

// signIn starts a new session for name and forgets the request's old one.
func signIn(ctx context.Context, name string) {
	old := ui.Session(ctx)
	id := ui.StartSession(ctx, 24*time.Hour)
	sessions.Lock()
	defer sessions.Unlock()
	delete(sessions.names, old)
	if len(sessions.names) >= maxSessions {
		clear(sessions.names)
	}
	sessions.names[id] = name
}

// rename changes the name of who is signed in in the request's session.
func rename(ctx context.Context, name string) {
	id := ui.Session(ctx)
	sessions.Lock()
	defer sessions.Unlock()
	if _, ok := sessions.names[id]; ok {
		sessions.names[id] = name
	}
}

// signOut forgets the request's session and deletes its cookie.
func signOut(ctx context.Context) {
	id := ui.Session(ctx)
	sessions.Lock()
	delete(sessions.names, id)
	sessions.Unlock()
	ui.EndSession(ctx)
}
