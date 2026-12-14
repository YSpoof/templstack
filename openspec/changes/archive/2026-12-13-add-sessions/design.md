# Design

## Context

`servePage` renders into memory, then writes headers and the page; page code
cannot reach the `http.ResponseWriter`. Procedures (`serveCall`), shards
(`shardserve.go`) and form submissions (`add-forms`) write their own answers.
`ui.Request(ctx)` exists only inside renders. The runtime keeps fetched pages
for 30 seconds and forgets them when a procedure call or shard request is sent
and answered (`forgetPages`, `browser/runtime.js`). Pages answer
`Cache-Control: private, no-cache`. `add-middleware` (built) runs a
directory's chain around its pages, endpoints, procedures and shards
(`ui/middleware.go`: `behind`, `serveBehind`), passing values with
`context.WithValue`, and its `redirectWriter` turns a middleware 3xx into the
runtime's 204 redirect answer, removing only `Location`, `Content-Type` and
`Content-Length`, so `Set-Cookie` already stays. `add-redirects` (built)
brings `ui.LocalPath`.

Status: approved. The project owner approved the recommended answer to each
question below, which are decided; the specs are written on them. Built
before `add-forms`: the form parts (`formserve.go`, the sign-in form, the
submission case of forgetting fetched pages) land with `add-forms`.

## Goals / Non-Goals

**Goals:** set and read cookies from every place server code runs; safe flags
by default; a session token the application can trust without crypto of its
own; fixation and caching handled; plain `http` in development.

**Non-Goals:** a store, user accounts, password hashing, sealed data cookies,
sliding expiry, rate limiting, flash messages.

## Decisions

### 1. API: five functions, all on a context

```go
func Cookie(ctx context.Context, name string) string
func SetCookie(ctx context.Context, name, value string, maxAge time.Duration)
func StartSession(ctx context.Context, maxAge time.Duration) (id string)
func Session(ctx context.Context) (id string)
func EndSession(ctx context.Context)
```

`*ui.Cx` implements `context.Context` (delegating to its request context), so
a procedure or form handler writes `ui.Session(cx)`. Reason: one function per
concept that works in a template (`ctx`) and a handler (`cx`), instead of a
second set of methods on `Cx`.

`maxAge` 0 is a browser-session cookie, negative deletes. Outside a request
the framework serves (no request record in `ctx`) every function panics
with a message that names it.

### 2. The request record

Every framework entry (the generated handler, `ui.Page`, `ui.Assets`) puts a
record in the request context, once (`internal/render/request.go`,
`ui/cookie.go`: `install`): the request, the cookies set so far (the session
cookie among them, so the session set or ended in this request needs no field
of its own), whether the header is written, and whether code of the request
read the session. The generated handler installs it first, as the first
statement of its handler function (`w, r = templstackui.Install(w, r)`, through
`gen.Install`), before the clean-path redirect, the browser files, the
middleware and `RouteProtect`, so middleware and endpoints share it. Cookies
are written as `Set-Cookie` when the answer's header is written, through a
writer wrapper with `Unwrap`, `FlushError` and `Flush` (a flush before any
write sends them too); an informational status (1xx) waits for the answer. A
cookie set twice in one request is sent once, the last value. A cookie set
after the header was written panics: it would be lost.

Failed render: `renderPage` resets the record's cookies to what they were
before it when it returns an error (an error, a panic, `ui.Fail`, `NoPage`),
for the page and for each error page tried, so an error page does not carry a
half-done render's cookies; a render that redirected (`add-redirects`) keeps
them. A sign-out is never a page (decision 6). As built, the other answers
need no code of their own: the writer drops every cookie on an answer with a
5xx status, which covers a procedure, shard or form that answers 500, the
refused-redirect 500 and an endpoint's 5xx, without touching `call.go` or
`shardserve.go`. A procedure or shard that fails with a 4xx through `Fail`
keeps them, as the spec asks only for 500. Decided after the security
review: the deletion of the session's cookie is always sent, a 5xx and a
failed render included (the record keeps it through `Reset` and `Write`), so
a sign-out that fails after `EndSession` still signs out; the application
deletes its row first.

The request to `add-middleware` is met: the record exists before the first
middleware, and `redirectWriter` keeps the `Set-Cookie` the chain wrote, by
`ui.SetCookie` or `http.SetCookie`.

### 3. Cookie flags

Always `Path=/`, `HttpOnly`, `SameSite=Lax`, no `Domain`. Outside
development mode also `Secure` and the name gets the `__Host-` prefix, which
the browser only accepts with exactly these flags, so a subdomain or an
`http` page cannot plant or overwrite it. `Cookie` reads the prefixed name in
the same mode. In development mode (`TEMPLSTACK_DEV=1`, already the switch of
`templstack dev`) neither, because Safari and LAN addresses refuse `Secure`
cookies over `http`. The names differ by mode, so a development cookie is
never read in production. A production program served over plain `http`
gets no cookies back: sign-in fails visibly instead of sending tokens in
clear.

