package ui

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"sync"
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
// before the call, on a sign-in. Over plain HTTP behind PlainHTTP the digest
// is of the token marked plain, so the id is not the secure form's. ctx is as
// for Cookie. A negative maxAge panics, and so does a call in a resource's
// function, which only reads.
//
// Over a session the request carried it counts as another person's sign-in:
// an act of a page of the old session is refused from then on (412), until the
// page is refreshed or left, this one's too. So a function that signs someone
// in on a page of another ends with Cx.Redirect or Cx.RefreshPage. For the same
// person, a renewal or a change of privileges, call RenewSession. A middleware
// that starts one over another session has the act it ran for refused as well.
func StartSession(ctx context.Context, maxAge time.Duration) string {
	return startSession(ctx, "ui.StartSession", maxAge)
}

// RenewSession is StartSession for the person whose session the request
// carried: a new id and a new expiry, for a sliding expiry or at a change of
// privileges. It is the application's word that the person is the same: the
// page that sent the request goes on with the new session, where StartSession
// has its acts refused. Never call it for who signs in or switches tenant, or
// for an identity that came from elsewhere, as a proxy's header, without
// comparing it with the session's: the old page would act for the new person
// (docs/visitorcheck.md). Call it only when Session gives an id, one the
// application's store knows:
//
//	old := ui.Session(ctx)
//	if data, ok := store.Get(old); ok && data.Renew() {
//		store.Put(ui.RenewSession(ctx, 12*time.Hour), data)
//		store.Expire(old, time.Minute)
//	}
//
// Copy the data to the new id and let the old one live a little longer, rather
// than move it: the browser may have sent other requests with the old cookie,
// which would find no one signed in.
//
// The browser's other open tabs are not told: their acts are refused until
// they are refreshed, unless the application names the visitor (SnapshotVisitor).
//
// It panics when Session gives "": the request carried no session, or ended it,
// and none was started since. There is none to renew then: call StartSession. A
// session StartSession started in the same request, as by a middleware on a
// first visit, it replaces as StartSession would: that stays a sign-in, no
// renewal. The rest is as for StartSession.
func RenewSession(ctx context.Context, maxAge time.Duration) string {
	rec := writeRecord(ctx, "ui.RenewSession")
	old := currentSession(rec)
	if old == "" {
		panic("ui.RenewSession: the request has no session to renew; start one with ui.StartSession")
	}
	same := old == incomingSession(rec) || renewals(rec).has(old)
	id := startSession(ctx, "ui.RenewSession", maxAge)
	if same {
		renewals(rec).ids.Store(id, true)
	}
	return id
}

// renewed holds the ids RenewSession gave in a request to the session it
// carried or to one of them: sessions of the person the request arrived with.
type renewed struct{ ids sync.Map }

// renewedKey keys the renewed of a request's record (Once).
type renewedKey struct{}

func renewals(rec *render.Request) *renewed {
	v, _ := rec.Once(renewedKey{}, func() any { return new(renewed) })
	return v.(*renewed)
}

func (r *renewed) has(id string) bool {
	_, ok := r.ids.Load(id)
	return ok
}

// startSession is StartSession for the call named caller.
func startSession(ctx context.Context, caller string, maxAge time.Duration) string {
	rec := writeRecord(ctx, caller)
	if maxAge < 0 {
		panic(caller + ": maxAge is negative; end a session with ui.EndSession")
	}
	rec.ReadSession()
	b := make([]byte, tokenBytes)
	_, _ = rand.Read(b) // never fails
	token := tokenEncoding.EncodeToString(b)
	setCookie(rec, caller, wireName(rec.PlainCookies(), sessionCookie), token, maxAge)
	id := sessionID(rec.PlainCookies(), token)
	if c, ok := ctx.Value(checkedConnKey{}).(*liveConn); ok {
		hub.started(c, id)
	}
	return id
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

// EndSessions ends the live connections of the sessions ids, those of every
// page that is open with one, for a session that ends in another request
// than its visitor's own: a back-channel logout of an identity provider, an
// administrator who removes a member, a job that expires sessions. An id is
// what StartSession and Session return, as the application stored it.
//
// It ends connections only. It deletes no cookie, as the visitor's browser
// asked nothing, and not the session: that is the application's. Delete the
// session from the store first, then call it:
//
//	store.Delete(ids...)
//	ui.EndSessions(ids...)
//
// Each page connects again at once, and its guards run again. They refuse a
// session the store no longer has; in the other order they may still find
// it, and the new connection stays. A guard that calls SessionGone marks the
// page as signed out: pass refresh false there for a session the application
// ended itself, as for a sign-out, or a single sign-on provider could sign
// the person in again in every open tab.
//
// Call it from any goroutine, inside a request or outside. An empty id, one
// without a connection and one given twice do no harm. It never waits for a
// page. It reaches the pages connected to this process: with several
// replicas, call it in each, as InvalidateFor. It knows only sessions of
// StartSession, none in a cookie of the application's own.
//
// A stream attached to a connection ends with it. One read in its own
// answer does not: a stream without Restart, or a restarting one that could
// not attach. It goes on sending to the ended session until its Duration
// (StreamLimits), 5 minutes by default, or without end under NoLimit. Where
// that matters, its function looks the session up in the store between
// values, by the id Session returned at its start.
func EndSessions(ids ...string) {
	for _, id := range ids {
		hub.sessionEnded(id)
	}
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
