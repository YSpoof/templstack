# Security

For an application author: what the framework does, and what stays your job.
The files that prove each statement are named in brackets. Redirects,
failures, path rules, error reports, URL state, path parameters, emitted
events, and messages and storage events are in `docs/securityanswers.md`.

## What reaches the browser

Everything a reactive part needs is written into the page, so the visitor can
read it: the value of every signal, derived value and form a binding captures,
and of every `State` made inside a shard, captured or not (once per page or
shard answer, in its signal table), the values of captured
variables, the JavaScript of every reactive expression, and the names of the
procedures a handler calls. The expression code of a route tree is one
file, `/_templstack/exprs.js` of its handler (a program without route trees
serves one for the whole program), which anyone can fetch, as that handler's
`/_templstack/pages.js` too: it lists every page pattern of the tree, also of
pages behind authentication, and `!` entries for endpoints a page pattern
covers. The 308 of a page's other form is answered before middleware too
(`docs/routing.md`, Trailing slash). [`internal/render/payload.go`,
`table.go`, `ui/assets.go`]

A block, an `if`, `for` or `switch` the browser renders again
(`docs/structure.md`), publishes two things. Its code, in the expression table
of its file: the markup and constants of its body, of every branch and of the
components it calls, also of a branch the server did not show. Its captures,
in its start comment in the page: every value the body reads from outside the
block, whole, also while the branch that reads it is closed or the rows that
read it are filtered out; a slice is ranged whole, so it travels with every
element. A value in state is in the page anyway. For any other value the
generator refuses the block, which is then rendered once on the server with a
warning, when the value holds a struct with an exported field the block never
reads: only a field selector reads a field, in the block, in the components
it calls and in the functions of the package it calls; a struct counts as
read whole only when a handler or effect of the block hands it to a call.
Range a view type that holds only what the block shows. A body that reads the server (the request, the session, a
call the translator cannot run) is never a block either, and
`//templstack:static` keeps any block on the server. Every value a block
writes is escaped as templ escapes it, URL attributes go through `templ.URL`,
and a body with `<script>` or `<style>` in any case, an event-handler
attribute, `srcdoc`, `srcset`, `class={ ... }` or `style={ ... }`, or that
stands inside `<svg>` or `<math>`, is never a block.
[`internal/templgen/blockjs.go`, `blockpublic.go`, `browser/blockRender.js`]

Your job: put nothing in page state that the visitor must not see; a signal that
holds a secret is a leak, even when no template shows it. Keep a value only the
server needs in a plain Go variable: inside a shard a `State` is written to the
page even when nothing reads it, and its next value is whatever the request
sends.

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
path there is the shard's, not the page's). A resource is such an endpoint too,
`/_templstack/resource/NAME`: its arguments are input, its result travels whole,
and there is no rate limit (`docs/resources.md`, "Security").

## Middleware

`//templstack:middleware` (`docs/middleware.md`) covers, for its directory and
those below: pages with their layouts and error pages, endpoints (inside their
cross-origin protection), paths that name no page (as the error page picks
them), and procedures and shards created by code of the directory's package
or of any package below it [`ui/middleware.go`]. A package without a chain of
its own is behind the chain of the nearest registered package above it by
import path, decided at run time: one the generator did not see (its only file
is for another system or behind a build tag, its directory is one the walk
skips, a nested module) is behind its directory's guard all the same
[`ui/middlewareunseen_test.go`]. It sees a path only in its canonical spelling:
any other is redirected before the first middleware (`docs/routing.md`,
Requests). It does not cover that redirect, the browser files, `OPTIONS *`, or the mux's 405 on a page URL. Where the framework cannot
tell, it fails closed:

- the chain runs inside the call and shard endpoints, and in a program with
  route trees a second mount of `ui.Assets()` serves no name at all
  (`TestEntriesOutsideHandler`);
- a procedure or shard whose creating code belongs to packages of two
  different chains panics at start-up, and is refused (500) if the panic was
  recovered;