Values are percent-encoded on write (`url.QueryEscape`) and decoded on read;
a value that does not decode, that another encoding of a value gives (the
re-encoded value must be the cookie's), or that is not UTF-8 reads as `""`. A
name outside the HTTP token characters, one starting with `__Host-` or
`__Secure-` in any case (the prefix is the framework's, by mode), the reserved
session name, or a name (prefix included) and encoded value over 4000 bytes together panics: those are program
errors, and a browser would drop the cookie silently.

Rejected: `ui.SetCookie(ctx, *http.Cookie)`. Every flag would be the
caller's choice, and a zero `HttpOnly` means "off".

### 4. Sessions: token in the cookie, data in the application's store

Evaluated:

| | (a) opaque token, app stores by its hash | (b) sealed cookie (AES-GCM) | (c) both |
| --- | --- | --- | --- |
| revocation, sign-out everywhere | delete rows | impossible before expiry without a server list | (a)'s |
| key management | none | key from env, rotation, a key ring | (b)'s |
| cookie size | 43 bytes | grows with data, 4 KB cap | both |
| server state | the app's table | none | both |
| stale data | none | a copy per cookie | mixed |

Recommended: **(a)** for the first version. Sign-in needs revocation, and a
table the application already has is simpler than key rotation. Preferences
that need no server state use plain cookies.

Token: 32 bytes of `crypto/rand`, base64url without padding (43 characters),
in the reserved cookie `session` (`__Host-session`). Id: the lower-case hex
SHA-256 of the token. Reason: a dump of the application's table or a log line
holds no usable token, and a 256-bit random token needs no salt or HMAC.

- `StartSession(ctx, maxAge)` always makes a new token (fixation: the
  framework never adopts a token the browser offers) and returns its id; it
  replaces any session cookie of the request. The application deletes the
  old id (`Session(ctx)` before the call) and stores the new one with its
  expiry.
- `Session(ctx)` returns the id set or ended in this request, else the id of
  the request's cookie, else `""`. A cookie that is not exactly 43 base64url
  characters gives `""`. It never checks the store: the application looks the
  id up, and an unknown id means signed out.
- `EndSession(ctx)` deletes the cookie; `Session(ctx)` is `""` after it.
- Expiry: the cookie's `Max-Age` bounds it in the browser; the application
  stores and checks the real expiry. Sliding renewal is open question 3.
- Sign-out everywhere: the application deletes every id of the user.

Shards and procedures carry the page's cookies (`credentials:
"same-origin"`), so they see the same id; a shard rendered again reads its own
request's cookie.

### 5. Caching of signed-in pages

- A page whose request read the session answers `Cache-Control: private,
  no-store`, replacing any `Cache-Control` set before (decided after the
  security review: a middleware's `public, max-age=N` would let a shared
  cache keep a page of a session). As built, "read" is any call of
  `Session`, `StartSession` or `EndSession` during the request: in the render,
  an error page, or a middleware before the page (a guard that reads the
  session makes the page the session's too). Browsers then keep it in
  neither the HTTP cache nor (Firefox, Safari; Chrome after a cookie change)
  the back-forward cache, so Back after sign-out does not show it.
- The runtime's fetched pages are forgotten when a procedure call, shard
  request or form submission is sent and answered (as today, plus
  `add-forms`), and when the document becomes visible again
  (`visibilitychange`), which covers a sign-in or sign-out in another tab.
- A document submission (no JavaScript) loads a new document: no fetched
  pages survive it.

### 6. Prefetch and GET

A page fetched ahead (hover) runs its render, so cookies a page sets on `GET`
are set by a hover, and any site can link to a page with the visitor's cookies
(`SameSite=Lax` sends them on a top-level `GET`). Documented: a `GET` page
never changes state; set cookies on `GET` only for harmless things (a
preference); sign-in and sign-out are procedure calls or form submissions,
which also clear the runtime's fetched pages (a redirect answer of a page does
not). A sign-out page, as an earlier draft suggested, is wrong on all three
counts.

### 7. Sign-in end to end

As built in `examples/hello` before `add-forms`: the sign-in is the existing
procedure `hello.signIn` calling `account.SignIn(cx, name)`, which deletes the
old id, calls `StartSession` and stores the new id in a bounded in-memory map
(`examples/hello/account/account.go`); sign-out is the procedure
`account.signOut`; `RequireAdmin` and the account layout read
`account.SignedIn(ctx)`. The form below replaces the procedure with `add-forms`.

```go
// account/signin.go
type SignIn struct{ Email, Password, Next string }

var signIn = ui.NewForm("account.signIn", func(cx *ui.Cx, in SignIn) error {
	user, ok := users.Check(cx, in.Email, in.Password)
	if !ok {
		return ui.Invalid("", "wrong email or password")
	}
	sessions.Delete(ui.Session(cx))
	id := ui.StartSession(cx, 30*24*time.Hour)
	sessions.Save(id, user.ID, time.Now().Add(30*24*time.Hour))
	cx.Redirect(localPath(in.Next, "/account"))
	return nil
})

var signOut = ui.NewForm("account.signOut", func(cx *ui.Cx, _ struct{}) error {
	sessions.Delete(ui.Session(cx))
	ui.EndSession(cx)
	cx.Redirect("/")
	return nil
})

// account/private/auth.go
//templstack:middleware
func RequireUser(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, ok := sessions.User(ui.Session(r.Context()))
		if !ok {
			http.Redirect(w, r, "/account/signin?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(auth.With(r.Context(), user)))
	})
}
```

```templ
//templstack:page
templ SignInPage() {
	{{ v := signIn.Values(SignIn{Next: ui.Request(ctx).URL.Query().Get("next")}) }}
	<form { signIn.Attrs()... }>
		<p role="alert">{ signIn.Error("") }</p>
		<input name="Email" type="email" value={ v.Email } required/>
		<input name="Password" type="password" required/>
		<input name="Next" type="hidden" value={ v.Next }/>
		<button disabled?={ signIn.Pending() }>Sign in</button>
	</form>
}
```

Flow: a signed-out click on `/account/private` → the middleware's 303 (a
document) or 204 redirect answer (in place, `add-middleware`) → sign-in page →
document submit: 303 with `Set-Cookie`; enhanced: 204 with `Set-Cookie` and
`X-Templstack-Redirect`, fetched pages forgotten → the private page renders
with `no-store`. Sign-out is a one-button form in the layout.

What does not fit, for the owners of the other changes:

1. Resolved: `add-redirects` exported `ui.LocalPath(to) bool`.
2. Resolved: the generated handler installs the record before the chain
   (decision 2); a site wrapper around `Handler()` has none and must read the
   cookie itself (documented in `docs/sessions.md`).
3. A guard written in a page or layout (`ui.Redirect`) does not cover form
   handlers, procedures or shards; only middleware does. Documented in
   `docs/sessions.md`; `add-redirects` open question 6 should point there.
4. `Behind` translates a middleware 3xx for the runtime's fetches; it must
   also cover the runtime's form submissions (a `POST` to a page URL with
   `X-Templstack-Request: 1`, `add-forms`) and keep `Set-Cookie`.
5. A "signed out" message after the redirect needs a flash: possible with
   `SetCookie` and a read-and-delete in the next render, no API; open
   question 5.
6. `Values` returns the password; the template must never write it back
   (`add-forms` docs).

## Risks / Trade-offs

- [Production on plain `http`] No cookie sticks. → Fail closed; documented,
  with the reverse-proxy note.
- [Writer wrapper] Hides optional interfaces. → `Unwrap` for
  `http.ResponseController`; tests for `Flush` through it.
- [GET pages setting cookies run on prefetch] → Documented (decision 6).
- [Other tab] Pages fetched before a sign-out elsewhere stay until the tab is
  shown again. → Covered by the visibility rule; a tab never shown is not
  clicked.
- [`Cx` as a context] A new method set on an existing type. → Additive;
  `cx.Context()` stays.
- [Concurrent edits] `ui/cx.go`, `render.go`, `call.go`, `shardserve.go` are
  touched by `add-redirects`, `add-middleware` and `add-forms`. → Build last.

## Migration Plan

Additive. Generate the route tree again so the handler installs the request
record. Rollback: remove the calls; cookies already set expire.

## Decided Questions

All are decided: the project owner approved the recommended answers.

1. **Session model:** (a) token and application store; (b) sealed cookie;
   (c) both. Decided: (a) (decision 4).
2. **`Secure` and `__Host-` during development:** by development mode; by
   the request's TLS; always. Decided: by development mode.
3. **Sliding expiry:** none (absolute, the application calls `StartSession`
   again to renew); `ui.KeepSession(ctx, maxAge)`. Decided: none.
4. **`Cx` implements `context.Context`:** yes; methods on `Cx` instead.
   Decided: yes (decision 1); the methods are in `ui/cookie.go`.
5. **Flash messages:** none; `ui.Flash(ctx, text)`. Decided: none.
6. **Forget fetched pages on tab return:** yes; no. Decided: yes
   (`createPages` in `browser/navigatePage.js` listens to `visibilitychange`
   and empties the cache when the document is visible).
