# Sessions

Sign-in and sign-out. The framework makes the session's cookie, with flags that
are not options, and gives the application the session's id; the application
keeps who signed in under it. The store here lives in memory and is bounded,
and says so: a restart signs everyone out, and a second server would not know
the sessions of the first. A real application keeps them in its database.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/sessions
```

Try: open `/`: not signed in, so the page redirects to `/signin?next=%2F`. Sign
in with any name and the password `secret`; a wrong password shows a message.
The page shows your name; the session cookie is in the browser's storage
(`__Host-session` outside development mode, `HttpOnly`). Press `Sign out`: the
cookie is deleted and you are back at `/signin`. Use the browser's back button
after signing out: the page is not shown from a cache, since a page that read
the session is `Cache-Control: private, no-store`.

- `store.go`: the store; `signIn` starts a session with `ui.StartSession` and
  forgets the old one, `whoIs` reads `ui.Session` and looks the id up,
  `signOut` forgets it and calls `ui.EndSession`.
- `procs.go`: the resource `sessions.viewer`, with the link to the sign-in
  page it redirects to, and the procedures `sessions.signIn` and
  `sessions.signOut`. Sign-in
  redirects to `next` only when `ui.LocalPath` accepts it. Sign-out is a
  procedure and never a page: a link, a prefetch on hover or another site could
  otherwise sign someone out.
- `app.templ`: `Home`, the page that needs a visitor, reads the `sessions.viewer`
  resource, which redirects (`cx.Redirect`) when `whoIs` says nobody: the
  session is read in the resource, so the browser can render the page as the
  server does. `signin.templ`: `SignIn`, the form; `next` is URL state.
- `sessions_test.go`: the guard, the viewer resource, the cookie's flags, the new session at each
  sign-in, the checked `next`, the sign-out.

The check is in the resource the page reads; procedures and shards of a
directory are not covered by it, and neither is the page's own markup, which
is public code once views navigate (`docs/pageviews.md`): only what the
resource returns is kept for the visitor. Put the check in a middleware to
cover them all (`examples/middleware`). Read `docs/sessions.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/sessions`.
