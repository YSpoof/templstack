# own_session

An application that keeps its visitors signed in with a cookie of its own,
`sid` (`__Host-sid` over TLS), set and deleted by plain `net/http` handlers beside the route tree,
instead of `ui.StartSession`. It tells the browser's other tabs of each
change, and an open page that its session is gone.

    go run ./examples/own_session

Open http://127.0.0.1:8080 in two windows and sign in as ann. There is no
password, as in a demonstration. Leave the second window alone and, in the
first:

- `Use another account`: the first window goes to the login; the second dims
  its inbox, says "You are signed out", and stays where it is. Sign in as bob:
  the second shows bob's inbox and says that someone signed in anew. It was
  rendered for ann, so its `Send a message` is refused and bob gets none, until
  `Show the page again` fetches it for bob.
- `Sign out`: the same, though the first lands on `/signedout`, a page without
  the runtime.
- Sign in again, open `/?from=mail` in the second, then stop the program and
  start it again: it has forgotten its sessions. Within half a minute, untouched,
  the second window goes to the login by itself, once, and signing in leads
  back to `/?from=mail`.

What to look at:

- `session.go`: `App`, the mux with the two handlers and the tree. `login` and
  `logout` answer a plain form with a 303 and call `ui.SessionChanged`.
- `members/guard.go`: `Guard`, the middleware of the signed-in pages. It
  redirects a request for a page to the login, with the page's address, and
  answers the runtime's requests for its parts, below `/_templstack/`, with a
  401, so that no part takes an open tab to the login after a sign-out. It
  calls `ui.SessionGone` before either, with `refresh` only when the browser
  still sent a session and the program lost it: `members/store.go` remembers
  for ten minutes the sessions it ended itself, which a request under way may
  still carry.
- `visitor.go`: `Visitor`, the root's middleware, marked `publiccode`: it names
  the visitor of every page by the session (`ui.SnapshotVisitor`), so that
  nothing of one stays on screen or in a snapshot for the next, and a page
  acts only for the visitor it was rendered for.
- `members/inbox.go`, `members/index.templ`: `/`, with the inbox as a live
  shard per account (`ui.Audience`), which shows the account's name too.
- `members/store.go`: the sessions, in memory, and their cookie. `VisitorOf`
  names the visitor by the session's id: no session is renewed here. An
  application that renews them needs a name that survives the renewal.
- `app.templ`: the layout, with the styles on
  `html[data-templstack-session="gone"]` and `"changed"`.
- `login.templ`: the login, which keeps `next` for its form; `signedout.templ`:
  `csr=false`, with `ui.SessionNewsScript`.
- `own_session_test.go`: the cookies and headers of the handlers and of the
  guard, and the refused act of a page of another visitor. `own_session_e2e_test.go`: the three tries above, a session forgotten
  without a restart and a shard that meets the guard first, in Chrome;
  `chrome_e2e_test.go` drives it.

Read `docs/ownsessions.md` and `docs/visitorcheck.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/own_session`.
