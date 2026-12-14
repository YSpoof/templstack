package main

import (
	"context"
	"maps"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

// The sessions of this example: the session cookie holds a random token, and
// this store keeps who signed in under the session's id, the token's hash,
// until when. It lives in this process: a restart signs everyone out, and a
// second server would not know the first one's sessions. A real application
// keeps them in its database.
const (
	// maxAge bounds a session: the cookie's and the store's expiry.
	maxAge = 7 * 24 * time.Hour
	// maxSessions bounds the store, since anyone can sign in: a full store
	// forgets the session that ends first.
	maxSessions = 1000
)

type signedIn struct {
	name  string
	until time.Time
}

var sessions = struct {
	sync.Mutex
	byID map[string]signedIn
}{byID: map[string]signedIn{}}

// whoIs returns the name of who is signed in in the session of the request
// ctx belongs to, or "". An id the store does not know, or one whose expiry
// passed, is no one signed in. Reading the session makes the page
// Cache-Control: private, no-store.
func whoIs(ctx context.Context) string {
	id := ui.Session(ctx)
	sessions.Lock()
	defer sessions.Unlock()
	s, ok := sessions.byID[id]
	if !ok || time.Now().After(s.until) {
		delete(sessions.byID, id)
		return ""
	}
	return s.name
}

// signIn starts a new session for name: the session the request had, if any,
// is forgotten, so a token planted before the sign-in signs no one in.
func signIn(ctx context.Context, name string) {
	old := ui.Session(ctx)
	id := ui.StartSession(ctx, maxAge)
	now := time.Now()
	sessions.Lock()
	defer sessions.Unlock()
	delete(sessions.byID, old)
	if len(sessions.byID) >= maxSessions {
		maps.DeleteFunc(sessions.byID, func(_ string, s signedIn) bool { return now.After(s.until) })
	}
	if len(sessions.byID) >= maxSessions {
		first := ""
		for id, s := range sessions.byID {
			if first == "" || s.until.Before(sessions.byID[first].until) {
				first = id
			}
		}
		delete(sessions.byID, first)
	}
	sessions.byID[id] = signedIn{name: name, until: now.Add(maxAge)}
}

// signOut ends the session of the request ctx belongs to: forgotten here,
// its cookie deleted in the browser.
func signOut(ctx context.Context) {
	id := ui.Session(ctx)
	sessions.Lock()
	delete(sessions.byID, id)
	sessions.Unlock()
	ui.EndSession(ctx)
}
