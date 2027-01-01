# Cookies and sessions

Server code sets and reads cookies through package `ui`, with safe flags that
are not options, and starts sessions whose data the application stores.
For a session in a cookie of the application's own: `docs/ownsessions.md`.

## Cookies

```go
func Cookie(ctx context.Context, name string) string
func SetCookie(ctx context.Context, name, value string, maxAge time.Duration)
```

Every function here takes the context of a request the framework serves: the
`ctx` of a component (page, layout, error page, shard), the `*ui.Cx` of a
procedure (`Cx` is a `context.Context`, that of the request), or
`r.Context()` in an endpoint or a middleware of a route tree, or behind
`ui.Page` or `ui.Assets`. Any other context panics with a message that names
the function.

`internal/integration/theme.go` keeps a theme in a cookie, set by a form and read
by the page:

```go
var setTheme = ui.NewForm("integration.theme", func(cx *ui.Cx, in ThemeInput) error {
	if in.Theme != "light" && in.Theme != "dark" {
		return ui.Invalid("Theme", "is light or dark")
	}
	ui.SetCookie(cx, "theme", in.Theme, 365*24*time.Hour)
	return nil
})

func theme(ctx context.Context) string {
	if ui.Cookie(ctx, "theme") == "dark" {
		return "dark"
	}
	return "light"
}
```

