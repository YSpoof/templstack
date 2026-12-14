// Package account is the part of the application behind a sign-in, under
// /account: its layout redirects a visitor who is not signed in to /signin.
package account

import (
	"context"
	"io"
	"maps"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// The application's sessions: the session cookie holds a random token, and
// this store keeps who signed in under the session's id, the token's hash,
// until when. A real application keeps them in its database.
const (
	// maxAge bounds a session: the cookie's and the store's expiry.
	maxAge = 7 * 24 * time.Hour
	// maxSessions bounds the store: a full store forgets the session
	// that ends first.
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

// SignInLink returns the sign-in page with back, the page to return to, in
// ?next=. back comes from the request, as long as the visitor made it (a
// long search term in the address is enough), and a redirect destination
// has a limit: when it does not fit, the link has no next, and the visitor
// lands on the default page after signing in.
func SignInLink(back string) string {
	if link := "/signin?next=" + url.QueryEscape(back); ui.LocalPath(link) {
		return link
	}
	return "/signin"
}

// ReturnTo returns the page to come back to after signing in, for
// SignInLink: the address of a GET or HEAD request; the path alone of any
// other (a form's post), whose query names the form (_form) and is no
// page's address.
func ReturnTo(r *http.Request) string {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return r.URL.RequestURI()
	}
	return r.URL.EscapedPath()
}

// SignedIn returns the name of who is signed in in the session of the
// request ctx belongs to, or "". Reading the session makes the page
// Cache-Control: private, no-store.
func SignedIn(ctx context.Context) string {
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

// SignIn starts a new session for name: the session the request had, if
// any, is forgotten, so a token planted before the sign-in signs no one in.
func SignIn(ctx context.Context, name string) {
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

// SignOut ends the session of the request ctx belongs to: forgotten here,
// its cookie deleted in the browser.
func SignOut(ctx context.Context) {
	id := ui.Session(ctx)
	sessions.Lock()
	delete(sessions.byID, id)
	sessions.Unlock()
	ui.EndSession(ctx)
}

// signOut is the form of the sign-out button: it ends the session and goes
// to the sign-in page. A form, not a page: a page would sign the visitor out
// on a prefetch or from another site's link.
var signOut = ui.NewForm("account.signOut", func(cx *ui.Cx, _ struct{}) error {
	SignOut(cx)
	cx.Redirect("/signin")
	return nil
})

// status is a shard of the account page. It renders again whenever the
// signal checks changes and redirects to /signin once nobody is signed in.
var status = ui.NewShard1("account.status", Status)

// guard renders c for a visitor who is signed in and redirects anyone else
// to to.
func guard(to string, c templ.Component) templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if SignedIn(ctx) == "" {
			return ui.Redirect(to).Render(ctx, w)
		}
		return c.Render(ctx, w)
	})
}
