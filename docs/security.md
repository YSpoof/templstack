# Security

For an application author: what the framework does, and what stays your job.
The files that prove each statement are named in brackets. Redirects,
failures, path rules, error reports, URL state, path parameters, emitted
events, and messages and storage events are in `docs/securityanswers.md`;
snapshots, storage signals and the service worker in
`docs/securitystorage.md`; middleware, route trees and listeners in
`docs/securitymiddleware.md`; cookies, sessions and forms in
`docs/securityforms.md`.

## What reaches the browser

Everything a reactive part needs is written into the page, so the visitor can
read it: the value of every signal, derived value and form a binding captures,
and of every `State` made inside a shard, captured or not (once per page or
shard answer, in its signal table), the values of captured
variables, the JavaScript of every reactive expression, the names of the
procedures a handler calls, and the arguments and whole result, every exported
field, of each resource read the browser follows (`docs/resources.md`, "What the
page carries"). The expression code of a route tree is one
file, `/_templstack/exprs.js` of its handler (a program without route trees
serves one for the whole program), which anyone can fetch, as that handler's
`/_templstack/pages.js` too: it lists every page pattern of the tree, also of
pages behind authentication, and `!` entries for endpoints a page pattern
covers. A guarded page's answers tell no more than that list: they are a
path's that names no page (`docs/securityanswers.md`). [`internal/render/payload.go`,
`table.go`, `ui/assets.go`]

The page echoes parts of the request in its signal table even where no markup
shows them: the value of a `Query` key that is a render key
(`docs/urlstate.md`, "Render keys") is written there although no marker reads
it, and so is a `State` whose initial value comes from the request (a query
value, a path parameter, a header) once a marker captures it or a shard
makes it; a test that searches the whole response body for a query value
finds it there. It cannot break out: the table is JSON (`encoding/json/v2`,
which escapes `"`, `\` and the control characters U+0000 to U+001F; a value
with invalid UTF-8 fails the render, `docs/values.md`) inside one comment `<!--ts= ...-->`, and
`render.CommentEscaper` then writes every `-`, `<`, `>` and `&` as `\u002d`,
`\u003c`, `\u003e` and `\u0026`, so no `-->`, `--!>`, `<!--` or `</script>`
can occur in it; U+2028 and U+2029 stay as they are, harmless in a comment
that `JSON.parse` reads.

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
Range a view type that holds only what the block shows. A body that reads the
server (the request, the session, a call the translator cannot run) is never a
block either. `//templstack:static` keeps a block, and any block that would
render it, on the server; it does not keep markup out of a page's view, which is
public: for that use `//templstack:server` or a package behind middleware.
Misspelt before an `if`, `for` or `switch` (white space after the slashes or
around the colon, a block comment, punctuation other than `-` or `_` right after
the word, as in `//templstack:static: reason`) it is an error of generation, not a
public block. Without its colon (`//templstack static`), in another letter case
(`//Templstack:static`) or with `-`, `_`, a letter or a digit right after the word
(`//templstack:static-reason`) it is a comment: nothing says so, and the block's code is public. Every
value a block writes is escaped as templ escapes it, URL attributes go through
`templ.URL`, and a body with `<script>` or `<style>` in any case, an
event-handler attribute, `srcdoc`, `srcset`, `style={ ... }`, a `class={ ... }`
item other than a string, `[]string`, `templ.KV(string, bool)` or
`templ.Classes` of those, or that stands inside `<svg>` or `<math>`, is never a
block.
[`internal/templgen/blockjs.go`, `blockpublic.go`, `browser/blockRender.js`]

A page's view (`docs/pageviews.md`) publishes the same for the whole page.
Its code, the module `view-X.js`, holds the markup and constants of every
branch of the page and of the components it calls: public for a package
outside guarded middleware, served through that middleware's chain for a
guarded one (`docs/middlewarecode.md`). It is served in development, for an
`ssr=false` page, and for every page with a view once the application calls
`ui.ServerNavigation(false)`; a navigation the browser renders then carries
the whole result of every resource the view reads (`docs/pageviews.md`,
"What a view publishes"). Put no secret in a page's markup, whatever branch
holds it, and return view types from resources. [`ui/view.go`,
`ui/pagedata.go`]

Your job: put nothing in page state that the visitor must not see; a signal that
holds a secret is a leak, even when no template shows it. Keep a value only the
server needs in a plain Go variable: inside a shard a `State` is written to the
page even when nothing reads it, and its next value is whatever the request
sends.

A reactive expression that reads a struct only through its fields
(`u.Name`) sends each field it reads alone; the struct's other fields,
unexported and tagged ones included, stay on the server. One that also uses
the struct as a value (passes it on, compares or copies it) sends the whole
struct, every field ("Field paths" in `docs/expressions.md`).
[`internal/transpile/path.go`]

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
note on what did not decode, quoting at most 40 characters of a text the client
sent), and 500 when the function panics. Of arguments that are malformed JSON, a
procedure's or a resource's, the note says only `the body is not a JSON array`.
In the rest of a resource request, in a shard or live connection request, and in
the object a procedure with `ui.Refreshes` gets, it gives malformed JSON as its
cause and offset; it quotes a well-formed shard instance or signal identity
whole, at most 67 characters. The stack of a failed page, procedure or shard is
logged as function and file:line, without argument values; the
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