- a shard declared with `ui.Refreshes` renders for the request as
  middleware prepared it before the function ran: a procedure or form that
  signs in, signs out or changes a role must not declare `ui.Refreshes`; it
  uses `cx.RefreshPage()` or a redirect (`docs/singleflight.md`);
- a shard declared with `ui.Refreshes` renders inside a call's or a form's
  answer only when the shard's middleware ran for that request, as for a
  page that places it; otherwise the browser asks for it with its own
  request, behind its middleware (`docs/singleflight.md`). Its arguments
  and signals are the visitor's, as in a shard request: decide by the
  visitor in middleware, not by the path;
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

Risks: a middleware that decides by the path sees `/_templstack/call/NAME`,
`/_templstack/shard/NAME` or `/_templstack/runtime-HASH/code-ID.js` for a call,
a shard request or a section's code, with `r.PathValue` empty: decide by the
visitor's identity, and check access to a resource in the procedure from its
arguments. A middleware that reads the body consumes the call's arguments.

Code that runs in the browser (event handlers, reactive expressions, the
package functions they call, of any package, with every constant they read,
unexported functions and those of third packages included: `docs/functions.md`,
"Package functions" and "Functions of other packages") is served per
middleware: the code of packages with no middleware above them is in
`exprs.js`, public; the code of the packages behind a directory's middleware,
unless the middleware is marked `publiccode` (below), is one module served
behind that middleware's whole chain, so a visitor it refuses
never receives it (`docs/middleware.md`, Code behind middleware). A page may
use a guarded package's interactive components only behind that package's
middleware; elsewhere the render fails (500, logged); its static components
render anywhere. Every visitor the middleware admits receives the code: nothing
secret belongs in template code. Still public, or outside the chain: `pages.js`,
the URL patterns of every page, guarded ones included; a module's name, a hash
of a package path that a request can confirm a guess of; the program's
stylesheet, built from the whole tree, guarded packages included; a guarded
package's function that a public handler calls, whose body is copied into
`exprs.js` (code follows the file that uses it); and the modules an
application's own service worker stores when it caches `/_templstack/`. A gate
that lets `/_templstack/` through by path serves the root's module to every
anonymous visitor: decide by the visitor. `//templstack:middleware publiccode`
marks a middleware that guards no code (a logger, one that resolves the
visitor): the code below it stays in `exprs.js`, public; the generator refuses
the word below a middleware that guards code. `ui.CodeRequest` tells a code
request by method and path alone, for skipping side effects, never for access.
The browser's HTTP cache keeps a
module (`private, no-cache`), so a later visitor of the same browser profile
can read it; a middleware that sets `Cache-Control: no-store` closes that, at
the cost of sending the module on every document load. Rate limits, loggers
and cookie-setting middleware run on code fetches too. A middleware that panics runs outside the page's recovery: `net/http`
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
  or `ui.PlainHTTP` [`ui/hosts.go`], a loopback listener too: a page of
  another site under a name that resolves to the listener's address (DNS
  rebinding) is same-origin to that name, so the cross-origin protection lets
  it call. Without the wrapper the framework only warns, once.
  `ui.HostsFunc` and `ui.PlainHTTPFunc` take a rule instead of a list: one
  that lets any host through gives up this protection. A session does not
  protect what is served before one exists: a rebinding page reads and calls
  every public page, procedure and form, the sign-in and a first-run setup
  included, from inside the network, and a sign-in it makes with a guessed or
  default password gives it a session under its own name; a rule by the
  client's address does not stop it.
