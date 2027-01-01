// Package visitor is the route tree of visitor_e2e_test.go: an application
// of two accounts on the framework's session (ui.StartSession), whose
// records have the same ids in both, as one schema per tenant gives. A page
// one account left open then holds an id that names a record of the other.
package visitor

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/yspoof/templstack/ui"
)

// clientID is the client the page acts on: every account has one of this id.
const clientID = 5

// accounts are the accounts one can sign in as.
var accounts = []string{"ann", "bob"}

// store is the database.
var store struct {
	sync.Mutex
	sessions map[string]string         // session id -> account
	clients  map[string]map[int]string // account -> client id -> name
	arrives  func(*http.Request)       // what the middleware does, nil for nothing
}

// reset signs everyone out, gives each account its client 5 anew and has the
// middleware do nothing.
func reset() {
	store.Lock()
	defer store.Unlock()
	store.sessions, store.arrives = map[string]string{}, nil
	store.clients = map[string]map[int]string{}
	for _, account := range accounts {
		store.clients[account] = map[int]string{clientID: account + "'s own"}
	}
}

func init() { reset() }

// clientOf returns the name of account's client 5.
func clientOf(account string) string {
	store.Lock()
	defer store.Unlock()
	return store.clients[account][clientID]
}

// accountOf returns the account signed in in the session of the request ctx
// belongs to, "nobody" for none.
func accountOf(ctx context.Context) string {
	id := ui.Session(ctx)
	store.Lock()
	defer store.Unlock()
	if account, ok := store.sessions[id]; ok {
		return account
	}
	return "nobody"
}

// write names the client id of the session's account; for nobody it does
// nothing.
func write(ctx context.Context, id int, name string) {
	account := accountOf(ctx)
	store.Lock()
	defer store.Unlock()
	if clients, ok := store.clients[account]; ok {
		clients[id] = name
	}
}

// start signs account in, in place of whoever the session of ctx is.
func start(ctx context.Context, account string) {
	move(ui.Session(ctx), ui.StartSession(ctx, 0), account)
}

// renewed gives the person signed in a new session.
func renewed(ctx context.Context) {
	account, old := accountOf(ctx), ui.Session(ctx)
	move(old, ui.RenewSession(ctx, 0), account)
}

// move has the store know the session id of account, and old no more.
func move(old, id, account string) {
	store.Lock()
	defer store.Unlock()
	delete(store.sessions, old)
	store.sessions[id] = account
}

// who shows the account by the live connection, polled by a timer, badge, the
// layout's, when asked.
var (
	who    = ui.NewShard0("visitor.who", Who, ui.Live(ui.Audience(accountOf)))
	badge  = ui.NewShard0("visitor.badge", Badge)
	polled = ui.NewShard0("visitor.polled", Polled, ui.Every(time.Second))
)

// SignIn is what the sign-in forms send.
type SignIn struct{ Account string }

// signIn starts a session and shows the page anew; signInHere stays on it.
var (
	signIn = ui.NewForm("visitor.signIn", func(cx *ui.Cx, in SignIn) error {
		if !slices.Contains(accounts, in.Account) {
			return ui.Invalid("Account", "is not one of the accounts")
		}
		start(cx, in.Account)
		cx.Redirect("/")
		return nil
	})
	signInHere = ui.NewForm("visitor.signInHere", func(cx *ui.Cx, in SignIn) error {
		if !slices.Contains(accounts, in.Account) {
			return ui.Invalid("Account", "is not one of the accounts")
		}
		start(cx, in.Account)
		cx.Stay()
		return nil
	})
)

// signOut ends the session and shows the page of nobody.
var signOut = ui.NewProc0("visitor.signOut", func(cx *ui.Cx) string {
	store.Lock()
	delete(store.sessions, ui.Session(cx))
	store.Unlock()
	ui.EndSession(cx)
	cx.Redirect("/")
	return ""
})

// renew gives the account a new session, as after a change of privileges;
// become signs in account on the page of another, which stays: an application
// ends with cx.Redirect or cx.RefreshPage.
var (
	renew = ui.NewProc0("visitor.renew", func(cx *ui.Cx) string {
		renewed(cx)
		return "renewed"
	})
	become = ui.NewProc1("visitor.become", func(cx *ui.Cx, account string) string {
		if !slices.Contains(accounts, account) {
			return ""
		}
		start(cx, account)
		return account
	})
)

// rename writes to the client the page names, as the button does.
var rename = ui.NewProc1("visitor.rename", func(cx *ui.Cx, id int) string {
	write(cx, id, "by the button")
	return "saved"
})

// Client is what the save form sends.
type Client struct {
	ID   int
	Name string
}

// save writes to the client the form names, and stays.
var save = ui.NewForm("visitor.save", func(cx *ui.Cx, in Client) error {
	write(cx, in.ID, in.Name)
	cx.Stay(ui.KeepValues)
	return nil
})

// Arrives does what the test says with each request (arrive): it stands for
// middleware that renews an old session, and for an identity proxy whose
// visitor the application signs in.
//
//templstack:middleware
func Arrives(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		store.Lock()
		arrives := store.arrives
		store.Unlock()
		if arrives != nil {
			arrives(r)
		}
		next.ServeHTTP(w, r)
	})
}

// arrive sets what the middleware does with each request from now on.
func arrive(arrives func(*http.Request)) {
	store.Lock()
	defer store.Unlock()
	store.arrives = arrives
}