A cookie is set in a procedure or a form's function, not while a page
renders: a page renders for a prefetch too (on hover, on focus, for a link
in view), without the visitor asking for anything (see "GET changes
nothing" below).

### A theme without a flash

The theme has to be on `<html>` in the first bytes the browser paints, so the
server writes it. The choice lives in a cookie, and the root layout reads it
(a layout is exempt from the rule of universal pages, `docs/structure.md`, so
it may read a cookie while the server renders):

```templ
//templstack:layout
templ Layout() {
	<!DOCTYPE html>
	<html lang="en" data-theme={ theme(ctx) }>
		<head>
			@ui.Scripts()
		</head>
		<body>
			{ children... }
		</body>
	</html>
}
```

A form sets it, as `setTheme` above, or a procedure that sets the cookie and
refreshes the page, as `examples/language/language.go` does for its language:

```go
var switchTheme = ui.NewProc1("app.theme", func(cx *ui.Cx, theme string) struct{} {
	if theme == "light" || theme == "dark" {
		ui.SetCookie(cx, "theme", theme, 365*24*time.Hour)
		cx.RefreshPage()
	}
	return struct{}{}
})
```

The refreshed page brings the new `<html>` attributes, which a navigation
copies (`browser/navigateSwap.js`). Neither `rx.LocalStorage` nor a module
script gives this: a stored signal is applied when the page is bound, after
the first paint (`docs/storedstate.md`, How the page shows it), and a module
script is deferred, so the page paints in the server's theme first.

- `maxAge` 0: a cookie that ends with the browser session; negative: deletes
  the cookie; positive: its `Max-Age`, rounded up to whole seconds, at most
  400 days, the browsers' own cap (a longer one is sent as 400 days).
- The value is any text: it is percent-encoded on the way out and decoded on the
  way in. A cookie whose value does not decode, was encoded otherwise, or is not
  UTF-8 reads as `""`, as a missing one does.
- A cookie set earlier in the same request is what `Cookie` returns, `""` once
  deleted. A name set twice in a request is sent once, with the last value.
- `Cookie` refuses the names `SetCookie` refuses, `session`, `flash` and
  `templstack-news` among them: the session's token is read only through
  `Session`, which gives its id, and a flash only through `Flashed` (below).
- Program errors panic, naming the cookie: a name that is not an HTTP token,
  one that starts with `__Host-` or `__Secure-` in any case, the reserved names
  `session`, `flash` and `templstack-news`, a name (with its `__Host-` prefix) and encoded value over 4000
  bytes together (a browser drops it without a word; a value from a visitor is
  bounded before the call, `docs/securityforms.md`, "Cookies and sessions"), and a cookie set after the answer's header was written or the
  connection was taken over (`Hijack`, as a WebSocket upgrade does; the
  cookies set before are not sent then).
- A form's function (`docs/forms.md`) sets cookies as a procedure does: they
  go out with its 303 or 204, and with its 422 too; only a 5xx drops them. A
  flash is the exception: its cookie goes out only as "Flash messages" below
  says.

### Flags

Every cookie gets `Path=/`, `HttpOnly`, `SameSite=Lax` and no `Domain`.
Outside development mode it also gets `Secure` and its name the prefix
`__Host-` (`theme` is `__Host-theme`), which a browser takes only with exactly
these flags from a secure page: a subdomain or a plain `http` page cannot plant
or overwrite it.

```
Set-Cookie: __Host-theme=dark; Path=/; Max-Age=31536000; HttpOnly; Secure; SameSite=Lax
```

In development mode (`TEMPLSTACK_DEV=1`, set by `templstack dev`) neither, so
plain `http` works in every browser, on a LAN address too. The names differ by
mode, so a cookie of development mode is never read in production.

By default a production program served over plain `http` gets no cookie back
(browsers treat `localhost` and `127.0.0.1` as secure): sign-in fails visibly
instead of sending tokens in clear. Behind a TLS-terminating proxy nothing
changes.

A handler served over plain `http` on purpose, a console on a LAN or a VPN, is
wrapped in `ui.PlainHTTP(h, "host:port")` (`docs/listeners.md`). Its requests
without TLS get every cookie, the session's and the flash's too, under the
plain name without `Secure`; its requests with TLS keep `__Host-` and
`Secure`. A cookie of one form is never read as the other
(`TestPlainHTTPCookieForm`).

### When cookies are sent

The cookies go out with whatever answer the request gets: a page, a redirect
(the 303 of a document, the 204 answer of the runtime), a procedure's result,
a shard's content, an endpoint's own answer. They are dropped:

- for a page render that fails (an error, a panic, `ui.Fail`, a page function
  that names no page): the error page renders without them; its own cookies,
  and those a middleware set before the page, are kept;
- for any answer with a 5xx status: a failure sends no half-done change of the
  visitor's state.

Those a kept `fn` of `ui.OncePerRequest` set are not dropped: they belong to a
result no later run computes again, such as a refreshed token
([middleware](middleware.md)). One more exception: the deletion of the session's cookie (`EndSession`) is sent
with any answer, a 5xx or a failed render included, so a sign-out that fails
after `EndSession` still signs out. Delete the session in the application's
store first, then call `EndSession`. A session started in a failed request is
not sent.

A render that redirected keeps them (a preference set on the way out). A flash
(below) is the one cookie not sent with every answer.

The generated route handler puts the request's record in its context before
anything else, before the middleware too; `ui.Page` and `ui.Assets` do the same
when no handler around them did. A site-wide wrapper around `Handler()` runs
before that, so it cannot use these functions; it reads the cookie from
`r.Cookie` itself.

## Sessions

```go
func StartSession(ctx context.Context, maxAge time.Duration) (id string)
func RenewSession(ctx context.Context, maxAge time.Duration) (id string)
func Session(ctx context.Context) (id string)
func EndSession(ctx context.Context)
```

The session's cookie (`session`, or `__Host-session` in the secure form, "Flags"
above) holds a token of 32 random bytes, 43 characters of base64url. The
session's id is the token's SHA-256 in lower-case hexadecimal, 64 characters:
the application stores its data (who signed in, until when) under the id, so a
dump of its table or a log line holds no token that signs anyone in. A session
started over plain HTTP has another id than the same token would have in the
secure form (the digest of `plain:` and the token), so a token read from the
network is no session of a TLS listener (`TestPlainHTTPSessionID`).

