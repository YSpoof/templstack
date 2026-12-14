# Security

For an application author: what the framework does, and what stays your job.
The files that prove each statement are named in brackets.

## What reaches the browser

Everything a reactive part needs is written into the page, so the visitor can
read it: the value of every signal, derived value and form a binding captures
(once per page or shard answer, in its signal table), the values of captured
variables, the JavaScript of every reactive expression, and the names of the
procedures a handler calls. The expression code of a route tree is one
file, `/_templstack/exprs.js` of its handler (a program without route trees
serves one for the whole program), which anyone can fetch, as that handler's
`/_templstack/pages.js` too: it lists every page pattern of the tree, also of
pages behind authentication, and `!` entries for endpoints a page pattern
covers. [`internal/render/payload.go`, `table.go`, `ui/assets.go`]

Your job: put nothing in page state that the visitor must not see; a signal
that holds a secret is a leak, even when no template shows it. Keep a value only
the server needs in a plain Go variable.

A reactive expression that reads `u.Name` of a struct of plain values sends
the whole struct, every field. Only a struct that cannot be captured as a
whole (an options struct holding a form) has the field it reads sent alone,
its other fields, unexported and tagged ones included, left out ("Field
paths" in `docs/expressions.md`). [`internal/transpile/path.go`]

## Procedures

A procedure is an endpoint, `POST /_templstack/call/NAME`, that anyone who can load
the page can call, with any arguments. The framework checks the request before
your function runs [`ui/endpoint.go`, `ui/call.go`; `docs/server.md` has the
details]:

- the header `X-Templstack-Request: 1` must be there, and the body must be
  `application/json` (a cross-site form cannot set either);
- `Sec-Fetch-Site`, when the browser sends it, must be `same-origin` or
  `none`; without it, `Origin` is compared with `Host` (the standard library's
  cross-origin protection);
- the body is at most 1 MiB;
- the arguments are decoded strictly to the declared types: the right count,
  `int` as a canonical 64-bit integer string, no `null`, no unknown or missing
  struct field. Otherwise the answer is 400 and the function does not run
  [`internal/render/values.go`].

A failure answers with a status and little detail: 403, 413, 415, 400 (with a
note on what did not decode, quoting at most 40 characters of what the client
sent), and 500 when the function panics. The stack of a failed page, procedure
or shard is logged as function and file:line, without argument values; the
panic's own message is logged as it is, so put no secrets into panic messages
[`ui/call_test.go`: `TestCallPanic`, `TestCallLogHoldsNoArguments`].

Behind a reverse proxy that rewrites `Host`, pass on the browser's `Host` or
call `ui.TrustOrigin(origin string) error` with the origin the browser sees,
and check its error: a malformed origin admits nothing.

```go
if err := ui.TrustOrigin("https://example.com"); err != nil {
	log.Fatal(err)
}
```

It does not admit a call the browser marks as cross-site. [`ui/endpoint.go`]

The runtime sends calls, shard requests and the development reload stream to
the origin its own script was loaded from; a `<base>` element in the page,
even one from user data, does not redirect them, and a call or shard request
that would leave the page's origin fails instead of being sent
[`browser/procedure.js`: `serverUrl`, `post`]. A content security policy may add
`base-uri 'self'` as well.

Your job: a decoded argument has the right type, nothing more. Check its meaning
(length, range, whether this visitor may do this), as `greet` in `examples/procedures/greet.go`
does. There is no authentication. Everything a procedure returns goes to the
visitor. State kept in memory must be bounded, since anyone can call: the
session store of `examples/sessions` keeps at most 1000 sessions
[`examples/sessions/store.go`]. Shards are the same: every render again takes
its arguments and signal values from the browser (`docs/shards.md`).

Authentication in a page function or a layout does not cover procedures and
shards: they are reached directly at `/_templstack/call/NAME` and
`/_templstack/shard/NAME`, without the page, its layouts or the routes.
Middleware does: put the check in `//templstack:middleware` of the directory
(see "Middleware" below), and a procedure or shard created by code of that
directory's package is served behind it. One created outside every tree
package is served by no handler in a program with route trees (404; attach its
package, `docs/trees.md`), and is public in a program without trees; check the visitor inside its function, from cookies or headers
(`cx.Request()` in a procedure, `ui.Request(ctx)` in a shard's component; the
path there is the shard's, not the page's).

## Middleware

`//templstack:middleware` (`docs/routing.md`) covers, for its directory and
those below: pages with their layouts and error pages, endpoints (inside their
cross-origin protection), paths that name no page (as the error page picks
them), and procedures and shards created by code of the directory's package
or of any package below it [`ui/middleware.go`]. A package without a chain of
its own is behind the chain of the nearest registered package above it by
import path, decided at run time: one the generator did not see (its only file
is for another system or behind a build tag, its directory is one the walk
skips, a nested module) is behind its directory's guard all the same
[`ui/middlewareunseen_test.go`]. It does not cover the clean-path redirect, the browser
files, `OPTIONS *`, or the mux's 405 on a page URL. Where the framework cannot
tell, it fails closed:

- the chain runs inside the call and shard endpoints, and in a program with
  route trees a second mount of `ui.Assets()` serves no name at all
  (`TestEntriesOutsideHandler`);
- a procedure or shard whose creating code belongs to packages of two
  different chains panics at start-up, and is refused (500) if the panic was
  recovered;
- a page places a guarded shard only when the shard's middleware ran for its
  request; otherwise the render fails (500, logged);
- a redirect of the middleware to a runtime fetch passes the destination rule
  of redirects, or is a 500, logged;
- a middleware that hands on a request whose context does not derive from the
  one it got gives the request 500 (a page, an endpoint, a call or a shard
  request), logged; one that hands it on twice (a retry) runs the page,
  endpoint or procedure once, and the second hand-on answers 500, logged.

Attribution trusts the function names the runtime reports. The handler of
every tree panics at start when `ui`'s or the root package's functions do not
carry their import paths, as in a build that rewrites names; a rewrite of some
packages below the root only is not detected, so do not obfuscate names
[`ui/attribution_test.go`, `TestAttributionProvenForEveryTree`].

Procedures and shards belong where they are created: create them at package
level in the guarded package, or attach the package that creates them
(`//templstack:attach`). One declared in a package no tree attaches, or created
outside package initialization, belongs to no tree and no tree's handler
serves it (next section).

Risks: a middleware that decides by the path sees `/_templstack/call/NAME` or
`/_templstack/shard/NAME` for a call or shard request, with `r.PathValue`
empty: decide by the visitor's identity, and check access to a resource in the
procedure from its arguments. A middleware that reads the body consumes the
call's arguments. `pages.js` lists the URL patterns of guarded pages and
`exprs.js` holds the JavaScript of their expressions: code and patterns, not
data, and both are public. Every string constant inside the event handlers
and expressions of a guarded page (a message, an internal path, a flag name)
is in `exprs.js` and reaches every visitor, signed in or not: nothing secret
belongs in template code. That holds for a package function an expression
calls (`docs/functions.md`, "Package functions"), though it stands in a
`.go` file: its whole body is translated into `exprs.js`, with every
constant of the package it reads. A middleware that panics runs outside the page's recovery: `net/http`
aborts the connection, as for a wrapper around `Handler()`. Middleware compare
as functions when two chains are matched: the generated handler passes the
declared functions of the directive.

A procedure's call policy (`ui.Drop`, `ui.Latest`, `ui.Queue`) is applied by
the runtime in one page; the server serves every call it receives. Another
tab, a reload or a script calls as often as it likes, and a call the browser
replaced may still run on the server. A procedure whose effect must not
happen twice, such as a payment, enforces that itself: an idempotency key
sent as an argument, a database constraint, a check of the current state
[`ui/policy.go`, `ui/policy_test.go`: `TestPolicyNotEnforcedByTheServer`].

## Route trees and listeners

A program may serve several route trees, each `Handler()` on its own listener
(`examples/listeners`). Each handler serves only its own tree [`ui/tree.go`,
`ui/treeserve.go`]: another tree's name answers, byte for byte, as a name that
does not exist; a page that places another tree's shard, form or component
fails to render; a declaration outside every tree is served by no handler,
with a warning at the first request. What a handler serves, and each mistake
with its test: `docs/trees.md`. Plain HTTP and host names: `docs/listeners.md`.

Your job:

- Wrap every handler served over plain HTTP with `ui.Hosts(h, "host:port")`
  [`ui/hosts.go`], a listener on a loopback address too: a page of another
  site under a name that resolves to the listener's address (DNS rebinding)
  is same-origin to that name, so the cross-origin protection lets it call.
  Without the wrapper the framework only warns, once.
- Give each listener its own host name: cookies ignore the port, so every
  listener of one host name receives and may overwrite the others' cookies,
  sessions and flash.
- Run where the executable can be read: the build value is one for every
  handler, and without the executable's digest a visitor of one tree could
  confirm a guess of another tree's page list or expressions.

## Streams

A stream request passes every check of a procedure call, through the same
function [`ui/endpointcall.go`]. Limits: 5 minutes, 10000 values, 1 MiB per
frame by default (`ui.StreamLimits` changes them; `ui.NoLimit` lifts the
first two, never the frame's), and the browser refuses a longer frame before
buffering it (`streamLimits` in `browser/testdata/procedures.json`). A
failure says `["fail"]` and nothing more. `send` fails once the client goes
away or stops reading, so a function that checks it stops working for nobody.
Each stream holds a connection and a goroutine while open: keep `Duration` as
short as the use allows, `NoLimit` for what must stay. The bound is per stream: the
framework does not limit how many streams one visitor opens at once, and
anyone who can load the page can open many. Authorize in the function (who
may read this stream, how often), rate-limit in the middleware of its
directory, and cap connections per client at the server or the proxy.

## Events a procedure emits

`cx.Emit` makes the browser dispatch an event on the window. What an answer
can do with that is narrow [`ui/emit.go`, `browser/appEvents.js`]:

- The name holds `-`, `:` or `.`, which no event of a browser specification
  does, and does not start with `templstack:`, the prefix of the framework's
  own events: an answer cannot forge a `click`, a `submit`, a
  `DOMContentLoaded` or the runtime's `templstack:navigate`, in any case.
  Events of other libraries are not covered: a name such as `sl-change` is
  allowed. The browser checks the rule again, from the shared table
  `browser/testdata/procedures.json`.
- The event is a `CustomEvent` that does not bubble, dispatched on the
  window, with `isTrusted` false. It reaches the handlers bound to that name
  with `on.Window(on.Event(...))` and the page's own scripts.
- The detail is one text of at most 256 bytes; at most 8 events per answer,
  4096 bytes of header. A detail that is not a text, from any source, reads
  as the empty string in a handler. Shown through a binding, the text is
  escaped like any text; no form of the framework inserts it as markup.
- A header the browser refuses dispatches nothing and is reported once in
  the console; the call's result is still delivered.

The detail goes to every listener of the name on the page: put nothing in it
that the visitor may not see, as for any result.

## Endpoints

A route endpoint (`docs/routing.md`) answering a method other than GET, HEAD or
OPTIONS has the cross-origin check of procedures: a request a browser marks as
cross-site, or whose `Origin` differs from its `Host`, gets 403 unless
`ui.TrustOrigin` admitted its origin. Unlike a procedure or a shard, an endpoint
accepts a trusted origin's cross-site request: that is how another site of
yours calls it. A client that is not a browser passes. `//templstack:handler POST open` turns it
off. No other check of procedures applies [`ui/route.go`]. GET, HEAD and OPTIONS
reach handlers from any site: an endpoint must not change state on a safe
method, and lists its methods in the directive rather than switching on the
method inside. One that upgrades a GET (WebSocket, event stream) must check
`Origin` itself. Your job: authentication (the check is no login), validation of
parameters and body, a size limit (`http.MaxBytesReader`), and the removal of
the temporary files of a multipart body it parses (`docs/routing.md`, Endpoints). An `open` endpoint takes forged
requests from any site: use a secret or token, not a cookie.

## The marker token

The server tells the browser what to bind with markers in the HTML: comments
(`<!--ts$ ...-->`) and attributes (`data-ts-...`). User HTML that passed a
sanitizer may keep comments and `data-*` attributes. Without a check, such
markup could look like a marker and bind an expression, run a handler or call a
procedure with arguments the attacker chose.

So every render makes one unpredictable token (26 random base32 characters),
announced on the framework's script element (`data-templstack-token`) and
carried by every marker and the signal table (`<!--ts= TOKEN ...-->`; of two
tables with it the last counts). The runtime reads the token from the script
elements whose `src` resolves to its own URL (the query is ignored), and
ignores every marker and table without it, forged end comments included. It
fails closed: when those elements announce different tokens, or none, nothing
is bound. A page reached in place has its own token. The token is not logged.
[`internal/render/token.go`, `ui/render.go`, `browser/bind.js`, `browser/signalTable.js`]

Your job:
- never write the token where a visitor's content can read it, and never serve
  one render to several visitors from a cache: they would share its token. Pages
  carry `Cache-Control: private, no-cache` unless the application sets its own;
- never let visitors supply `script` elements or their attributes;
- keep sanitizing user HTML: the token stops forged markers, not scripts or other markup.

A page that announces no token binds nothing: the browser no longer reads the
older marker form without a token [`browser/bind.js`: `markerBody`].

## Reactive class names and style values

A reactive value comes from data, so the rules are strict, and the same on
server and browser [`internal/render/css.go`, `rx/ref/toggle.go`,
`browser/bind.js`]:

- a class name is printable ASCII (`!` to `~`) without `"`, `'`, the backtick,
  `\` and `<`, so Tailwind's names such as `[&>p]:mt-2` pass; names are
  constants of the template, written with attribute escaping and applied with
  `classList`, never in a selector;
- a style property name is lower case, with `--` for a custom property;
- a style value is empty, or letters, digits, space and `. % # + _ -`, at most
  200 bytes: no parentheses (no `url(...)`), quotes, semicolons or slashes.

A value that breaks a rule is not written; the server logs the property name,
never the value, once per property and reference. Written constants (the static
part) are checked when you generate. No script can be reached through a style
value. Your job: a simple value can still harm. `0 0 0 9999px red` is valid, so
data a visitor influences, bound to `box-shadow`, `outline`, `border` or a
custom property your stylesheet uses there, can cover the page. Bind such
properties only to values you choose.

## Stylesheets and downloads

Nothing is downloaded unless an application opted in: the Tailwind CSS
compiler only for a route tree with `styles/app.css`, daisyUI only through
`templstack daisyui`. Every download is checked against a SHA-256 compiled
into `templstack` before it is used or written; a file that fails is removed.
An installed compiler named by `TEMPLSTACK_TAILWIND` must match a pinned sum
or the one in `TEMPLSTACK_TAILWIND_SHA256`. The compiler is hashed before
every build; its cache directories are created `0700`, and refused when other
users can write them. It is hashed, then run by path: a process of your own
user could swap it in between. The built stylesheet is served
from your own origin with `X-Content-Type-Options: nosniff`, so `style-src
'self'` covers it; `rx.Style` and daisyUI's `radial-progress` and `countdown`
write `style` attributes, which need `style-src-attr 'unsafe-inline'`.
Building the stylesheet runs the project's own plugin code (`@plugin` in
`styles/app.css` runs JavaScript inside the compiler with your privileges), so
treat `templstack generate` on an untrusted clone like `go generate`.
[`internal/styles/`, `ui/styles.go`, `docs/styles.md`]

## Text, attributes and raw HTML

templ escapes text and attribute values by context; `{ expr }`, `@Text` and
`Attr` go through it. A reactive URL attribute (every attribute templ treats as
holding one URL: `href`, `src`, `action`, `formaction`, `poster`, `ping`, `cite`,
`data`, `background`, `manifest` and the rest of its list, and any name
containing `src`, `uri` or `url`; case and a `data-` or namespace prefix are
ignored [`internal/render/url.go`: `URLAttr`]) whose value is not
relative and not `http`, `https`, `mailto` or `tel` is written as `#` by the
server, and templ then checks that text by its own rules (it writes what it
refuses as `about:invalid#TemplFailedSanitizationURL`). The browser writes `#`
on an update; on the first run it keeps what the server rendered. A reactive
`srcset` or `imagesrcset` is refused: `Attr` panics on the server and the
browser skips the binding.
Reactive attributes named `srcdoc`, `on...` or `data-ts-...` are refused, and
so is a reactive address of code or of an embedded document (`src` on `script`,
`iframe`, `embed`; `href` on `link`, `base` and `script`; `xlink:href` on
`script`; `data` on `object`), since the URL rule checks the scheme only. The
generator refuses them where the element is known; the browser refuses them on
update (for `script`, SVG's) and keeps the value the server rendered.
[`rx/ref/forms.go`, `internal/render/url.go`, `internal/templgen/check.go`, `browser/bind.js`]

Your job: `templ.Raw(...)` and `templ.SafeURL(...)` switch the protection off
for that value. Use them only for text you wrote or sanitized yourself.

## Snapshots

A snapshot (`Snapshot`, `docs/reactivity.md`) stores its value in the tab's
session storage until the tab closes, readable by any script of the origin and
by anyone at the computer: never a password, a token or a secret. A restored
value is input like any other: the record is decoded strictly (build, URL,
declared types, the codec's limits) and a part that does not fit is ignored,
but what a procedure or a shard does with the value is checked on the server.

Snapshots belong to one visitor. Every page carries on the framework's script
element `data-templstack-visitor`, a tag of its visitor: the first 16
hexadecimal digits of the SHA-256 of a fixed prefix and the session's id
(itself the SHA-256 of the session's token), absent without a session. It is
not a secret and neither the token nor the id can be derived from it; it
changes with `StartSession` and `EndSession`. Each record carries the tag of
the page that stored it and is restored only into a page of the same tag; a
page of another tag, shown in place or loaded as a document, drops every
record at once, so a draft typed before a sign-out never reaches the next
visitor of the tab. The tag does not mark the session read: a page answers
`Cache-Control: private, no-cache` as before. A page a shared cache may keep
(a `Cache-Control` the application set before the page's handler, holding
neither `private` nor `no-store`) carries the unknown tag `?` whatever the
session: no visitor's tag is served to others, and on that page the runtime
stores and restores nothing and keeps the records. A `Cache-Control` changed
after the render (a wrapper that rewrites the header as it is written) is not
seen: set it before the page's handler, and never render with a session
cookie a page a shared cache may keep.

An application that keeps its sessions by a cookie of its own gets no tag from
the framework: its visitors share one. Call `ui.SnapshotVisitor(ctx, id)` in
its middleware with the session's id (only a digest reaches the page), or keep
no per-visitor text in a `Snapshot`. The digest is unsalted and readable by
every script of the page, so the id must be bound to the session and not
guessable: a random session id that changes at each sign-in, never a user id
or an email, which a table of digests reverses.

```go
id := sessionIDFromMyCookie(r) // random, new at each sign-in
ui.SnapshotVisitor(r.Context(), id)
```

In development mode a page that declares a `Snapshot` for a request with
cookies but no session of `ui.StartSession` and no call of
`ui.SnapshotVisitor` is reported once in the log, naming `ui.SnapshotVisitor`.

The tag follows the session's cookie, not the application's store: a session
ended only in the store (it expired, "sign out everywhere") leaves the cookie
and so the tag as they were. A guard that finds the session's id unknown calls
`ui.EndSession(ctx)`, which deletes the cookie and changes the tag, or
`ui.SnapshotVisitor(ctx, "")` for a cookie of the application's own.

Never bind a password field to a snapshot: the generator does not refuse it,
and the value would sit in the tab's storage.

A restored value is set as any change: an effect that saves a draft
(autosave) sends it again after a restore, under the account of the page it
was restored into, which the tag makes the same visitor's.

## URL state

A value of `Query` (`docs/reactivity.md`) is visitor input reflected from the
address: anyone can craft a link that sets it. The rules of any signal apply
where it is shown (text is escaped, attributes and URLs are checked as for
every binding); the server reads at most 1024 bytes and only the type's text
form, anything else gives the initial value. Never use it for authorization:
check on the server whatever a procedure or a shard does with it.

A link in user content on the page (`?id=other`) moves the address to another
URL state without a fetch, while what the server rendered for the first value
stays on screen beside the new value. Render what depends on URL state through
shards (which take the signal and check access on the server for each value)
or bindings, never as structure the server rendered once.

## Path parameters

Path parameters of type `string` and `[]string` never hold `/`, `\` or NUL, nor
equal `.` or `..`, so a value cannot be used as a path. Typed parameters get
the decoded value as it is (`.` and `..` excepted): their `UnmarshalText` must
refuse what it cannot take. [`internal/routes/emit.go`]

A typed link panics on a value its page refuses, so a stored path value a user
chose (a slug `docs`, `_templstack`, `..`) would make every page that links to
it fail: check such values with the link's `OK` companion when they are stored
(`docs/routing.md`). [`internal/routes/emit_links.go`]

## Pages of this application

The runtime follows a link in place only when the fetched response carries
`X-Templstack-Page` with the build named on its own script element
(`data-templstack-build`). Why: a same-origin HTML response from another handler,
such as an uploaded file that copies a page's head, must never be bound as a
page of the application. Your job: never set `X-Templstack-Page` on a response of
your own. [`ui/build.go`, `ui/render.go`, `browser/navigatePage.js`,
`browser/bind.js`]

## Messages and storage events

`on.Window(on.Message(h))` runs for every `postMessage` sent to the window, from
any origin, including another site that embeds your page or opened it. The
runtime does not check the sender, and the `Event` a handler receives has no
way to: it gives `Value()`, `Checked()`, `Key()`, `Detail()` and `PreventDefault()`, and
for a handler on the window the first two are empty and false. The handler cannot read the
origin, the source or the data of the message. The same holds for
`on.Window(on.Storage(h))`: it cannot tell what changed or who changed it.
Your job: such a handler must never grant anything or trust the message. Use
it only as a signal to do something harmless, such as setting a signal to
refresh a shard, and have the server decide what is allowed.
[`rx/event.go`, `browser/bind.js`: `eventView`, `docs/reactivity.md`]

## Development mode

`templstack dev` starts the application with `TEMPLSTACK_DEV=1`. Then the
application serves an event stream, `/_templstack/dev/events`, that names the
running build, and the script element carries `data-templstack-dev`. The stream
answers 403 to a request the browser marks cross-site and to one whose `Origin`
names another host and port than `Host`, and, without `TEMPLSTACK_DEV`, 404. In
development mode, the generated route handler answers 403 for every path
(endpoints and the browser files included), and so do `ui.Assets()` and
`ui.Page` mounted on their own, for a `Host` (port ignored) that is not an IP
address, `localhost`, a name ending in `.localhost` or a name in
`TEMPLSTACK_DEV_HOSTS`: a page of another site under a rebound name reads
neither an endpoint's answer nor `exprs.js`. A handler mounted beside the
generated one is the application's to check. Never set
`TEMPLSTACK_DEV` in production: it opens the stream. [`ui/dev.go`,
`docs/dev.md`]

## What is not there

- A page-specific policy: a page that sets its own policy in a `meta` element
  of its head is never swapped into another page's document. A policy sent as a
  response header is yours to send on every page alike, since an in-place
  navigation keeps the document and its headers; put `data-templstack-reload` on
  links to a page that needs its own response headers (`docs/navigation.md`).
  The values of the `Content-Security-Policy` and `X-Frame-Options` response
  headers, nonce sources removed, are part of the head digest, so a page with
  another policy loads as a document [`ui/head.go`: `responsePolicy`].
- No CSRF token beyond the request checks above, no session store or user
  accounts, and no rate limiting: a procedure, or a sign-in, can be called as
  fast as the visitor likes.
- No security headers: the framework sets only `X-Templstack-Page`,
  `-Token`, `-Redirect`, `-Stay`, `-Flash`, `-Refresh`, `-Emit`, `-Poll` and `-Digest` (same prefix),
  and `Vary` (redirects), `Retry-After` (the 503 of a server full of live connections),
  `Cache-Control`, `ETag`, `Content-Type`, `Accept-Ranges`, `Content-Encoding: gzip`, `Vary: Accept-Encoding` (serving the browser
  files), `Service-Worker-Allowed: /` (the service worker), `Location` (the clean-path redirect and redirects), `Allow`
  (405), `X-Accel-Buffering: no` and `X-Content-Type-Options: nosniff` (streams, live connections; the latter on error answers too)
  [`ui/`]; no Content-Security-Policy or frame options. No policy helper. When
  the render has a nonce (`templ.WithNonce`), `@ui.Scripts()` writes it on the
  framework's script element and on each of its `modulepreload` links (no `Link` header preload: it would carry
  no nonce), so the runtime loads under a nonce-based content security policy; the nonce's value does not change the head digest. What a
  strict policy needs, from reading `browser/` and `ui/`: the runtime is one
  module script from your own origin (`<script type="module"
  src="/_templstack/runtime-HASH/runtime.js">`) that imports, beside it, `exprs.js`, `navigate.js`,
  `pages.js`, `dev.js` and, under the tree's `ServiceWorker`, `workerRegister.js`
  (a `script-src` path ending in `/_templstack/` covers them); no inline script, no `eval`, no
  `new Function`; `fetch` and `EventSource` go to your own origin, so
  `connect-src 'self'` is needed; the runtime sets styles through the style
  object. The server writes `style="..."` attributes for `Style`, and templ
  writes yours, so a policy that restricts inline style attributes would need to
  allow them. `script-src 'self'` should be enough for scripts. Under
  `require-trusted-types-for 'script'` shards, navigation in place and the
  service worker do not work: the runtime defines no Trusted Types policy,
  sets HTML through `innerHTML` and `DOMParser`, and passes a plain string
  to `navigator.serviceWorker.register` (a Trusted Types sink: the
  registration is refused and reported in the console, not left unhandled). Verified in headless Chrome, with the policy
`default-src 'none'; script-src 'nonce-N' 'strict-dynamic'; connect-src
'self'` (the test of `examples/csp/` also sets `style-src 'self'` and others):
the runtime starts and a deferred shard loads (`TestRunsUnderThePolicy`,
`examples/csp/csp_e2e_test.go`; see `examples/csp/`). No test runs `script-src 'self'`
or Trusted Types. For styles under
`style-src 'self'` see `docs/styles.md` (Content security policy) and
`TestStyledInTheBrowser` in `internal/integration/styled_e2e_test.go`, under the policy of `examples/csp`.

## Cookies and sessions

`docs/sessions.md` [`ui/cookie.go`, `ui/session.go`].

- Flags are not options: `Path=/`, `HttpOnly`, `SameSite=Lax`, no `Domain`;
  outside development mode `Secure` and the `__Host-` prefix, so no subdomain
  and no plain `http` page plants or overwrites a cookie, and a cookie of
  development mode is never read in production. `SameSite=Lax` keeps cookies
  off cross-site posts; the request checks above refuse those anyway.
- The session's cookie holds 256 random bits; the application stores the
  token's SHA-256, never the token. `ui.StartSession` always makes a new token
  (no fixation); `ui.Session` refuses a cookie that is not a token and never
  vouches for an id: the application's store does.
- Cookies set during a page render that fails, or on any 5xx answer, are not
  sent, but for the deletion of the session's cookie, which a failed sign-out
  still sends. A page whose request read the session answers `Cache-Control: private,
  no-store`, whatever `Cache-Control` was set before, so no cache keeps a
  signed-in page. Any other answer whose request read the session (an
  endpoint's JSON, a middleware's own refusal) gets `private, no-store` when
  it sets no `Cache-Control` itself, so a CDN that caches by default does not
  keep it.
- A guard in a layout covers pages only; a middleware covers the directory's
  pages, endpoints, procedures and shards, and reads the session.
- A `GET` page must never change state (sign out, delete, set anything but a
  harmless preference): a page fetched ahead runs on hover, keyboard focus or
  touch, and with `visible` without any intent, and any site can
  link to a page and get the visitor's cookies sent with a top-level `GET`
  (`SameSite=Lax`). Changes go through procedures or forms, behind the
  cross-site checks.

## Forms

`docs/forms.md` [`ui/form.go`, `ui/formserve.go`, `internal/render/formvalues.go`].

- Cross-site: a submission passes the cross-origin protection of procedures,
  a request the browser marks as cross-site is 403 whatever `ui.TrustOrigin`
  admitted, and one whose `Origin` differs from its `Host` is 403 unless
  admitted. A plain form cannot add a header and needs none: no token.
  These checks, and those of `_form` and the content type, run before the
  page's middleware.
- What that does not cover. A request without `Origin` and `Sec-Fetch-Site`
  passes, as for endpoints: a program other than a browser, but also an old
  browser that sends neither, or a proxy that strips them. Such a request
  from another site still carries the visitor's cookies when it is a
  top-level POST the visitor's browser makes without those headers, and a
  form that needs no cookie at all is not protected by cookies either: a
  sign-in form posted from another site signs the visitor in as the
  attacker (login CSRF), and the session cookie that answer sets is stored
  (`SameSite=Lax` limits when a cookie is sent, not when it is stored). An
  application that needs more puts a token of its own in the form: a random
  value in a hidden field, also kept in a cookie or the session, which the
  function compares before it does anything.
- Input: the URL-encoded body, or `multipart/form-data` for a form with a
  file field only (`docs/forms.md`), decoded strictly into the input type;
  every name must be a field, a single field given once, a bool one of three
  values, UTF-8 throughout; 1 MiB, 1000 fields, 256-byte names. A refusal is
  a plain 400 without the reason, which may hold what was sent.
- The destination after success without `cx.Redirect` is the page's own URL,
  which the visitor wrote: its query is escaped as a redirect rule escapes
  one, and a URL that no destination can hold (over 4096 bytes) is a 414
  before the function runs, not logged.
- The function runs for anyone who can load the page: it validates and checks
  that the visitor may do what it asks. A guard written in a layout
  (`ui.Redirect`, `ui.Fail`) does not cover it; the middleware of the form's
  package does: a form is attributed to that chain when it is created, as a
  procedure is, and a submission whose request did not run it is 404 before
  its body is read, whatever page it was posted to.
- Reflection: errors and values are written by templ's escaping on the
  server and as text in the browser; the JSON answer holds only the
  messages, never submitted values. `f.Values` returns the password too:
  never write it back into the page.
- Double submit: the runtime ignores a submit while one of the form is under
  way. Without JavaScript two posts can arrive; a function that must not run
  twice keeps its own key.
- Every answer is `Cache-Control: no-store`; a 5xx drops the function's
  cookies, a 422 keeps them.
- Uploads: a file's name is the visitor's, never a path, and megabytes long
  unless the function checks its length; its type; what a request keeps in
  memory and on disk: `docs/forms.md`, "Uploads and security".

## Requests of an older page

`docs/shards.md` [`ui/stale.go`, `browser/stale.js`].

- A procedure call, stream read or shard request of a page rendered by
  another build is answered 412 before anything is read or run, middleware
  included: the old page numbers its signals by the old code, and its sent
  values would land on other signals of the new one. The build is a hash of
  the runtime, `exprs.js`, `pages.js` and the executable.
- A request without the header (curl, tests, pages of a version before the
  check) is served: the check protects visitors' pages, it is no access
  control.
- The check ties safety to the executable: two renders of one build number
  their signals the same only when the same code runs. A flag read at run
  time that adds or removes a `State` call (an experiment, an environment
  variable) numbers them differently within one build, which the check does
  not see: declare state unconditionally and decide what to show with it.
- Every server behind one address must run the byte-identical executable,
  and a rollout needs session affinity or an atomic cut-over: servers of two
  builds refuse each other's pages (`docs/server.md`, Deploying). A server
  that cannot read its executable warns once and builds from the browser's
  files only.
- A tab reloads at most twice within a minute for stale pages, whatever the
  builds (`sessionStorage`): neither a cache that keeps serving the old page
  nor a load balancer that alternates servers of two builds during a rolling
  deploy can make it reload in a loop; then its requests fail.

## Service worker

`docs/serviceworker.md` [`ui/serviceworker.go`, `browser/workerCache.js`,
`browser/workerRemove.js`, `browser/workerRegister.js`].

- Off unless the application wraps its handler with the tree's `ServiceWorker`
  (`ui.ServiceWorker` without route trees).
- Nothing private in a cache by default: the built-in worker caches only the
  framework's files of the build and the paths of `PublicFiles`, fetches
  those without cookies and past the HTTP cache (`no-store`: a revalidation
  could hand over a body stored with cookies), and refuses a listed path answered as a page, a
  redirect, `no-store`, `private` or `Vary` naming `Cookie` or
  `Authorization`. Pages, `POST` answers, the runtime's requests (calls,
  shard renders, streams, page fetches and prefetches), range requests and
  other origins never meet its cache. A worker of your own decides for
  itself: caching pages keeps a signed-in visitor's pages in the browser.
- The framework's files go into the cache with their Subresource Integrity
  value, and the runtime's modules are served from it only to pages of the
  worker's build, so a deploy never mixes builds in one page.
- A worker controls every path of the host (scheme, name and port), other
  applications behind the same domain included, until it is replaced. It is
  served only by the framework, at the one path
  `/_templstack/serviceWorker.js`, with `Service-Worker-Allowed: /`, so
  content cannot plant one. Removing the wrapper and deploying replaces it
  with a worker that deletes the site's caches and unregisters, at each
  visitor's next page load; `Clear-Site-Data: "cache", "storage"` is the last
  resort. The removing worker deletes all of the origin's Cache Storage:
  also caches of page scripts, other workers or other applications on the
  same host, and in development those of other projects on the same
  `localhost` port; not IndexedDB, local or session storage, or cookies.
- Content security policy: registration is checked against `worker-src`,
  which falls back to `script-src`. Under the policy of `examples/csp/`
  (`script-src 'nonce-N' 'strict-dynamic'`, `default-src 'none'`, also sent
  with the worker) headless Chrome registers and runs the worker: a
  registration is a script request no parser made, which `'strict-dynamic'`
  admits; `worker-src 'none'` blocks it, and the runtime reports it once in
  the console (`TestServiceWorkerUnderNoncePolicy`,
  `browser/e2e/serviceworker_e2e_test.go`). Firefox and Safari were not tested:
  add `worker-src 'self'` to say it explicitly. A policy sent with the
  worker's answer applies inside it; its fetches need `connect-src 'self'`.

## Kept elements

`docs/shards.md`, "Kept elements and content from user data"
[`browser/keep.js`, `browser/keepPage.js`].

A `data-templstack-keep` counts only with the token of the render it came
with, so content from user data cannot mark an element kept. It can still
repeat a kept element's key (an `id`, a `data-templstack-key`), after which
nothing is kept there, and it stays inside a kept element that renders it.
Your job: have the sanitizer drop `data-ts-*` and `data-templstack-*`
attributes and `id`s from user HTML (or prefix ids), render no user HTML
inside a kept element unless it should stay as first shown, and list in
`Keep(...)` no `data-*` name your own scripts read as an address or as code.

## Shard polling, timing and live shards

`docs/shards.md`, "Polling: load and sessions", `docs/liveshards.md`, "Who
may listen". `ui.Every` is at least 1 s; a poll or live refresh carries the
session cookie and passes the shard's middleware, so a store that extends a
session on each use keeps it alive; option words carry the page's token, so
data cannot add a poll. A live connection keeps a name only past its tree
check and middleware; frames carry names, never content, to every listener.

## Redirect destinations

A redirect (`ui.Redirect`, `ui.Moved`, `cx.Redirect`, `docs/server.md`) goes
only to a destination of one rule, the same on the server and in the browser
and pinned by `browser/testdata/redirects.json`
[`internal/render/redirect.go`, `ui/redirect.go`, `browser/navigateRules.js`]:

- a path that starts with exactly one `/`, query and fragment kept as written;
- an absolute URL, `https://` or `http://` in lower case, a host and an
  optional port up to 65535, of an origin the program admitted with
  `ui.AllowRedirect("https://pay.example")` (`http://localhost:3000` for
  development). An origin compares as written, without regard to case:
  `https://pay.example` does not admit `https://pay.example:443`.
  `ui.TrustOrigin` admits no destination.

`ui.AllowRedirect(origin string) error` returns an error for anything that is
not such an origin and then admits nothing, so every redirect there would
answer 500: check it where the program starts.

```go
if err := ui.AllowRedirect("https://pay.example"); err != nil {
	log.Fatal(err)
}
```

Refused: the empty text, more than 4096 bytes as written (a longer `Location`
is a header browsers or proxies may refuse, which a guard that adds the request
URI as `?next=` reaches with a long request), a `//` start (another host), a
backslash, a space, a control character or any character outside printable
ASCII (percent-encode it), user information, a relative form (`login`, `?q`),
another scheme (`javascript:`). A refused destination answers 500 and the log names it, with
no `Location`: a silent fallback would hide the bug and send a visitor where
they did not expect. One refused for its length alone answers 414, not logged
and not reported: the framework cannot tell a destination the application wrote
from one it built from the request, and only the latter, as long as the
visitor made it, reaches the limit in practice; any visitor could otherwise
fill the log and fire the error hook at will. A destination built from the
request is checked with `ui.LocalPath` first, and what does not fit is left
out: `signInLink` in `examples/sessions/procs.go` drops `next` (`docs/sessions.md`). Why: a redirect to a value from the visitor (`?next=`) is
the classic open redirect. Your job: test such a value with
`ui.LocalPath(next)` before you redirect to it, and fall back to a path of your
own (`examples/sessions/procs.go`). An endpoint that redirects with
`http.Redirect` applies the same test itself.

In the browser the runtime checks the form again before it navigates, so a
forged header cannot send the page elsewhere; it never sees the admitted
origins and trusts an absolute URL in a header only because the server checked
it. A page fetch's redirect counts only with the page's own
`X-Templstack-Page`; the answers of the call and shard endpoints, reached with
`X-Templstack-Request`, need no build header. `ui.Go` and `ui.Replace` take an
absolute URL only as a constant of the source, which the generator checks; a
value computed in the browser must be a path.

A guard in a layout (`examples/statuses/staff/layout.templ`) runs when the
layout renders, after the page function of a Go page ran: do the check in the
page function too, or keep its work lazy.

## Failing with a status

`ui.Fail(status)` and `cx.Fail(status)` (`docs/server.md`) send the status
and nothing the application wrote: a page gets its error page, which renders
only from the status and the request, or the plain status text (`Forbidden`);
a procedure call and a shard request get the status text alone (or the
number, for a status Go has no text for), with
`Cache-Control: no-store`. There is no message argument on purpose: text next
to a failure is where server details leak (a database error, why a check
refused, who else is on a list), and every caller of a procedure reads it. A
message meant for the visitor is a result: return it, and decide what it says
as for any result. A chosen status is not logged. [`ui/fail.go`, `ui/cx.go`, `ui/call.go`;
`ui/fail_test.go`: `TestFailPlainAnswer`, `TestFailNotLogged`;
`ui/failcall_test.go`: `TestProcedureFail`, `TestShardFail`]

A guard that fails in a layout sends nothing of the page: the render stops,
and the error page renders with the status, falling back up the tree. When the
guarded layout is around the nearest error page too, that error page fails
the same way and the next one up renders, outside the guard
(`examples/statuses/staff/layout.templ`;
`internal/routes/handlertest/statuses_test.go`: `TestChosenStatuses`). As with
any guard in a layout, it does not cover the procedures and shards of the
page: check the visitor in them too. That example decides by `?as=`, a value
the visitor writes: it demonstrates `ui.Fail` and the error pages, not access
control. For access control use middleware, as `examples/middleware` does.

## Path rules

`ui.Rules` (`docs/routing.md`) builds redirects from path wildcards. A
hand-written wrapper is the easy open redirect: `r.PathValue` is decoded, so
`"/" + rest` for `GET /old/%2Fevil.example` is `//evil.example`, another host,
and `"/new/" + rest` turns `%3F` into a query. The rules escape each segment of
a wildcard's value, match no path that holds `%2F`, `%5C`, `%00` or a `.` or
`..` segment, check every destination with sample values when `ui.Rules` is
called and again on every answer (a refusal is a 500, logged; an address the
visitor made longer than 4096 bytes is a 414, not logged), and keep the
framework's paths and its clean-path redirect first [`ui/rules.go`].

The rules run before the request record and before every directory's
middleware: a redirect rule answers a guarded path without the guard running,
so never point a rule at a path whose answer should depend on the visitor; a
header rule's header lands on the guard's own answer too; and a rule's answer
never carries a session's cookies.

A header rule may not set `Cache-Control`: pages carry `private, no-cache`
unless one is set before them, and a rule's `public` would let a shared cache
give one render, with its marker token, to every visitor (The marker token). For
the same reason it may not set the cache fields a CDN obeys in place of
`Cache-Control`: `CDN-Cache-Control` and every other name ending in
`-Cache-Control` (RFC 9213's targeted fields, such as
`Cloudflare-CDN-Cache-Control`), `Surrogate-Control` and `Edge-Control`. It
may not set what describes one answer (`Content-Type`, `Content-Length`,
`Content-Encoding`, `Content-Range`, `Content-Location`, `Location`, `Vary`,
`ETag`, `Last-Modified`, `Accept-Ranges`, `Allow`), `Set-Cookie`, the
framework's `X-Templstack-` headers or hop-by-hop headers, nor a value with CR,
LF or NUL.

## Error reports

The error hook (`ui.OnError`, `docs/server.md`) receives what the log has:
the error and the panic value as written, a refused redirect destination
(which may hold a visitor's `?next=` text), and a stack of functions and
file:line without argument values. The same rule holds as for the log: keep
secrets out of panic messages and errors. Nothing of it reaches the browser,
and a refused request (any visitor can send one) is never reported.
[`ui/failure.go`; `ui/failureendpoint_test.go`: `TestProcedureFailuresTold`]
