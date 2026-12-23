# Middleware

A function marked `//templstack:middleware` guards its directory: the pages
below it, the paths below it that name no page, the procedures and shards
that code of its package creates, and the browser code of its packages. A
guard written in a layout covers pages only; a procedure or a shard is reached
without the page.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/middleware
```

Try: open `/admin` first: the middleware redirects to `/`. Press `I am ada`:
a cookie names you and the browser goes to `/admin`. There, `Purge` calls the
procedure and `Refresh` renders the shard `stats` again; both answer with your
name, which the middleware put in the request's context. Press `Forget me`
(or delete the cookie) and press `Purge` in another tab that still shows the
page: the call is redirected to `/` by the same middleware. The cookie here is
a claim anyone can write: it stands for a sign-in so that the middleware has a
visitor to look for. `examples/sessions` makes a real one.

The page's code is guarded too. `LogRequests`, at the root, runs before every
request of the tree, as a logger does, and refuses no one, so it is marked
`//templstack:middleware publiccode`: the root's code stays in the public
`/_templstack/exprs.js`. `/admin`'s code is its own module,
`/_templstack/runtime-HASH/code-ID.js` (`ID` names the directory), served
behind `LogRequests` and `RequireUser`. Without the cookie, that module answers
`RequireUser`'s redirect, never the code of its buttons. Code module requests,
as `guarded_e2e_test.go` counts them:

| Step | Module requests |
| --- | --- |
| first document load of `/` | 0 |
| second document load of `/` | 0 |
| navigation in place within the root's pages | 0 |
| first entry into `/admin` (in place) | 1, the admin module, 200 |
| back and forth in place again | 0 |

Without `publiccode` each document load of `/` would also fetch, then
revalidate, the root's module, running `LogRequests` once more per load.

- `admin/middleware.go`: `RequireUser`, the middleware: it decides by the cookie,
  never by the path (a call's path is `/_templstack/call/NAME`), hands the
  name on with `context.WithValue`; and the resource `user`, the procedure
  `purge` and the shard `stats`, created at package level in the guarded
  package.
- `admin/index.templ`: the page `/admin`, which the default document wraps, and
  the shard's component `Stats`. The page reads the user through the resource
  `user.Get(ctx)`, so the browser renders it too, behind the same middleware;
  the shard's server-only component reads it with `User(ctx)`.
- `app.templ`: the page `/`, outside the guard; `identify.go`: the public
  procedure that sets the cookie.
- `log.go`: `LogRequests`, the root's middleware, which lets every request
  through, marked `publiccode`, and logs whether a request is for code
  (`ui.CodeRequest`).
- `middleware_test.go`: each kind of request without and with the cookie: the
  redirect in the form each needs (303 for a document, 204 with
  `X-Templstack-Redirect` for the runtime), the paths below `/admin`, the
  checks that run before the middleware, and the code modules each visitor
  gets.
- `guarded_e2e_test.go`: in Chrome, the code module requests of each document
  load and navigation in place.

Read `docs/middleware.md`, `docs/server.md` (Middleware) and
`docs/securitymiddleware.md` (Middleware). After editing, regenerate:
`go run ./cmd/templstack generate examples/middleware`.