- `ui.PlainHTTP` drops `Secure` and `__Host-` over plain HTTP: the session's
  token, every cookie and every page travel in clear, and anyone on the path
  can read or replace them. Without `__Host-`, another port of the same host
  name, and a sibling host name of the same domain, can also plant these
  cookies. Use it only on a network you trust (a LAN, a VPN). Behind a proxy
  that ends TLS use `ui.Hosts`: `r.TLS` is nil there, so `ui.PlainHTTP` would
  drop `Secure`.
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
A stream declared with `ui.Restart` attaches to the page's live connection
(`X-Templstack-Attach`) only after every check above, its chain and its
arguments; then the connection's id, a 128-bit secret only that
connection's own answer carried, and the session its request's cookie
carried must match, or it is answered 409: a visitor cannot attach to,
detach from or read another visitor's connection, and an id leaked without
the session cookie is useless. Detach needs the id only, and stops only
that connection's streams. At most 32 streams per connection. The attach
request answers at the stream's first frame, so the stream's middleware
returns while its function runs on: what a middleware defers (a
transaction's rollback, a span's end, a limiter's release) happens at the
first frame, a per-visitor limit kept by a middleware no longer counts the
running stream, and the request's deadline does not bound it. Bound an
attached stream with its own limits (`ui.StreamLimits` `Duration`,
`Values`) and count running streams in its function, not in middleware.
Each stream holds a connection and a goroutine while open: keep `Duration` as
short as the use allows, `NoLimit` for what must stay. The bound is per stream: the
framework does not limit how many streams one visitor opens at once, and
anyone who can load the page can open many. Authorize in the function (who
may read this stream, how often), rate-limit in the middleware of its
directory, and cap connections per client at the server or the proxy.

## Events a procedure emits

`docs/securityanswers.md`: "Events a procedure emits", "Server events and attached streams".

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
The page region's comments (`<!--ts& TOKEN page-->`, `<!--/ts& TOKEN-->`,
`ui.PageRegion`) carry it too: visitor text cannot form a comment, and markup
without the token is no region, so content cannot move where the region a
navigation replaces begins or ends. The frame digest
(`data-templstack-frame`) leaves the token and the nonce out and covers the
layouts' output and their signals' values: a layout that renders anything
else for the next page (another visitor's name after a sign-in) gives another
digest, and the body is replaced.
[`internal/render/token.go`, `ui/render.go`, `browser/bind.js`, `browser/signalTable.js`]

Your job:
- never write the token where a visitor's content can read it, and never serve
  one render to several visitors from a cache: they would share its token. Pages
  carry `Cache-Control: private, no-cache` unless the application sets its own;
- never let visitors supply `script` elements or their attributes;
- keep sanitizing user HTML: the token stops forged markers, not scripts or other markup;
- with a session cookie of your own, call `ui.SnapshotVisitor`, or a layout stays across a sign-out (`docs/layouts.md`, "The rule").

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

## Storage signals

A storage signal (`LocalStorage`, `SessionStorage`, `docs/storedstate.md`)
keeps its value in the browser's storage, readable and writable by any script
of the origin, an injected one included, and by anyone at the computer: never
a password, a token or a secret, and personal data only where it may stay on
the computer (`SessionStorage` ends with the tab; scripts read it all the
same).
The visitor controls the value: wherever the server receives it (a shard or
procedure argument) it is input, decoded into the declared type within the
codec's limits, and the application checks the rest (known ids, counts, never
a price). Storage belongs to the browser profile, not to the account: clear at
sign-out what should not stay.

## URL state and path parameters

`docs/securityanswers.md`, "URL state" and "Path parameters".

## Pages of this application

The runtime follows a link in place only when the fetched response carries
`X-Templstack-Page` with the build named on its own script element
(`data-templstack-build`). Why: a same-origin HTML response from another handler,
such as an uploaded file that copies a page's head, must never be bound as a
page of the application. Your job: never set `X-Templstack-Page` on a response of
your own. [`ui/build.go`, `ui/render.go`, `browser/navigatePage.js`,
`browser/bind.js`]

## Messages and storage events