- `StartSession(ctx, maxAge)` makes a new token, sets the cookie for `maxAge`
  (0: until the browser closes) and returns the new id. It never keeps a token
  the request carried, so a token planted before a sign-in (session fixation)
  signs no one in. Over a session it stands for another person's sign-in.
- `RenewSession(ctx, maxAge)` does the same for the person of the session the request
  carried, whose page goes on with the new one; it panics when `Session` is `""` (`docs/visitorcheck.md`).
- `Session(ctx)` returns the id of the session started in this request, `""`
  after `EndSession` in it, else the id of the request's cookie, else `""`. A
  cookie that is not a token gives `""`. It does not look the id up: the
  application does, and an id it does not know, or whose expiry passed, is no
  one signed in.
- `EndSession(ctx)` deletes the cookie; `Session` is `""` afterwards in the
  request.
- An answer whose request started a session, or ended one it carried, also
  carries `X-Templstack-Live: reconnect`: the page makes its live connection
  again, so live shards with `ui.Audience` follow the new account
  (`docs/liveshards.md`, "Audiences").

Procedures and shard requests carry the page's cookies, so they see the same
id; a shard rendered again reads its own request's cookie.

### The application's store

`examples/sessions/store.go` keeps sessions in memory: a stand-in, a real
application keeps them in its database. It holds at most 1000 and forgets the
one that ends first when full, so anyone who signs in repeatedly can push other
visitors' sessions out, and a restart signs everyone out.

```go
func signIn(ctx context.Context, name string) {
	old := ui.Session(ctx)
	id := ui.StartSession(ctx, maxAge)
	// ... delete old, store id → {name, now + maxAge}
}

func whoIs(ctx context.Context) string {
	// ... look ui.Session(ctx) up; unknown or expired: ""
}

func signOut(ctx context.Context) {
	// ... delete ui.Session(ctx)
	ui.EndSession(ctx)
}
```

- Rotation: a sign-in starts a new session and deletes the old id; a change of privileges renews
  it (`ui.RenewSession`): copy the data to the new id, and let the old one live a minute longer.
- Expiry: the cookie's `Max-Age` bounds it in the browser; the store holds and checks the real one.
  Nothing renews by itself: call `ui.RenewSession`, and name the visitor, or the other open tabs are
  refused (`docs/visitorcheck.md`). A middleware that renews a session or refreshes an access token may run
  more than once in one request: use `ui.OncePerRequest` (`docs/middlewareruns.md`, "How often a middleware runs").
- Sign-out everywhere: delete every id of the user from the store, then call
  `ui.EndSessions(ids...)`, which ends their live connections (`docs/securityanswers.md`).
- Data that needs no server state (a theme) goes in a plain cookie.

### Pages of a signed-in visitor