The runtime sends calls, shard and resource requests and the development reload
stream to the origin its own script was loaded from; a `<base>` element in the
page, even one from user data, does not redirect them, and a call, shard or
resource request that would leave the page's origin fails instead of being sent
[`browser/procedure.js`: `serverUrl`, `post`]. A content security policy may add
`base-uri 'self'` as well.

Your job: a decoded argument has the right type, nothing more. Check its meaning
(length, range, whether this visitor may do this), as `greet` in `examples/procedures/greet.go`
does. There is no authentication. Everything a procedure returns goes to the
visitor. State kept in memory must be bounded, since anyone can call: the
session store of `examples/sessions` keeps at most 1000 sessions
[`examples/sessions/store.go`]. Shards are the same: every render again takes
its arguments and signal values from the browser (`docs/shards.md`).

Authentication in a page function or a layout does not cover procedures,
shards and resources: they are reached directly at `/_templstack/call/NAME`,
`/_templstack/shard/NAME` and `/_templstack/resource/NAME`, without the page,
its layouts or the routes.
Middleware does: put the check in `//templstack:middleware` of the directory
(`docs/securitymiddleware.md`), and a procedure, shard or resource created by code of that
directory's package is served behind it. One created outside every tree
package is served by no handler in a program with route trees (404; attach its
package, `docs/trees.md`), and is public in a program without trees; check the visitor inside its function, from cookies or headers
(`cx.Request()` in a procedure, `ui.Request(ctx)` in a shard's component; the
path there is the shard's, not the page's). A resource is such an endpoint too,
`/_templstack/resource/NAME` and a page's data request: its arguments are
input, its result travels whole, no rate limit (`docs/securityanswers.md`).

## Middleware

`docs/securitymiddleware.md`, "Middleware".

## Route trees and listeners

`docs/securitymiddleware.md`, "Route trees and listeners".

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

A route endpoint (`docs/endpoints.md`) answering a method other than GET, HEAD or
OPTIONS has the cross-origin check of procedures: a request a browser marks as
cross-site, or whose `Origin` differs from its `Host`, gets 403 unless
`ui.TrustOrigin` admitted its origin. Unlike a procedure or a shard, an endpoint
accepts a trusted origin's cross-site request: that is how another site of
yours calls it. Every other address of a route tree (a page, a path that
names no page, a method the endpoint does not take) refuses it before any
middleware, as a form post does. A client that is not a browser passes. `//templstack:handler POST open` turns it
off. No other check of procedures applies [`ui/route.go`]. GET, HEAD and OPTIONS
reach handlers from any site: an endpoint must not change state on a safe
method, and lists its methods in the directive rather than switching on the
method inside. One that upgrades a GET (WebSocket, event stream) asks
`ui.SameOrigin(r)` before upgrading and answers 403 when it is false: the
same rules for any method, a client with neither `Sec-Fetch-Site` nor
`Origin` (no browser) passing; the recipe is in `docs/endpoints.md`
[`ui/sameorigin.go`]. Your job: authentication (the check is no login), validation of
parameters and body, a size limit (`http.MaxBytesReader`), and the removal of
the temporary files of a multipart body it parses (`docs/endpoints.md`). An `open` endpoint takes forged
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
elements whose `src` resolves to its own URL (the query is ignored), and ignores
every marker and table without it, forged end comments included. It fails
closed: when those elements announce different tokens, or none, nothing is
bound. A page reached in place has its own token. The token is not logged. The
page region's comments (`<!--ts& TOKEN page-->`, `<!--/ts& TOKEN-->`,
`ui.PageRegion`) carry it too: visitor text cannot form a comment, and markup
without the token is no region, so content cannot move where the region a
navigation replaces begins or ends. The frame digest (`data-templstack-frame`)
leaves the token and the nonce out and covers the layouts' output and their
signals' values: a layout that renders anything else for the next page (another
visitor's name after a sign-in) gives another digest, and the body is replaced.
[`internal/render/token.go`, `ui/render.go`, `browser/bind.js`, `browser/ownScript.js`, `browser/signalTable.js`]