`docs/securityanswers.md`, "Messages and storage events".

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
  `-Token`, `-Redirect`, `-Stay`, `-Flash`, `-Refresh`, `-Refresh-Page`, `-Emit`, `-Poll`, `-Digest`, `-Live` and `-Attach` (same prefix),
  and `Vary` (page answers, redirects), `Retry-After` (the 503 of a server full of live connections),
  `Cache-Control`, `ETag`, `Content-Type`, `Accept-Ranges`, `Content-Encoding: gzip`, `Vary: Accept-Encoding` (serving the browser
  files), `Service-Worker-Allowed: /` (the service worker), `Location` (the clean-path redirect and redirects), `Allow`
  (405), `X-Accel-Buffering: no` and `X-Content-Type-Options: nosniff` (streams, live connections; the latter on error answers too,
  and on every file a `ui.Files` set serves, with `Cache-Control`, `ETag`, `Content-Type` from a fixed table, never sniffed,
  `.html` as `text/plain`: `docs/files.md`; not for user-supplied files)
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
  `connect-src 'self'` is needed, plus the storage's origin for a form with
  `ui.Direct`, whose files the runtime PUTs there (`docs/directuploads.md`);
  the runtime sets styles through the style
  object, and `script-src 'self'` is enough for scripts (style attributes: see
  the notes below). Under
  `require-trusted-types-for 'script'` send `trusted-types templstack` too
  (`'allow-duplicates'` is not needed: the runtime creates its policy once
  per document). The runtime's one Trusted Types policy, `templstack`
  (`browser/trusted.js`), passes HTML unchanged, as a funnel, not a
  sanitizer: the HTML of a shard's answer and of a page fetched for a
  navigation in place, the server's own answers to the runtime's
  same-origin requests (`answerHtml`), and the markup of a block, which the
  runtime builds in the browser from its translated template
  (`renderedHtml`, `docs/structure.md`): there the safety rests on the
  template, which writes every dynamic value through the framework's
  escaping, as templ does (`esc` and `url`, `browser/blockRender.js`). Any
  script that runs on the page can import that
  module and get any string accepted as HTML, so for HTML sinks the
  directive protects against injected markup reaching a sink, not against a
  script already running. Script sinks stay closed: the policy has no
  `createScript`, and the one script URL it accepts is the service worker's
  address; `eval`, script text and `src`, and inline handler attributes get
  nothing from it. An element with an inline handler (`onclick="..."`) is
  replaced, not kept, when an update changes its handler
  (`docs/shards.md`); a page whose `<html>` element's inline handlers
  differ from those of the page on screen loads as a document. A script of yours that uses a Trusted Types sink needs
  a policy of its own, its name added to `trusted-types`. A `trusted-types`
  list without `templstack` refuses the policy: one console error names the
  directive to add, shards fail to update, every navigation in place becomes
  a document load after a wasted fetch, and the service worker does not
  register; the rest of the page works. Verified in headless Chrome, with the policy
`default-src 'none'; script-src 'nonce-N' 'strict-dynamic'; connect-src 'self'`
(also `style-src 'self'` and others): the runtime starts and a shard loads
(`TestRunsUnderThePolicy`, `examples/csp/csp_e2e_test.go`). A policy without a
nonce works too. Headless Chrome ran the policy below, sent with every answer,
over a bound text, procedures, shards, a form sent in place (validation error,
success), navigation in place and back, a shard in view transitions and the
service worker. Any `securitypolicyviolation` event or console error fails the
test, and a control page shows the policy is enforced (its inline script and
`style` attribute are reported and do not run): `browser/e2e/csp_e2e_test.go`.
The same pages, a block rendered again in the browser, and the service
worker run with `require-trusted-types-for 'script'; trusted-types templstack`
added, with no violation
(`TestRunsUnderTrustedTypes`), and a `trusted-types` list without
`templstack` gives the one console error while the page binds and its
handlers run (`TestTrustedTypesWithoutTheRuntimesPolicy`).

```
default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' data:; base-uri 'none'; form-action 'self'; frame-ancestors 'none'; worker-src 'self'
```

- `worker-src 'self'` is for a tree with `ServiceWorker`; Chrome works without it.
- `style-src 'self'` blocks every `style="..."` attribute in the markup: those
  of `rx.Style`, of the daisyUI components that write one (`radial-progress`,
  `countdown`; `docs/styles.md`) and your own. Styles set by script through the
  style object are not blocked. Avoid the attributes, or add
  `style-src-attr 'unsafe-inline'`.
- Send one policy on every page: it is part of the head digest (`ui/head.go`),
  and a page with another one is loaded as a document, not shown in place.

## Cookies and sessions

