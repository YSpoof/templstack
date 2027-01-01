package members

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"maps"
	"net/http"
	"slices"
	"sync"
	"time"
)

const (
	// tlsCookie and plainCookie name the application's session cookie, which
	// the framework does not know (cookieName).
	tlsCookie   = "__Host-sid"
	plainCookie = "sid"
	// sessionLife is how long the browser keeps it. A real store holds and
	// checks the expiry too.
	sessionLife = 24 * time.Hour
	// maxSessions bounds the store: a full one forgets everyone.
	maxSessions = 1000
	// endedLife is how long a session ended here is remembered. Do not copy
	// it: ten minutes is enough only because each session here is ended by
	// the browser that holds it, so its cookie arrives no more but with a
	// request already under way. With a sign-out of other devices remember
	// it for the cookie's whole life, sessionLife.
	endedLife = 10 * time.Minute
	// maxEnded bounds those remembered: beyond it any one makes room, and a
	// request with its cookie then passes for one of a lost session. Do not
	// copy that either: a real store keeps them as rows with an end, or says
	// refresh to no one once it dropped one early.
	maxEnded = 1000
)

// sessionID is the SHA-256 of a session's token: the store holds no token.
type sessionID [sha256.Size]byte

// accounts are the accounts one can sign in as.
var accounts = []string{"ann", "bob"}

// store holds the sessions, when those ended here ended, and the messages
// each account received, in this process: a restart forgets them.
var store = struct {
	sync.Mutex
	sessions map[sessionID]string
	ended    map[sessionID]time.Time
	inboxes  map[string]int
}{sessions: map[sessionID]string{}, ended: map[sessionID]time.Time{}, inboxes: map[string]int{}}

// Known reports whether account is one of the accounts.
func Known(account string) bool { return slices.Contains(accounts, account) }

// SignIn starts a new session for account, with a new token, and ends the one
// r carried.
func SignIn(w http.ResponseWriter, r *http.Request, account string) {
	old, _ := sessionOf(r)
	fresh := rand.Text()
	store.Lock()
	defer store.Unlock()
	end(old)
	if len(store.sessions) >= maxSessions {
		clear(store.sessions)
	}
	store.sessions[sha256.Sum256([]byte(fresh))] = account
	setCookie(w, r, fresh, int(sessionLife.Seconds()))
}

// SignOut ends the session r carried and deletes its cookie.
func SignOut(w http.ResponseWriter, r *http.Request) {
	old, _ := sessionOf(r)
	store.Lock()
	defer store.Unlock()
	end(old)
	setCookie(w, r, "", -1)
}

// end ends the session id and remembers that it did, for a session it knows.
// The caller holds the store's lock.
func end(id sessionID) {
	if _, known := store.sessions[id]; !known {
		return
	}
	delete(store.sessions, id)
	now := time.Now()
	maps.DeleteFunc(store.ended, func(_ sessionID, at time.Time) bool { return now.Sub(at) > endedLife })
	for other := range store.ended {
		if len(store.ended) < maxEnded {
			break
		}
		delete(store.ended, other)
	}
	store.ended[id] = now
}

// Forget drops every session, as a restart of the program does.
func Forget() {
	store.Lock()
	defer store.Unlock()
	clear(store.sessions)
	clear(store.ended)
}

// cookieName returns the name of the session's cookie for r: over TLS the one
// with the __Host- prefix, which no other host of the site can plant, and on
// plain HTTP, as this program is run, the plain one, which goes without
// Secure. Behind a proxy that ends TLS every request arrives plain: name the
// cookie by the program's configuration there, never by a header.
func cookieName(r *http.Request) string {
	if r.TLS != nil {
		return tlsCookie
	}
	return plainCookie
}

func setCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int) {
	http.SetCookie(w, &http.Cookie{Name: cookieName(r), Value: value, Path: "/", MaxAge: maxAge, Secure: r.TLS != nil, HttpOnly: true, SameSite: http.SameSiteLaxMode})
}

// sessionOf returns the session r carries, and whether it carries one.
func sessionOf(r *http.Request) (id sessionID, sent bool) {
	c, err := r.Cookie(cookieName(r))
	if err != nil {
		return sessionID{}, false
	}
	return sha256.Sum256([]byte(c.Value)), true
}

// VisitorOf returns a name of the visitor of r for ui.SnapshotVisitor: the id
// of the session r carries, random and new at each sign-in, or "" without one
// known here. A page acts only for the name it was rendered with. The id will
// do because no session here is renewed; an application that gives a session a
// new token while its visitor stays signed in keeps a random value of the
// sign-in in the session's row, copies it to the new one and returns that, or
// the other open tabs are refused after each renewal.
func VisitorOf(r *http.Request) string {
	id, _ := sessionOf(r)
	store.Lock()
	defer store.Unlock()
	if _, known := store.sessions[id]; !known {
		return ""
	}
	return hex.EncodeToString(id[:])
}

// signedIn returns the account of the session r carries, or "". lost is
// whether r carries a session that is unknown here and was not ended here: a
// restart forgot it, or it expired.
func signedIn(r *http.Request) (account string, lost bool) {
	id, sent := sessionOf(r)
	store.Lock()
	defer store.Unlock()
	account, known := store.sessions[id]
	_, ended := store.ended[id]
	return account, sent && !known && !ended
}