Your job:
- never write the token where a visitor's content can read it, and never serve
  one render to several visitors from a cache: they would share its token. Pages
  carry `Cache-Control: private, no-cache` unless the application sets its own,
  and every failure answer the framework writes is `no-store`;
- never let visitors supply `script` elements or their attributes;
- keep sanitizing user HTML: the token stops forged markers, not scripts or other markup;
- with a session cookie of your own, call `ui.SnapshotVisitor`, or a layout stays across a sign-out (`docs/layouts.md`, "The rule") and an old page acts for the next account (`docs/visitorcheck.md`).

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
- a style property name is lower case; a custom property is `--` then ASCII
  letters of either case, digits, `-` and `_` (case kept: `--cardId` and
  `--cardid` are two), so no `;`, `:`, space or quote can end the declaration;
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
users can write them or when they belong to another user than you or root,
judged where a symbolic link leads and where the link stands. It is hashed,
then run, by the path the link led to: a process of your own user could swap
it in between. The built stylesheet is served
from your own origin with `X-Content-Type-Options: nosniff`, so `style-src
'self'` covers it; a `rx.Style` with no reactive pair and daisyUI's `radial-progress`
and `countdown` write `style` attributes, which need `style-src-attr 'unsafe-inline'`.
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
refuses as `about:invalid#TemplFailedSanitizationURL`). The browser applies
the same two passes on an update, so it shows what the server renders for the
same value (not for `ping`, which templ does not sanitize as a URL); on the
first run it keeps what the server rendered. A reactive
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

`docs/securitystorage.md`, "Snapshots".

## Storage signals

`docs/securitystorage.md`, "Storage signals".

## URL state and path parameters

`docs/securityanswers.md`, "URL state" and "Path parameters".

## Pages of this application

`docs/securityanswers.md`, "Pages of this application".

## Messages and storage events

`docs/securityanswers.md`, "Messages and storage events".

## Development mode

`docs/securityanswers.md`, "Development mode".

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
  `-Token`, `-Redirect`, `-Stay`, `-Flash`, `-Refresh`, `-Refresh-Page`, `-Resources`, `-Emit`, `-Poll`, `-Digest`, `-Live`, `-View` and `-Attach` (same prefix),
  and `Vary` (page answers, redirects), `Retry-After` (the 503 of a server full of live connections),
  `Cache-Control`, `ETag`, `Content-Type`, `Accept-Ranges`, `Content-Encoding: gzip`, `Vary: Accept-Encoding` (serving the browser
  files), `Service-Worker-Allowed: /` (the service worker), `Location` (the clean-path redirect and redirects), `Allow`
  (405), `X-Accel-Buffering: no` and `X-Content-Type-Options: nosniff` (streams, live connections; the latter on error answers too,
  and on every file a `ui.Files` set serves, with `Cache-Control`, `ETag`, `Content-Type` from a fixed table, never sniffed,
  `.html` as `text/plain`, and `.svg` and `.xml` with `Content-Security-Policy: script-src 'none'`, added beside the
  application's own, so that one opened as a document runs no script: `docs/files.md`; not for user-supplied files)
  [`ui/`]; no other Content-Security-Policy, no frame options. No policy helper. When
  the render has a nonce (`templ.WithNonce`), `@ui.Scripts()` writes it on the
  framework's script element and on each of its `modulepreload` links (no `Link` header preload: it would carry
  no nonce), so the runtime loads under a nonce-based content security policy; the nonce's value does not change the head digest. What a
  strict policy needs, from reading `browser/` and `ui/`: the runtime is one
  module script from your own origin (`<script type="module"
  src="/_templstack/runtime-HASH/runtime.js">`) that imports, beside it, `exprs-X.js`, `navigate.js`,
  `pages-X.js` (by content: public, cached a year), `dev.js`, under `ServiceWorker` `workerRegister.js`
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
  (`docs/shardstate.md`); a page whose `<html>` element's inline handlers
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
  style object are not blocked: the runtime applies `rx.Style` that way,
  on elements with its marker only, when the page binds and on each change,
  and for such an element's new style in a shard answer, so `rx.Style` with
  at least one pair works from the moment the page is bound (unstyled
  before; `docs/reactivity.md`, "Style under a strict policy"). Avoid the
  other attributes, or add
  `style-src-attr 'unsafe-inline'`.