The rules: `docs/sessions.md`, "Security" [`ui/cookie.go`, `ui/session.go`].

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
  file field only (`docs/forms.md`), decoded strictly into the input type
  (`docs/formfields.md`, "Names and types");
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
  messages, never submitted values. An `<input type="password">` never
  gets a value from `f.Field`. Name a password with `ui.Sensitive` too:
  `f.Values` gives it zeroed after a failure, and the runtime empties its
  control, and a signal bound to it, after a 422 in place and after
  `cx.Stay(ui.KeepValues)` (`docs/forms.md`). Without it, `f.Values` returns
  the password too:
  never write it back into the page.
- Double submit: the runtime ignores a submit while one of the form is under
  way. Without JavaScript two posts can arrive; a function that must not run
  twice keeps its own key.
- Every answer is `Cache-Control: no-store`; a 5xx drops the function's
  cookies, a 422 keeps them.
- Uploads: a file's name is the visitor's, never a path, and megabytes long
  unless the function checks its length; its type; what a request keeps in
  memory and on disk: `docs/forms.md`, "Uploads and security".
- Direct uploads (`ui.Direct`, `docs/directuploads.md`): the runtime makes
  its first cross-origin requests, PUTs of the files' parts, only to URLs a
  same-origin hook answered; the server refuses a URL that is not https
  (http for a loopback host or a plain HTTP page: development mode, or a
  request without TLS through `ui.PlainHTTP`, as for cookies), carries user
  information or a fragment, and the runtime an answer reached by a
  redirect. The hooks need `X-Templstack-Request: 1` and JSON, as a
  procedure, behind the form's checks and the page's middleware; 1 MiB per
  request. The file's name, type and size are the visitor's claim: check
  the real size in `Complete`. The application's reference is sealed (HMAC
  under a key derived from `ui.Secret`, bound to the form, its instance,
  the field and the kind of token, 24 hours), so the function receives only
  references a `Complete` accepted. A stored token is a bearer value for 24
  hours: whoever holds it can submit it to this form, repeatedly. Record
  the visitor at `Begin`; in the function accept only their references,
  each attached once. Put a form with `Direct` behind authentication or a
  rate limit: anyone who can load the page can create uploads at the
  store. The bucket's CORS must expose the collected header.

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

A `data-templstack-keep` counts only with the token of the render it came with,
so content from user data cannot mark an element kept. It can still repeat a
kept element's key (an `id`, a `data-templstack-key`), after which nothing is
kept there, and it stays inside a kept element that renders it. Your job: have
the sanitizer drop `data-ts-*` and `data-templstack-*` attributes and `id`s from
user HTML (or prefix ids; `ElementByID` acts on the first element of its id,
`docs/refs.md`), render no user HTML inside a kept element unless it should stay
as first shown, and list in `Keep(...)` no `data-*` name your own scripts read
as an address or as code.

## Shard polling, timing and live shards

`docs/shardoptions.md`, "Polling: load and sessions", `docs/liveshards.md`, "Who
may listen". `ui.Every` is at least 1 s; a poll or live refresh carries the
session cookie and passes the shard's middleware, so a store that extends a
session on each use keeps it alive; option words carry the page's token, so
data cannot add a poll. A live connection keeps a name only past its tree
check and middleware; a live shard's frames carry names, never content, to
every listener (server events and attached streams carry content: "Server
events", "Streams").
A live shard whose content belongs to one visitor takes `ui.Audience`, and
`ui.InvalidateFor` frames only that audience's connections: other visitors
learn nothing, not even the timing, except at the bound: a shard keeps at
most 100 000 generations of its audiences, and its other pages can tell
when that bound was reached, once per 100 000 fresh audiences. Call
`ui.InvalidateFor` only for audiences that exist, never for a string a
visitor chose. The audience comes from `fn` on the server, never from the
browser, and every generation is random, so the gaps between them count no
one's invalidations. Without `ui.Audience`, every listener learns when the
shard changed (`docs/liveshards.md`, "Audiences").

## Redirects, failures, paths and error reports

`docs/securityanswers.md`: "Redirect destinations", "Failing with a status",
"Path rules" and "Error reports".
