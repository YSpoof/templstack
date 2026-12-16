package ui

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"time"

	"github.com/yspoof/templstack/internal/render"
)

// Sessions: the reserved cookie holds a random token; the application
// stores its data under the session's id, the SHA-256 of the token, so a
// dump of its table or a log line holds no token that signs anyone in.

const (
	// sessionCookie is the reserved name of the session's cookie,
	// __Host-session where cookies take the prefix (wireName).
	sessionCookie = "session"
	// tokenBytes is the size of a session token before encoding: 256
	// random bits need neither salt nor key.
	tokenBytes = 32
)

// tokenEncoding writes a token as 43 characters of base64url.
var tokenEncoding = base64.RawURLEncoding.Strict()

// StartSession starts a new session for the visitor of the request ctx
// belongs to and returns its id: it makes a new random token, sets it in
// the session's cookie (with the flags of SetCookie, for maxAge; 0 ends
// with the browser session) and returns the token's SHA-256 in lower-case
// hexadecimal, 64 characters, which the application stores with the
// session's data and expiry. It never keeps a token the request carried,
// so a token an attacker planted signs no one in. A session the request had
// stays in the application's store: delete it, by the id Session returned
// before the call, on a sign-in. Starting again renews the expiry. Over
// plain HTTP behind PlainHTTP the digest is of the token marked plain, so
// the id is not the secure form's. ctx is as for Cookie. A negative maxAge
// panics, and so does a call in a resource's function, which only reads.
func StartSession(ctx context.Context, maxAge time.Duration) string {
	rec := writeRecord(ctx, "ui.StartSession")
	if maxAge < 0 {
		panic("ui.StartSession: maxAge is negative; end a session with ui.EndSession")
	}
	rec.ReadSession()
	b := make([]byte, tokenBytes)
	_, _ = rand.Read(b) // never fails
	token := tokenEncoding.EncodeToString(b)
	setCookie(rec, "ui.StartSession", wireName(rec.PlainCookies(), sessionCookie), token, maxAge)
	return sessionID(rec.PlainCookies(), token)
}

// Session returns the id of the session of the request ctx belongs to: the
// one StartSession started in this request, "" after EndSession in it,
// else the id of the token the request's session cookie carries, else "".
// A cookie that is not a token, 43 characters of base64url, gives "". It
// does not look the id up: the application does, and an id it does not
// know, or whose expiry passed, is no one signed in. A page render that
// calls it, or whose request's middleware did, answers Cache-Control:
// private, no-store, whatever Cache-Control was set before. ctx is as for
// Cookie.
func Session(ctx context.Context) string {
	rec := record(ctx, "ui.Session")
	rec.ReadSession()
	warnLiveSession(ctx)
	return currentSession(rec)
}

// currentSession returns the id of the request's session, or "".
func currentSession(rec *render.Request) string {
	wire := wireName(rec.PlainCookies(), sessionCookie)
	if c := rec.Lookup(wire); c != nil {
		if c.MaxAge < 0 {
			return ""
		}
		return sessionID(rec.PlainCookies(), c.Value)
	}
	return incomingSession(rec)
}

// incomingSession returns the id of the session the request's cookie
// carried as it arrived, or "": never one that code of the request set.
func incomingSession(rec *render.Request) string {
	token, _ := rec.Incoming(wireName(rec.PlainCookies(), sessionCookie))
	if b, err := tokenEncoding.DecodeString(token); err != nil || len(b) != tokenBytes {
		return ""
	}
	return sessionID(rec.PlainCookies(), token)
}

// EndSession deletes the session's cookie on the answer of the request ctx
// belongs to; Session gives "" afterwards in the request. The deletion is
// sent with any answer, a 5xx or a failed render included, so a sign-out
// that fails after it still signs out. The session's
// data stays in the application's store: delete it, by the id Session
// returned before the call. ctx is as for Cookie. It panics in a
// resource's function, which only reads.
func EndSession(ctx context.Context) {
	rec := writeRecord(ctx, "ui.EndSession")
	rec.ReadSession()
	setCookie(rec, "ui.EndSession", wireName(rec.PlainCookies(), sessionCookie), "", -1)
}

// sessionID returns the id of a session token, in the plain cookie form
// when plain. Outside development mode the id of a plain cookie is the
// digest of "plain:" and the token: a token sent in clear on a PlainHTTP
// listener is no session of a TLS listener sharing the store.
func sessionID(plain bool, token string) string {
	if plain && !render.Dev {
		token = "plain:" + token
	}
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