A page whose request read the session (`Session`, `StartSession`,
`EndSession`, in the render or in a middleware before it) answers
`Cache-Control: private, no-store`, replacing any `Cache-Control` set before
(a middleware's `public, max-age=600` included), so no shared cache keeps a
page of a session, and no browser keeps a signed-in page in its cache or its
back-forward cache for after a sign-out. A failure answer is `no-store`. Other
pages keep `private, no-cache`, or what the application set. Any other answer whose request read the session,
an endpoint's or a middleware's own, gets `Cache-Control: private, no-store`
when it sets none itself; one that sets its own keeps it.

A page left open acts only for the session it was rendered with (`docs/visitorcheck.md`).
The runtime forgets the pages it fetched ahead when a procedure call or a
shard request is sent and answered, when another tab tells of a sign-in or a
sign-out (`docs/liveshards.md`, Audiences), and when the tab is shown again (`docs/navigation.md`).

### What navigates a tab nobody touched

After a sign-out in one tab the live parts of the others ask again
(`docs/liveshards.md`, Audiences), and a guard answers with a redirect to the
login. What another tab's session change makes a tab ask never navigates it:
content and `Failed()` stay until the visitor acts. Not followed:

- an ask of a live shard or resource that only that news caused, and the
  restart of a `ui.Restart` stream whose live connection the news ended, also
  when something before the framework answers the new one (below 500);
- a part's first frame, moved or not, before the first ping of the connection
  made for the news, and all that opening one refused before the news asks;
- what follows from those: a part asked again because such an ask failed, and
  a connection made again because such an answer changed the session or another
  replica refused such an attach or the live names of such content;
- what is asked for while such an answer is put in place: a deferred or lazy
  shard or a resource in its content, and what an `Effect` its values run
  calls, starts or refreshes, or the shard whose argument it sets.

Everything else a tab asks is followed, also in a tab nobody touches:

- a part's own poll (`ui.Every`) or planned restart, and any other frame the
  server sends for the part (`ui.Invalidate`);
- any other ask or attach after a lost live connection (also lost after the
  news), the server's own reconnect or this tab's own session change: so a
  server restart or a same-process sign-out can still lead a tab to the login;
- what a later trigger or later code asks, which cannot be attributed:
  `on.Visible`, an interval, a timer, an `Effect` after its first `await`;
- the page itself, fetched again for `cx.RefreshPage` or a guard's `ui.SessionGone(w, true)`.

### Guards belong in middleware

A guard written in a layout (`ui.Redirect`, `ui.Fail`) covers the pages it
wraps, not the procedures, shards, resources, forms or endpoints of the
directory, which are reached without the page. A middleware
(`//templstack:middleware`, `docs/middleware.md`) covers all of them, and reads
the session from the request's context:

```go
//templstack:middleware
func RequireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := account.SignedIn(r.Context())
		if name == "" {
			http.Redirect(w, r, account.SignInLink(account.ReturnTo(r)), http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, name)))
	})
}

// ReturnTo returns the page to come back to: the address of a GET or HEAD
// request, the path alone of any other (a form's post).
func ReturnTo(r *http.Request) string {
	if r.Method == http.MethodGet || r.Method == http.MethodHead {
		return r.URL.RequestURI()
	}
	return r.URL.EscapedPath()
}

// SignInLink returns the sign-in page with back, the page to return to, in
// ?next=, or without next when it does not fit a redirect destination.
func SignInLink(back string) string {
	if link := "/signin?next=" + url.QueryEscape(back); ui.LocalPath(link) {
		return link
	}
	return "/signin"
}
```

A form's post reaches the guard too (pages accept them, `docs/forms.md`):
its query names the form (`_form`), so `next` takes its path alone, never
`r.URL.RequestURI()`, or the visitor would come back to an address that
names a form. The framework leaves `next` as you build it: it cannot tell
which of a destination's parameters are the application's own.

Its redirect reaches every kind of request in the form that request needs, with
the cookies the middleware set (`docs/server.md`).

The page to return to comes from the request, and an ordinary address can be
too long to carry: a `Query` signal holds up to 1024 bytes, a search term in
another script is about three times that in the address, and escaping it
again for `?next=` adds as much, past the 4096 bytes a redirect destination may
hold. Check the link with `ui.LocalPath` and leave `next` out when it does not
fit: the visitor signs in and lands on the default page, never a refusal. A
destination over the limit that reaches the framework anyway is answered 414,
not logged (`docs/serveranswers.md`); a form posted from a page whose address is
longer than 4096 bytes is answered 414 the same way, before its function
runs (`docs/forms.md`).

### GET changes nothing

A page is requested by more than the visitor's click: a page fetched ahead
(on hover, keyboard focus or touch, and with `visible` merely on screen,
`docs/navigation.md`) renders on the server, and any site can link to
it (`SameSite=Lax` sends the cookies with a top-level `GET` from another site).
A `GET` page must never change state: no sign-out page, no "delete" link. A
sign-out page would sign the visitor out on a hover or from another site's
link, and its redirect would not clear the pages the runtime fetched before.
Sign-in and sign-out are procedure calls or form submissions (`POST`, behind
the cross-site checks), which also clear the fetched pages. A cookie set on
`GET` is for harmless things only (a preference).

## Flash messages

```go
func Flash(ctx context.Context, kind, text string)
func Flashed(ctx context.Context) (kind, text string)
```

A flash is one short message for the visitor, such as "Saved" after a form
succeeds. `ui.Flash` is the one call for it, with or without JavaScript: the
answer the request gets delivers it.

```go
var save = ui.NewForm("items.save", func(cx *ui.Cx, in ItemInput) error {
	// ... store the item
	ui.Flash(cx, "success", "Saved")
	cx.Redirect("/items")
	return nil
})
```

```templ
templ Layout() {
	{{ kind, text := ui.Flashed(ctx) }}
	if text != "" {
		<p class={ "flash flash-" + kind } role="status">{ text }</p>
	}
	{ children... }
}
```

The visitor sees it on the page the answer shows (the redirect's
destination) until the next navigation in place, which removes it, a change
of URL state alone and back and forward too, as a fresh load of any address
shows none: the page whose render got a flash says so, and the runtime
fetches every navigation from it and replaces what showed the flash
(`docs/layouts.md`, Layout content read once). A destination the runtime
cannot show in place (a `csr=false` page, or one of another head digest:
`docs/navigation.md`) does not consume it on the runtime's fetch: that fetch
is answered "load as a document", and the document load shows the flash.
That answer drops every cookie the render set outside a `ui.OncePerRequest`
function, a session `ui.StartSession` started included, since the document
load renders the page again: start a session in a procedure or a form's
function, never in a render.

How each answer delivers it, by the first rule that applies:

| Answer | The flash |
| --- | --- |
| a 5xx, or a page render that failed | not sent; a flash the request carried stays for the next render |
| a redirect: a 303 (or another 3xx but 304), or the runtime's 204 with `X-Templstack-Redirect` | the cookie `flash` (`__Host-flash` in the secure form), 60 seconds; the destination's render reads it with `Flashed` |
| a procedure's result, or a form's stay or 422 in place (status 2xx or 422) | the header `X-Templstack-Flash`, no cookie; the runtime dispatches `templstack:flash` on the document, `detail: { kind, text }` |
| a render that called `Flashed` and got it (a form's 422 page without JavaScript) | shown there, nothing more |
| anything else (a page that set it and did not show it, a chosen failure status, an endpoint's own answer) | the cookie, for the next render |

A template shows it without a script, with `on.Flash` (`docs/triggers.md`,
Flash and failure handlers; a toast stack: `examples/toasts`):

```templ
{{ toast := State(ctx, on.FlashMessage{}) }}
<p class="toast" role="status" hidden?={ toast.Get().Text == "" } { Attr("data-kind", toast.Get().Kind)... }
	{ on.Flash(func(f on.FlashMessage) { toast.Set(f) })... }>{ toast.Get().Text }</p>
```

To let a message go after a time its kind chooses, keep a countdown with
each message and count it down with one `on.Interval`, as `examples/toasts`
does; `ui.After` suits one message at a time from one call site, since two
call sites (one per kind) do not replace each other's timer. `on.Flash` may
also buzz with `ui.Vibrate` (`docs/browsercalls.md`).

Do not keep such an element whole with `Keep()` across navigations: nothing
inside a whole kept element is bound, so its handler never runs. Keep it by
a list of names (`Keep("class")`) or let each page render it.

A page's own script can listen to the event too:

```js
document.addEventListener("templstack:flash", (e) => {
  const { kind, text } = e.detail;
  // ... show text in a toast, styled by kind
});
```

- `kind` is 1 to 32 bytes of `a` to `z`, `0` to `9` and `-` (a class name, a
  case of a switch); `text` is 1 to 1024 bytes of UTF-8. Anything else panics
  naming `ui.Flash`, without the text (it may hold the visitor's data): in a
  form's function or a procedure a logged 500. Bound a text that comes from a
  visitor before the call (`docs/securityforms.md`, "Cookies and sessions").
- One flash per request: the last call wins.
- Set the flash after the last point where the function can fail: a flash
  set before `cx.Fail(403)` goes to the visitor's next render (the table
  above) and reads there as if the function had succeeded.
- `Flashed` returns the flash set earlier in the request, else the one the
  request's cookie carried, else `""` and `""`. Its first call in a request
  decides, and every later call returns the same, so a layout and its page
  agree; a flash set after that first call is not shown by this render and
  goes to the next one by cookie (or with the redirect the render ends in).
  Set the flash in a form's function or a procedure, before any render.
- When the request carried the cookie and `Flashed` was called, the answer
  deletes it, unless it is a redirect (the flash goes on to the destination),
  a 5xx, or the page's render failed: then the next render shows it.
- The cookie holds the encoded flash, its expiry (the unix second its 60
  seconds end) and a tag, HMAC-SHA256 of the cookie's name and the rest
  under the flash's key, each after `|`, as in
  `success%3ASaved|1797347825|` and 43 characters of base64url. A cookie
  whose tag is missing or wrong (another program on the same host name
  planted it: cookies ignore the port), whose expiry has passed, that does
  not decode, or whose kind or text breaks the rules above, reads as none
  and is deleted.
- The flash's key is a random one the process makes at start, unless the
  program called `ui.Secret`: then it is HMAC-SHA256 under the secret of
  `templstack flash cookie`, the same in every process with the same
  secret, and never the secret itself.
- While a flash waits in its cookie, no page is fetched ahead: a prefetch
  (`docs/navigation.md`) whose cookie holds a flash gets `204 No Content`
  with `Cache-Control: no-store`, the page not rendered and the cookie left
  alone, and the runtime drops it. The page's middleware has run by then: a
  cookie it set goes out with the `204` (`docs/middlewareruns.md`). The click fetches the page, which shows
  the flash once; a page never clicked takes nothing. A flash that no page
  reads keeps pages from being fetched ahead until its cookie ends, 60
  seconds after it was set. A cookie that holds no flash, whose tag is
  wrong, or whose expiry has passed, does not count.
- The runtime checks the header's kind and text by the same rules; a value
  that breaks them is reported in the console and fires no event.
- A page whose render got a flash answers `Cache-Control: private, no-store`,
  replacing any `Cache-Control` set before, as a page of a session does. A
  call that found none leaves `Cache-Control` as it was, so a layout that
  calls `Flashed` on every page keeps them cacheable.
- `ui.Flash` panics in a stream and in a shard rendered on the runtime's
  request: a shard renders again whenever its data changes, so its flash
  would repeat, and a stream's answer is under way. A shard rendered as part
  of a page is the page's render.
- With a stay in place (`cx.Stay`, `docs/forms.md`) the flash comes after
  the shards were asked for and before the events of `cx.Emit`.

Where a flash does not reach:

- Outside development mode a page over plain `http` gets no cookie (it is
  `Secure`): a flash after a redirect, or for the next render, is lost on
  such a listener. Behind `ui.PlainHTTP` the cookie is not `Secure` and the
  flash arrives. The event of a procedure's result or a form in place needs
  no cookie and arrives.
- A page behind a shared cache never reaches the server, so its flash is
  neither shown nor deleted until a page that reaches it.
- A flash cookie that no render reads within 60 seconds is gone: one set
  before a redirect whose destination does not call `Flashed` does not
  appear minutes later.
- Without `ui.Secret` the key is the process's: a flash cookie written by
  one process is not shown by another. Several instances behind a load
  balancer lose a flash across a redirect that lands on another instance,
  unless the balancer keeps a visitor on one, and a restart within the 60
  seconds loses it too. Instances with different secrets lose it the same
  way. The trees of one program share the key, and the header of an answer
  in place needs none.
- With `ui.Secret` a flash reaches further: give each program and each
  environment its own secret: a flash sealed by one opens in every program
  that has it.
- Two tabs share the cookie: a page loaded in the other tab within 60 seconds
  can show it.
- The back button may show an earlier page, flash included, from the
  browser's back-forward cache.

### Several instances

A program that runs as several replicas sets one secret, the same in every
replica, before it serves:

```go
key, err := base64.StdEncoding.DecodeString(os.Getenv("APP_SECRET"))
if err != nil {
	log.Fatal(err)
}
if err := ui.Secret(key); err != nil { // at least 32 bytes
	log.Fatal(err)
}
```

Make it with `openssl rand -base64 32` and decode it as above, or take 32
random bytes from a secret store. Length is all Secret checks: a passphrase
can be guessed from one flash cookie, so use random bytes. Keep it out of
the repository and out of logs. The framework reads no environment
variable or file for it. A flash sealed by one replica then opens in any
other, and after a restart. Give each program and each environment its own
secret: a flash sealed by one opens in every program that has it.
Replacing the secret loses the flashes sealed in the last 60 seconds;
there is no rotation with several keys. Whoever learns the secret can
forge a flash cookie's text, which templ escapes where the page shows it,
and only for a visitor whose cookies they can already set. Nothing else is
sealed with it today but the references of direct uploads, under keys of
their own derived from it (`docs/directuploads.md`): with each process's
random secret, an upload begun on one replica cannot be completed or
submitted on another.

## Security

The security rules for cookies and sessions; all other rules are in
`docs/security.md`.

- Flags are not options: `Path=/`, `HttpOnly`, `SameSite=Lax`, no `Domain`.
  The secure form ("Flags") adds `Secure` and the `__Host-` prefix, so no
  subdomain and no plain `http` page plants or overwrites a cookie. A cookie
  of one form is never read as the other. `SameSite=Lax` keeps cookies off
  cross-site posts; the request checks of `docs/security.md` refuse those
  anyway.
- The flash's cookie is sealed with a key of the process, or one derived
  from `ui.Secret` ("Flash messages"), so another service on the same host
  name cannot forge a message: a value the program did not write is not
  shown. A value the program wrote is accepted for the flash's life of 60
  seconds only; within that minute a neighbouring service that obtains a fresh flash from the
  application (any message it made the application show, also one with text
  it chose) can still plant it in another visitor's browser. Give each listener its own
  host name. Other cookies an application sets with `ui.SetCookie` are not
  authenticated: a value read with `ui.Cookie` is the visitor's, and
  anyone's who shares the host name.
- The session's cookie holds 256 random bits; the application stores the
  token's SHA-256, never the token. `ui.StartSession` always makes a new token
  (no fixation); `ui.Session` refuses a cookie that is not a token and never
  vouches for an id: the application's store does.
- Cookies set during a page render that fails, or on any 5xx answer, are not
  sent, but for the deletion of the session's cookie, which a failed sign-out
  still sends, and those a kept `fn` of `ui.OncePerRequest` set: never one a
  failed handler set outside it. A page whose request read the session answers `Cache-Control: private,
  no-store`, whatever `Cache-Control` was set before, so no cache keeps a
  signed-in page. Any other answer whose request read the session (an
  endpoint's JSON, a middleware's own refusal) gets `private, no-store` when
  it sets no `Cache-Control` itself, so a CDN that caches by default does not
  keep it.
- A guard in a layout covers pages only; a middleware covers the directory's
  pages, endpoints, procedures, streams, shards, resources and forms, and
  reads the session. It admits a visitor, not an argument: each function
  still checks that this visitor may read or change what its arguments name.
- A `GET` page must never change state (sign out, delete, set anything but a
  harmless preference): a page fetched ahead runs on hover, keyboard focus or
  touch, and with `visible` without any intent, and any site can
  link to a page and get the visitor's cookies sent with a top-level `GET`
  (`SameSite=Lax`). Changes go through procedures or forms, behind the
  cross-site checks.

## Not there

A sealed cookie carrying data, sliding expiry, a session store, more than one
flash per request, rate limiting of sign-in.
