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
request of the tree, as a logger does: so every package is behind middleware,
`/_templstack/exprs.js` holds none of the example's code, and each page loads
its directory's code module, `/_templstack/runtime-HASH/code-ID.js`
(`ID` names the directory). Without the cookie, the module of `/admin` answers
`RequireUser`'s redirect, never the code of its buttons.

- `admin/middleware.go`: `RequireUser`, the middleware: it decides by the cookie,
  never by the path (a call's path is `/_templstack/call/NAME`), hands the
  name on with `context.WithValue`; and the procedure `purge` and the shard
  `stats`, created at package level in the guarded package.
- `admin/index.templ`: the page `/admin`, which writes its own document, and
  the shard's component `Stats`; both read the user with `User(ctx)`.
- `app.templ`: the page `/`, outside the guard; `identify.go`: the public
  procedure that sets the cookie.
- `log.go`: `LogRequests`, the root's middleware, which lets every request
  through.
- `middleware_test.go`: each kind of request without and with the cookie: the
  redirect in the form each needs (303 for a document, 204 with
  `X-Templstack-Redirect` for the runtime), the paths below `/admin`, the
  checks that run before the middleware, and the code modules each visitor
  gets.
- `guarded_e2e_test.go`: in Chrome, the code module requests of each document
  load and navigation in place.

Read `docs/middleware.md`, `docs/server.md` (Middleware) and
`docs/security.md` (Middleware). After editing, regenerate:
`go run ./cmd/templstack generate examples/middleware`.