- Send one policy on every page: it is part of the head digest (`ui/head.go`),
  and a page with another one is loaded as a document, not shown in place.

## Cookies and sessions

`docs/securityforms.md`, "Cookies and sessions".

## Forms

`docs/securityforms.md`, "Forms".

## Requests of an older page

`docs/shards.md` [`ui/stale.go`, `browser/stale.js`].

- A procedure call, stream read, shard or resource request of a page rendered by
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
  builds refuse each other's pages (`docs/deploying.md`). A server
  that cannot read its executable warns once and builds from the browser's
  files only.
- A tab reloads at most twice within a minute for stale pages, whatever the
  builds (`sessionStorage`): neither a cache that keeps serving the old page
  nor a load balancer that alternates servers of two builds during a rolling
  deploy can make it reload in a loop; then its requests fail.

## Requests of another visitor's page

`docs/visitorcheck.md` [`ui/visitorcheck.go`, `browser/visitor.js`].

- A procedure call, a form in place, an upload hook or a one-shot stream of a
  page rendered for another visitor than the one signed in is answered 412,
  after the middleware and before anything is decoded or run. A shard, a
  resource, a restarting stream and the live connection are served with the
  rights of who is signed in, and marked. A page that got another visitor's
  content so sends no act at all, and the next page shown replaces it whole.
- It guards visitors against their own old page and is no access control: a
  request without the header is served.
- Your job: guards, and the check of each record in the function, as before; with
  a session cookie of your own, `ui.SnapshotVisitor` with one same name on every
  chain; `ui.RenewSession` for the same person only, never for who signs in or for
  an identity from elsewhere (a proxy's header) not compared with the session's: the
  old page would act for the new person. `ui.StartSession` over a session is another
  person's: end such a function with a redirect or `cx.RefreshPage`. A guard that
  calls `ui.SessionGone` refuses the request, never hands it on.

## Service worker

`docs/securitystorage.md`, "Service worker".

## Kept elements

`docs/shardstate.md`, "Kept elements and content from user data"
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

## Shard polling, timing, live shards and resources

`docs/shardoptions.md`, "Polling: load and sessions", `docs/liveshards.md`, "Who
may listen". `ui.Every` is at least 1 s; a poll or live refresh carries the
session cookie and passes the shard's middleware, so a store that extends a
session on each use keeps it alive; option words carry the page's token, so
data cannot add a poll. A live connection keeps a name only past its tree
check and middleware; frames of live shards and resources carry names, never
content (server events and streams do). A live resource's frame
makes each page ask its endpoint again, with the visitor's session, through
its middleware (`docs/resources.md`, "Live", "Security").
Content of one visitor takes `ui.Audience`, and
`ui.InvalidateFor` frames only that audience's connections: other visitors
learn nothing, not even the timing, except at the bound: a shard keeps at
most 100 000 generations of its audiences, and its other pages can tell
when that bound was reached, once per 100 000 fresh audiences. Call
`ui.InvalidateFor` only for audiences that exist, never for a string a
visitor chose. The audience comes from `fn` on the server, never from the
browser; generations are random, so their gaps count no one's
invalidations. Without `ui.Audience`, every listener learns when it changed.

## Redirects, failures, paths and error reports

`docs/securityanswers.md`: "Redirect destinations", "Failing with a status",
"Path rules" and "Error reports".
