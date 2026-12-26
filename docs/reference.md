# Reference

The names an author or operator meets, one line each, with the guide that
explains them. Every entry was checked against the code.

## Headers

| Name | Meaning |
| --- | --- |
| `X-Templstack-Page: BUILD` | response: a page the framework rendered, for `GET` and `HEAD`, with `Vary: X-Templstack-Navigate`; `docs/navigation.md`. Request: the build of the page on every request the runtime makes with `X-Templstack-Request: 1`; another build is answered 412 with the server's build, and the page reloads once; `docs/shards.md` |
| `X-Templstack-Request: 1` | request: required on procedure calls, shard requests, resource requests and page data requests; `docs/server.md` |
| `X-Templstack-Data: 1` | request, on a `POST` to a page's URL, ignored unless `ui.ServerNavigation(false)` or the page is `ssr=false`: the page data request, `[[NAME, ARGS],...]` (1 to 32 reads), answered by a route tree's page with a view (else 404) with the resource endpoint's items and nothing of the page: a batch of endpoint calls, behind the checks of a resource request, the page's middleware, then each resource's own run against its endpoint's request; `docs/pageviews.md` |
| `X-Templstack-Frame`, `X-Templstack-Visitor` | request, beside `X-Templstack-Data: 1` and `X-Templstack-Navigate: 1`: a view navigation, with the frame digest and the visitor's tag of the page on screen; answered for a page whose view `pages.js` names, else as the page data request; `docs/pageviews.md` |
| `X-Templstack-View: 1` | response of a view navigation: the page's layouts around an empty page region and the reads' results, which the view fills; without it, the page as its `GET` navigation answers it; `docs/pageviews.md` |
| `X-Templstack-Token` | response of a shard request: the token of that render; `docs/security.md` |
| `X-Templstack-Navigate: 1` | request: the runtime's fetch of a page, sent with `Accept: text/html` so that an error answers with the error page (`docs/errorpage.md`); a page that redirects answers it with 204 and `X-Templstack-Redirect` in place of a 3xx, and a page answers without the module preload links; `docs/navigation.md`, `docs/redirects.md` |
| `X-Templstack-Head: DIGEST` | request, beside `X-Templstack-Navigate: 1` (a view navigation's too): the head digest of the page on screen. A page that rendered with 200 and another digest, or none (`csr=false`), is answered `204 No Content` with `X-Templstack-Page` and `Cache-Control: no-store`, no body, none of the render's cookies but those of `ui.OncePerRequest` and no deletion of the flash: the runtime loads the address as a document. An error page, a failure, a redirect and a prefetch are answered as without it; it never changes what a visitor may read; `docs/navigation.md` |
| `X-Templstack-Emit` | response of a procedure call, status 200 or 204: the events `cx.Emit` sent, `[["name","detail"],...]`; `docs/server.md` |
| `X-Templstack-Prefetch: 1` | request, beside `X-Templstack-Navigate: 1`: a page fetched ahead, on press by default, which a click may use or never; a server may leave it out of its analytics, not of its page views (most mouse clicks use one), and must answer it as any page fetch; `docs/navigation.md` |
| `X-Templstack-Refresh: NAME,NAME` | response of a successful procedure call: the shards `cx.Refresh` named, which the browser renders again; those of `ui.Refreshes` whose render the answer carries too; `docs/shards.md`, `docs/singleflight.md` |
| `X-Templstack-Refresh-Page: 1` | response of a successful procedure call, or the stay answer of a form submission of the runtime: `cx.RefreshPage` asks the browser to refresh the page in place, instead of the shards the answer names; `docs/refresh.md` |
| `X-Templstack-Resources: NAME,NAME` | response of a successful procedure call, or the stay answer of a form submission of the runtime: the resources `cx.Refresh` named, which the browser asks for again for every set of arguments the page shows that the answer does not carry (`ui.Refreshes`): a call's answer `{"result": ..., "shards": [...], "resources": [...], "live": [[NAME, GEN],...]}`, `live` the generation of each live resource that rode, read before its reads, each member only when it carries something; `docs/resources.md`, `docs/singleflight.md` |
| `X-Templstack-Poll: MS` | response of a shard request, 200 or unchanged 204: the wait before the next poll that `ui.PollIn` asked for, 0 (stop) or 1000 to 86400000; `docs/shardoptions.md` |
| `X-Templstack-Digest` | response of a successful shard request: the digest of its content, 22 characters of base64url. Request: the digest of the content the page shows, sent while the instance's values are those it was rendered for; the same digest is answered 204 without a body; `docs/shards.md` |
| `X-Templstack-Redirect` | response, status 204: the destination of a redirect, for a page fetched with `X-Templstack-Navigate: 1`, a procedure call, a shard or resource request or a form submission; `docs/serveranswers.md` |
| `X-Templstack-Live: reconnect` | response, any status, whose request started a session (`ui.StartSession`) or ended one it carried (`ui.EndSession`): the page makes its live connection again, which keeps the audience it started with; not acted on for the live connection's own answer; the other live connections of the session the request carried, in this process, get `["reconnect"]`; `docs/liveshards.md`, "Audiences" |
| `X-Templstack-Attach` | request of a stream declared with `ui.Restart`: `CONN.ID`, the page's live connection and the stream's id, from 1 to 2^31 - 1; its values then arrive on the connection. Response: `attached` (200, empty body), or with 409 `stale` (connection unknown, ended or of another session) or `full` (32 streams); `docs/streams.md`, `docs/liveshards.md` |
| `X-Templstack-Stay` | response of a form submission of the runtime, status 204: `1` after `cx.Stay()`, `keep` after `cx.Stay(ui.KeepValues)`; the page stays; status 200 `application/json` `{"shards": [...], "resources": [...], "live": [[NAME, GEN],...]}` when it carries the render of shards or the results of resources (`ui.Refreshes`, `docs/singleflight.md`), `live` the generations of the live resources among them, each member only when it carries something; `docs/forms.md` |
| `X-Templstack-Values: 1 PATH ...` | request, a form submission of the runtime: a 422 answers with what was sent too, member `o` beside `errors`, as the table of a 422 page; the paths are those of the names a password input of the form had, which its sensitive fields do not name, left out of it; `docs/forms.md` |
| `X-Templstack-Flash` | response of a procedure call or a form submission of the runtime, status 2xx or 422, that does not redirect: the flash of `ui.Flash`: `kind:text` form-encoded as Go's `url.QueryEscape` writes it (a space as `+`, every byte but `A-Z a-z 0-9 - _ . ~` as `%XX`); the runtime decodes it and dispatches `templstack:flash` with `detail: { kind, text }`, which a page script reads instead of the header; `docs/sessions.md` |

## Attributes and markers

| Name | Meaning |
| --- | --- |
| `data-templstack-token` | on the script element: this render's token; `docs/security.md` |
| `data-templstack` | on the `html` element: `ready` once the page reacts to input, when `templstack:ready` fires on the document; `docs/navigation.md`, `docs/files.md` |
| `data-templstack-build` | on the script element: the build; `docs/navigation.md` |
| `data-templstack-head` | on the script element: digest of the head; `docs/navigation.md` |
| `data-templstack-frame` | on the script element of a page with layouts: digest of everything outside its head and page region; equal on two pages, a navigation replaces the page region alone; `docs/layouts.md` |
| `data-templstack-frameparts` | on the script element, in development only, beside `data-templstack-frame`: the frame's parts, by which the console names the first part that differs when a navigation replaces the body; `docs/layouts.md` |
| `data-templstack-exprs`, `data-templstack-pages` | on the script element: the content names of the two code files, `exprs-X.js` and `pages-X.js`, that the runtime loads; `docs/middleware.md` |
| `data-templstack-dev` | on the script element with `TEMPLSTACK_DEV=1`: the start; `docs/dev.md` |
| `data-templstack-timecap` | on the script element, in a test only, while `uitest.CapTimeLimits` is on: the longest wait of a request's time limit, in milliseconds; never written in production; `docs/testingfeatures.md` |
| `data-templstack-worker` | on the script element of a page under the tree's `ServiceWorker`: the runtime registers the service worker; `docs/serviceworker.md` |
| `data-templstack-visitor` | on the script element of a page with a session (or a name `ui.SnapshotVisitor` gave): the visitor's tag, under which the runtime keeps snapshots and by which it decides that a layout stays on screen and whether the layout's live shards and `LiveState` values leave the frame comparison; `docs/securitystorage.md`, "Snapshots", `docs/layouts.md` |
| `data-templstack-flashed` | on the script element of a page whose render showed a flash (`ui.Flashed`): the next navigation from it is fetched and replaces the body, so the flash goes; `docs/sessions.md`, `docs/layouts.md` |
| `data-templstack-reload` | on a link or ancestor: always a normal load; `docs/navigation.md` |
| `data-templstack-replace` | on a link, GET form or ancestor: the navigation in place replaces the current entry; `docs/navigation.md` |
| `data-templstack-noscroll` | on a link, GET form or ancestor: the destination keeps the scroll position; `docs/navigation.md` |
| `data-templstack-preload` | `hover`, `visible` or `off`: prefetch; without it a link is fetched on press, `off` stops that too; `docs/navigation.md` |
| `data-templstack-navigation` | set by the runtime on the `html` element for every swap of a navigation in place, with or without a view transition: `forward` or `back`, and `same` beside it on the path already shown; removed after the first frame (200 ms without one) or when the transition has finished; `docs/transitions.md`, "Without a view transition" |
| `data-templstack-pending` | set by the runtime: on the link being followed in place, and on the `html` element once a navigation in place has lasted 200 ms; `docs/navigation.md` |
| `data-templstack-stored` | set by the runtime on the `html` element once a page is bound, after it read storage signals (`LocalStorage`, `SessionStorage`): CSS hides until then what would show the server's initial value; `docs/storedstate.md` |
| `data-templstack-busy` | set by the runtime on the `html` element once procedure calls, streams, shard or resource requests or form submissions have been under way without a break for 200 ms, removed when none is; not for a shard's poll (`Every`) or live refresh, a live connection, or the first load of a deferred or lazy shard, nor for a navigation in place (`data-templstack-pending`); see below |
| `data-templstack-current` | `exact`, `prefix` or `off` on a link or ancestor: how links to the page on screen get `aria-current`; `docs/currentlinks.md` |
| `aria-current="page"` | set by the runtime on links to the page on screen (a link with a query only where the address holds its pairs), unless the link has `aria-current` already; `docs/currentlinks.md` |
| `data-templstack-transition` | on `html`, a link, a form or an ancestor: navigations in place run in a view transition of type `forward` or `back`, with `same` beside it on the path already shown; on an element around a shard (not `html`): its updates, of type `shard`; `off` wins; `paths` starts none for a navigation within the path already shown; `docs/transitions.md` |
| `data-templstack-keep` | written by `{ Keep()... }` (the render's token) or `{ Keep("class", ...)... }` (the token, then the names; package `rx`) on an element with an `id` or `data-templstack-key`: the whole element, or those attributes, keep the visitor's version when a shard or a block (its rows too) renders again or a navigation in place leads to a page that marks the same element; a mark without the token of its render is ignored; `docs/shards.md`, `docs/scripts.md` ("What a block keeps when it renders again"), `docs/navigation.md` |
| `data-templstack-key` | on an element in a shard: its key among its siblings when the shard renders again (else its `id`); `docs/shards.md` |
| `data-templstack-live` | set by the runtime on the `html` element of a page that holds a live connection (live shards, server events, restarting streams): `connecting`, `open`, or the cause of the last end, `reconnect`, `hidden`, `shutdown`, `lost`, `capped` or `refused`: the documented signal of the connection's state for styles and scripts, with no event; `docs/liveshards.md` |

The binding markers, the `data-ts-*` attributes and the comment markers such as
`<!--ts$ ...-->` (`ts` for templstack), are an implementation detail: do not
write them by hand. The head region's comments, `<!--ts^ TOKEN-->` and
`<!--/ts^ TOKEN-->`, hold the page's title and descriptive metadata
(`docs/navigation.md`); a block's comments, `<!--ts% TOKEN REF PAYLOAD-->` and
`<!--/ts% TOKEN-->` (`<!--/ts% TOKEN STATES-->` when its body declares state),
hold an `if`, `for` or `switch` the browser renders again (`docs/structure.md`);
a list's, `<!--ts%r TOKEN -->` and `<!--/ts%r TOKEN-->`, the rows of one of its
loops that it renders again one by one (`docs/structure.md`); the page
region's, `<!--ts& TOKEN page-->` and `<!--/ts& TOKEN-->`, bound the page
inside its layouts (`docs/layouts.md`). The fields of a shard's start comment and their order
(`every=`, `live=`) are not an interface either: tests assert on content.

`data-templstack-busy` is for CSS, as `data-templstack-pending` is. It
counts the time the page has been busy without a break, not the time of one
request: a request that ends within 200 ms with none other under way never
shows it, but a chain of overlapping short requests that lasts 200 ms does,
and requests that overlap keep it on. A request answered with a redirect
hands over to the navigation's own mark: the busy mark goes in the same task
as `data-templstack-pending` appears on the `html` element, or when the
navigation ends sooner.
A stream counts from its start until it ends, so a long-lived stream keeps
the mark on, except one declared with `ui.Restart`, which counts only while
it connects (`docs/streams.md`): an application that streams for a long time styles accordingly
(for example `html[data-templstack-busy]:not(:has(.live-feed))`). A thin bar
at the top of the page:

```css
html[data-templstack-busy]::before {
  content: "";
  position: fixed;
  inset: 0 0 auto 0;
  height: 3px;
  background: royalblue;
  z-index: 1000;
}
```

## Paths below `/_templstack/`

These paths are not an interface: a framework version may rename or drop any
of them. Load the runtime with `@ui.Scripts()`. Each answers under its plain
spelling only: the route tree's handler redirects another percent-encoding,
and `ui.Assets()` answers it with 404 (`docs/routing.md`, Requests).

| Path | Meaning |
| --- | --- |
| `runtime-HASH/NAME` | the runtime directory, which `@ui.Scripts()` loads: HASH names the runtime's modules (24 hexadecimal digits, the same in every mode and in every build of one framework version); its modules are cached for a year (`Cache-Control: public, max-age=31536000, immutable`); `exprs.js` and `pages.js` there are those of the plain paths, revalidated; another HASH, a deeper path or an unknown name answers 404 with `Cache-Control: no-store` |
| `runtime-HASH/exprs-X.js`, `runtime-HASH/pages-X.js` | the handler's `exprs.js` and `pages.js` under the names a page loads them by (X: the first 24 hexadecimal digits of the SHA-256 of the file, its ETag), cached for a year like the modules; an X of other content (an older build's, another tree's) answers 404 with `no-store`; a `ui.Page` mounted outside the tree's handler, in a program with trees, loads the plain names instead |
| `runtime-HASH/code-ID.js` | `GET`: the code of the packages behind a directory's middleware, unless the middleware is marked `publiccode` (ID: 24 hexadecimal digits of the SHA-256 of the directory's import path), only through that directory's whole chain; `Cache-Control: private, no-cache` (a `no-store` the middleware set stays); `ui.CodeRequest(r)` tells such a request; a name of no module of the handler's tree answers 404 with `no-store`; `docs/middleware.md`, Code behind middleware |
| `runtime-HASH/view-X.js` | the view of a page, with `TEMPLSTACK_DEV=1`, `ui.ServerNavigation(false)` or for an `ssr=false` page's view, else 404 with `no-store`: of a package outside guarded middleware, public and immutable once views navigate (X: 24 hexadecimal digits of the SHA-256 of the module); of a guarded one, through that chain, `Cache-Control: private, no-cache`, revalidated by its ETag (X: of the directory and the view's key, as a code module's: no hash of its text); with `TEMPLSTACK_DEV=1` alone every view is served `private, no-cache`; `docs/pageviews.md` |
| `runtime-HASH/recover.js` | a classic script, cached for a year like the modules, that `@ui.Scripts()` writes deferred before the runtime's element, but in the answer to a POST: it reloads the page once when the runtime fails to load; `docs/navigation.md` |
| `runtime.js` and the other modules | the browser runtime, from `browser/`, revalidated on every use |
| `exprs.js` | the JavaScript of the reactive expressions the handler's route tree serves, but those behind middleware not marked `publiccode`, which are in code modules (`docs/trees.md`, "What a handler serves"); in a program without trees every one; `docs/security.md` |
| `pages.js` | the page list of the handler's route tree for navigation, with `!` entries for paths never a page; `docs/navigation.md`; `export const views` (with `ui.ServerNavigation(false)`, else only the `ssr=false` pages' views), `export const slash = true` after it for a tree whose addresses end in a slash, and `export const csr`, the patterns of the `ssr=false` pages, absent when none; `docs/pageviews.md` |
| `call/NAME` | `POST`: procedure NAME; `docs/server.md` |
| `shard/NAME` | `POST`: shard NAME renders again; `docs/shards.md` |
| `resource/NAME` | `POST`: resource NAME for 1 to 32 argument sets, `[[ARGS...],...]`, answered `[[TYPE, VALUE] or [STATUS],...]`; `docs/resources.md` |
| `live` | `POST`: the live connection of a visible page with live shards, live resources, server event handlers or restarting streams, answered by `application/x-ndjson` frames (`["resource", NAME, GEN]` for a live resource; the open and names frames end with the live resources kept when the body listed `resources`); `docs/liveshards.md`, `docs/resources.md` |
| `live/detach` | `POST` `{"conn": CONN, "streams": [ID]}`: stops attached streams of that connection, 204; `docs/liveshards.md` |
| `live/names` | `POST` `{"conn": CONN, "token": TOKEN, "shards": {...}, "resources": {...}, "events": [...]}`: changes that connection's names in place, each checked as at its start; 204 and a `names` frame with TOKEN on the connection, 409 for a connection unknown, ended, of another session or with an update under way; `docs/liveshards.md` |
| `stream/NAME` | `POST`: stream NAME, answered by `application/x-ndjson` frames; `docs/server.md` |
| `dev/events` | event stream, only with `TEMPLSTACK_DEV=1`; `docs/dev.md` |
| `styles-HASH.css` | the built stylesheet, cached for a year; another `HASH` answers 404; `docs/styles.md` |
| `styles.css` | the built stylesheet, revalidated; the link `@ui.Styles()` writes with `TEMPLSTACK_DEV=1`; `docs/styles.md` |
| `serviceWorker.js` | the service worker, scope `/` (`Service-Worker-Allowed: /`): under the tree's `ServiceWorker` (`ui.ServiceWorker` without trees) the built-in one or `Worker.Source` after a line naming the build; without it a worker that deletes the site's caches and unregisters; `docs/serviceworker.md` |
| `serviceWorkerBuild.js` | under the tree's `ServiceWorker` (`ui.ServiceWorker` without trees) only: `version`, `buildFiles` (the stylesheet, the tree's own `exprs-X.js` and `pages-X.js`), `publicFiles`, `network` (`Worker.Network`: paths the worker leaves to the network, such as a page that answers `Clear-Site-Data`), `runtimeFiles` (the runtime's modules, never a code module), `integrity`; `docs/serviceworker.md` |

A submission in place of a form declared with `ui.Refreshes` adds the pair
`_shards` to its body, the requests of the shards' instances, and
`_resources`, the resources' sets the page shows (`docs/singleflight.md`);
a field's name never starts with `_`.
A form's submission is a `POST` to its page's own URL with `_form` (and
`_key` for an instance), or, for a form declared with `ui.Action(path)`, to
`path` with them from every page, served at `path`'s path alone (404 as an
unknown name elsewhere; its marker and its descriptor end with the time
limit, `0` for the default, then `path`; `docs/forms.md`, "One address on
every page"); the hooks of direct uploads add
`_upload=begin|sign|complete|abort` with a JSON body, so `_upload` is a
reserved query name of a form's address (`docs/directuploads.md`).

An application's own files are not below `/_templstack/`: a `ui.Files` set
mounted at its own path PATH (ending in `/`) answers `PATH + HASH/NAME`
(HASH: 24 hexadecimal digits over the whole set's content; `Cache-Control:
public, max-age=31536000, immutable`; another HASH answers 404 with
`no-store`) and `PATH + NAME` (revalidated); `docs/files.md`.

The modules, `exprs.js`, `pages.js`, the code modules and the stylesheet are sent gzip-compressed,
with `Content-Encoding: gzip` and `Vary: Accept-Encoding`, to a browser whose
`Accept-Encoding` accepts gzip, unless compressing would make the file longer;
the compressed answer's ETag is the SHA-256 of the compressed bytes. The two
service worker files are sent as they are. Each file is compressed once, when it
is first asked for, and one at a time in the whole program: a browser that asks
for every module right after a start raises the program's memory by about 1 MB,
the one compressor, which is freed later, and by the compressed copies, which
are kept.
The modules are served from the program's own embedded bytes: only their
compressed copies are kept on the heap.

A CDN or proxy rule may cache `runtime-HASH/` for long, `exprs-X.js` and
`pages-X.js` there included, but must leave `no-cache` on its plain
`exprs.js` and `pages.js`, which change with every build, must never cache
its `code-ID.js` modules and guarded `view-X.js` (private, served per visitor through middleware),
and must not cache its 404s. These files are served before the mux, so no
directory middleware runs for them; a wrapper around `Handler()` that matched
the path `.../exprs.js` no longer sees a page's request for it. Any deploy
behind a load balancer needs session affinity or a cut-over
(`docs/serviceworker.md`, Updates and deploys).

## Environment

- `TEMPLSTACK_DEV=1`: development mode, set by `templstack dev`; never in production.
  Cookies then have neither `Secure` nor the `__Host-` prefix (`docs/sessions.md`).
- `TEMPLSTACK_DEV_HOSTS`: comma-separated host names that development mode also serves.
- `TEMPL_DEV_MODE`: the development loop removes it from the application's
  environment (`docs/dev.md`).
- `TEMPLSTACK_PAGEMATCH`: only for the repository's own tests.
- `TEMPLSTACK_TAILWIND`: an installed Tailwind CSS compiler (path or name in
  `PATH`) used instead of the download (`docs/styles.md`).
- `TEMPLSTACK_TAILWIND_SHA256`: the SHA-256 of that compiler when it is not
  the pinned release.

## Directives

Each stands in the comment block above a declaration (`docs/routing.md`),
but for `//templstack:static`. In a route tree, a comment that starts with
`//templstack:` and another word is an error of `templstack generate`
(`unknown directive //templstack:WORD`).

| Directive | Words |
| --- | --- |
| `//templstack:page` | none, `root` or `bare`, and none, `ssr=false` or `csr=false` (the page mode, `docs/pageviews.md`), in any order |
| `//templstack:server` | its reason, free words, optional (`todo:` starts the one `-mark` writes); beside `//templstack:page`, or above the package clause for that directory's pages: no view (`docs/pageviews.md`); a page that is not universal needs it (`docs/structure.md`, "The universal rule"); in the doc comment of a component: the browser never renders it, and a universal page that calls it stops |
| `//templstack:layout` | none, `root` or `bare` |
| `//templstack:error` | none; `func(status int)` |
| `//templstack:param NAME TYPE` | a line of its own, in a file of the directory |
| `//templstack:attach IMPORTPATH...` | one or more import paths; above the package clause of a file every build includes: the packages, and those below them, belong to the tree behind the directory's middleware (`docs/trees.md`) |
| `//templstack:group` | none; above the package clause |
| `//templstack:handler` | `METHODS [open]`: upper-case methods, `open` last: `POST open` |
| `//templstack:links` | none; above the package clause of a package without pages, which gets `links_templstack.go` |
| `//templstack:slash` | none; above the package clause of a file of the root package, once per tree: the tree's page addresses end in `/`, the other form answers 308 (`docs/routing.md`, Trailing slash) |
| `//templstack:static` | none; inside a template, alone on the line before an `if`, `for` or `switch`: the structure is rendered once, on the server (`docs/structure.md`, "Opt-out") |
| `//templstack:middleware` | none, or `publiccode`; above `func(next http.Handler) http.Handler`, one per directory: runs before what the directory and those below serve, the code module of their packages included; `publiccode` leaves their code in the public `exprs.js` (no module) for a middleware that guards nothing, refused below a middleware that guards code (`docs/middleware.md`, Code behind middleware) |

## `templstack generate -explain`

After generating, prints for each route tree one line per page, sorted by
pattern, `PATTERN  COMPONENT  MODE`: `SSR+CSR` for a page whose view navigates
in the browser (`docs/pageviews.md`), `SSR+CSR; CSR navigation through the
server: WHY` for one whose view navigates through the server, `CSR,
ssr=false: the browser renders the first load`, `SSR, csr=false: no runtime`,
or `SSR: WHAT (at FILE:L:C)`, the first thing that keeps it rendered by the
server only (`SSR: //templstack:server REASON` for a marked page); then `pages: N;
SSR+CSR: N (N navigate through the server); ssr=false: N; csr=false: N;
server: N (views navigate after ui.ServerNavigation(false) only); marked
//templstack:server: N (todo: N); not universal: N`. After every tree:
`universal rule: N of N pages universal; N marked //templstack:server (N
todo); N not universal; components marked //templstack:server: N`.
Under a navigable page, one line per resource read its view evaluates
itself: `note: the view reads R (at FILE:L:C): its whole result and every
branch that depends on it reach the browser on a navigation`. The stops beyond a
block's (`docs/structure.md`): `//templstack:server`; `a page function written
in Go`; `parameter X has type T,
whose UnmarshalText runs only on the server`; `parameter X is optional (*T):
a view's optional parameter has type *string`; `parameter X has type T; a view
takes string, int, []string or *string`; `reads X, a package variable: the browser has no value for it; use
a constant, a parameter or a resource`; `uses X, a T, which a page view cannot hold yet`;
`holds the shard X, whose declaration the generator cannot read: declare it
in its package as var X = ui.NewShardN("name", Component, options), or assign
it so once in a func init`;
`multiplies floating-point values: a page's view does not change the Go of the
page`; `the view builder failed here (a defect: please report): ...`.
Under each page, one line per render key its template declares
(`docs/urlstate.md`, "Render keys"): `render key "KEY" (at FILE:L:C): USE
(at FILE:L:C): a link, a GET form, a history move or a write that changes it
renders the page again`, USE being the use the browser does not follow as written
and what it is (`page.Get(), a read in a statement`; `v.Get() in Results,
the seed of State shown`; `an argument of helper F`; `an argument of
component C`; `the seed of State shown, through d, a Derived of it`; `given
to C, which the generator does not read (...)`; `a read in a block that
stops, which the server alone renders`); the keys of a component that is no
page are under its line in the section of its package. Below a key, `note: ...` with the way out where there is one (`seed it with
q.Peek()`; a component the generator does not read), then one line per write of
it, in the template, in a component of the package it is given to, or in a
layout or a page of the chain that shares it through a handle: `note: WRITE (at
FILE:L:C) writes the render key "KEY": the page is rendered again, COST, at
most one a second`, WRITE as written (`q.Set`, `Bind(q)`). COST is `one request
per change: for the page, or, under ui.ServerNavigation(false), for its data,
which its view renders` for an `SSR+CSR` page, `by its view: one data request
per change` for an ssr=false one, `by the server: one page request per change`
for any other, and `one request per change (where its page is shown in place,
...)` for a component. `; with its layouts, by the server, every State starting
again, when the change alters what a layout renders from the key other than
through a text, an attribute or an input that follows it` comes after it where
a layout around the page reads the key in Go, in a block, as a shard's or a
resource's argument, in a select or a textarea, or gives it to a component the
generator does not read (`docs/urlstate.md`, "A layout and a change of its
key"); a layout's component that calls `Use` itself is not seen. `; Bind(q,
Lazy) renders on Enter or blur` follows a field that writes as the visitor types, `; it renders on change` a
select, a checkbox or a radio button. A csr=false page has none. Every run prints,
after each package with render keys, `DIR: note: N keys of URL state in N
templates are render keys: a link, a GET form, a history move or a write that
changes one renders the whole page again; templstack generate -explain lists
each with the use that makes it one` on standard error; the exit status and
the warnings stay.

`-explain=all` lists, under each page, every stop instead of the first, and its render keys:
`CLASS  WHAT (at FILE:L:C)`, with `in A > B` for a stop in the body of a
component of another file or package of the module the page calls (each
followed once; one of another module is not; the arguments and children of
a call that stops are followed too, marked pages as others), then, per tree,
`pages with a view: N of N; marked: N (todo: N)` and on how many pages each
class stands. `-explain=all -json` prints one JSON object per page instead:
`tree`, `pattern`, `component`, `verdict`, `reason` (the words after the
page's `//templstack:server`) and `stops`, each with `class`, `text`,
`file`, `line`, `col`, `calls` (the component a call names) and `under`,
and, for a page with render keys, `renderKeys`, each with `key`, `file`,
`line`, `col`, `use`, `useFile`, `useLine`, `useCol`, `advice` (the way out,
where there is one) and, for one that is written, `writes`, each with `write`, `file`, `line` and `col`, and
`inLayout` true where a layout reads the key so that its frame counts it. `-json` without `-explain=all` is a usage error (exit status 2, nothing
generated). Names, reasons and messages are printed with control characters as
`\u00XX` and invalid bytes as `\xXX` (`docs/dev.md`). The classes are in `internal/templgen/pagestops.go`: `callee` (a
call of a component of another file or package whose body stops; the
callee's own stops are listed below it), `goComponent` (a component written
in Go), `unresolved` (its package does not generate), `guarded` (behind
middleware the caller is not behind), `uiHead` (`ui.Scripts` or `ui.Styles`
in a block), `headBlock` (`ui.Head` in a block), `headChild` (a child of `ui.Head`
the server refuses, a key that is not a constant, a reactive value), `shard`
(a placement in a block), `shardDecl` (a shard whose declaration the
generator cannot read), `eventName` (a server event whose name the
generator cannot read), `shardFallback`, `query`, `storage` and `snapshot`
(declared in a block), `csrFalse` (a csr=false page, which has no view),
among others; `docs/migration.md`, section 2, lists every class with what
stops it and what to write instead. Stops in the arguments
of a call of a component of another file are listed too.

After the route trees, `-explain` prints a section per package generated,
whether blocks and views of other files and packages render each of its
components in the browser:

```
components of example.com/app/kit
Badge  browser
Greet  server: has an expression the browser cannot run: ... (at kit/kit.templ:29:7)
Names  browser (views only: has a block)
components rendered in the browser: 5 of 6
```

## `templstack generate -mark`

`templstack generate -mark [directory...]` generates in memory, and when
the only problems are pages that break the universal rule
(`docs/structure.md`), writes `//templstack:server todo: CLASSES` on the
line above each such page's declaration (`templ Name(` or `func Name(`),
CLASSES being the page's stop classes in source order (`goPage` for a page
written in Go). It prints `marked FILE:LINE NAME: todo: CLASSES` per page and
`templstack: marked N pages; generating again`, then generates as
`templstack generate` does, whose exit status it returns. Any other problem:
printed, exit status 1, no file edited. With `-explain` it is a usage error.

## Files the tools write

- `NAME_templ.go` beside each `NAME.templ`, and `routes_templstack.go` in the root of
  a route tree, which declares `Handler()`, `Serves(r)` (whether the tree has
  something of its own for r's path, `docs/routing.md`; with
  `ui.CanonicalPath(r)` of the request as received, the path it redirects r
  to (307; a navigation in place gets the redirect answer of
  `docs/redirects.md`), a router of the application's own stays in step with
  it) and
  `ServiceWorker(next, ui.Worker)` (`docs/serviceworker.md`): commit both (`docs/dev.md`).
- `forms_templstack.go` in each package other than a `main` with a
  component whose browser form builds: it registers each such form's
  fingerprint (`RegisterForms`). A block or a view that copied a component of
  another package records the fingerprint in its `RegisterUses`; start-up
  panics with "generate both packages in one run" when the two differ, so a
  markup change of a component with only its own package generated again is
  refused. A hand-written file of that name where the generator writes one
  is refused; elsewhere it is the application's. Commit it. Its old name,
  `templstack_forms_templ.go`, is removed by `templstack generate`.
- `.templstack/dev/app`, and `app.new` while building: `templstack dev`'s binary.
- `.templstack-*.tmp`: a file being written, gone after the rename.
- `styles_templstack.css` and `styles_templstack.go` in the root of a route tree
  with `styles/app.css`: commit both (`docs/styles.md`).
- `styles/daisyui.mjs` and `styles/daisyui-theme.mjs`: written by
  `templstack daisyui`; commit both.
- The Tailwind compiler in the user cache directory, below
  `templstack/tailwindcss-VERSION/`.

The `.gitignore` lines:

```
.templstack/
.templstack-*.tmp
```

## Packages

The API lines of the packages an application imports, and of the test package `ui/uitest`,
are in `docs/packages.md`. Each line names the guide that explains the name.

## Limits

| Limit | Value |
| --- | --- |
| request body, procedure or shard | 1 MiB, 1048576 bytes (`docs/server.md`) |
| shard instances a call or a submission in place carries | 16, rendered for one POST, which middleware that limits by request counts once; their ids and values are the visitor's (`browser/testdata/procedures.json`, `docs/singleflight.md`) |
| argument sets in one resource request | 32, each once, run in order with a Cx each; the body is limited as a procedure's (`docs/resources.md`) |
| resource sets a call or a submission in place carries | 32 in all, each once, of resources it declares with `ui.Refreshes`, run behind each resource's own middleware, once per resource (`browser/testdata/procedures.json`, `docs/singleflight.md`) |
| argument sets of a resource kept in the browser that no template shows | 256 per resource name, the oldest dropped first (`maxUnshown` of `browser/resource.js`) |
| elements and fields in one value | 100000 |
| nesting of slices and structs | 8 levels |
| signals in a shard's scope | 4096 |
| type descriptor, fields in a struct | 4096 bytes, 64 |
| history entries remembered | 200 |
| prefetch: delay, lifetime, pages kept | 80 ms, 30 s, 8 |
| prefetch: time in the viewport for `visible` | 200 ms |
| prefetches under way at once, `visible` ones per page | 2, 8 |
| redirect answers followed in one navigation | 10, then a document load |
| navigation in place before the `html` element is marked | 200 ms |
| requests under way before the `html` element is marked `data-templstack-busy` | 200 ms, without a break (`browser/busy.js`) |
| a navigation in place waits for the page's `on.Leave` handlers (the fetch too, with `on.BeforeFetch` or a held `templstack:leave`) | 2 s from the leave's start, then goes on (`browser/leave.js`) |
| an effect's runs in one update | 100, then it is stopped for that update |
| an effect's own changes in a row | 100, then one run per second |
| an effect's function still under way | reported after 30 s |
| a procedure call's wait for its answer, from its request's send until its body is read | 30 s, then `timeout` (`browser/policy.js`); `ui.TimeLimit` changes it per procedure, from 1 ms to 2^31-1 ms, `NoLimit` lifts it (`docs/timelimits.md`) |
| a shard request's wait, from its first send until its body is read and its code modules loaded, resends included; a resource request's, resends included | 30 s, then `timeout`; `ui.TimeLimit` changes it per shard or resource (`docs/timelimits.md`) |
| a form submission in place: the wait for its answer; with files, a body sent without upload progress | 30 s, `ui.TimeLimit` changes it per form; 60 s; then `timeout` (`docs/timelimits.md`) |
| a direct-upload hook's wait (`begin`, `sign`, `complete`); a code module a shard answer or start-up waits for; a page refresh's fetch and parse | 30 s, then `timeout`; 30 s, then `timeout`; 30 s, then a document load (`docs/timelimits.md`) |
| a stream: duration, values, bytes per frame | 5 min, 10000, 1 MiB (the maximum; `browser/testdata/procedures.json`); `NoLimit` lifts the first two |
| a stream's ping when idle | 15 s |
| a restarting stream's wait | 1 s doubled to 30 s, plus at most a tenth; 0 to 5 s after `["shutdown"]` |
| a stream frame's write deadline | 10 s |
| application events per answer, detail, header | 8, 256 bytes, 4096 bytes (`browser/testdata/procedures.json`) |
| the detail of `Dispatch`; the JSON text `DetailOf` reads | 64 KiB of UTF-8, else the handler fails; 65 536 characters, else the fallback (`dispatchedBytes`, `readUnits` of `browser/appEvents.js`) |
| a cookie's name, prefix included, and percent-encoded value together | 4000 bytes (`docs/sessions.md`) |
| a cookie's `Max-Age` | 400 days (`docs/sessions.md`) |
| a flash: kind, text, life of its cookie | 32 bytes of `a-z0-9-`, 1024 bytes of UTF-8, 60 s (`browser/testdata/flash.json`) |
| form submission: body, fields, name | 1 MiB, 1000, 256 bytes (`docs/formfields.md`) |
| rows of a form: indexes | 0 to 999 (`ui.FormRows`, `browser/testdata/forms.json`), from 0 without a gap (`docs/formrows.md`, "Rows") |
| form with a file field: body, text values, parts | 8 MiB or `ui.UploadLimit`, 1 MiB, 1000 (`browser/testdata/forms.json`) |
| file content kept in memory per submission, the rest in temporary files | 1 MiB (`docs/security.md`) |
| direct uploads: hook body, parts per file, `Ref`, URL, tag, sign batch, abort tokens, token size and life | 1 MiB, 10000, 1024 bytes, 8 KiB, 256 bytes, 100, 1000, 8 KiB, 24 h (`browser/testdata/direct.json`) |
| direct uploads in the browser: parts in flight, tries again, stall | 4, 3 (1, 2, 4 s apart), 60 s (`browser/testdata/direct.json`) |
| a shard's debounce | 1 ms to 10 s (`browser/testdata/shards.json`) |
| a shard's polling interval | 1 s to 24 h; after failures at most 8 times it |
| a wait `ui.PollIn` asks for | 0, or 1 s to 24 h, clamped (`pollMinMs`, `pollMaxMs` of `browser/testdata/shards.json`) |
| a live shard's generation in its marker, `live=GEN`, and a live resource's in the signal table's member `l`, `[NAME, GEN]` | 0 to 2^53 - 1 (`liveGenMax`) |
| live connections, names per connection (shards, resources and events together), body | 1000, 64 (`liveNames`), 64 KiB (`docs/liveshards.md`) |
| server events: a detail, frames queued per connection | 256 bytes, 64 (`liveQueued`; beyond, the connection ends as lost) (`docs/serverevents.md`) |
| attached streams per connection, a detach, a value line | 32 (`liveStreams`), 32 ids and 1 KiB, the stream frame limit and 32 bytes (`docs/streams.md`) |
| live frames: per shard or resource, a line, ping, maximum age | one per 100 ms (`liveFrameMs`), the same per audience, 4 KiB (`liveLineBytes`), 15 s, 10 min plus up to a tenth |
| updates of a live connection's names | one checked at a time, 409 beyond; the page waits 15 s for the answer (`docs/liveshards.md`, `namesWait` of `browser/live.js`) |
| a live shard's audience, generations of its audiences | 256 bytes, 100 000 per shard (`docs/liveshards.md`, "Audiences") |
| frame-caused shard requests under way per page | 4 (`liveRequests`) |
| wait after a lost live connection | 1 s doubling to 30 s or `Reconnect`'s bound (1 s to 30 s); early attempts one per second |
| a lazy shard's distance from the viewport when it loads | 200 px |
| URL state: a value, the write delay | 1024 bytes (`browser/testdata/limits.json`), 300 ms |
| snapshots: a record, records per tab | 65 536 characters, 50 (`browser/testdata/limits.json`) |
| storage signals: the JSON text of a key | 65 536 characters (`browser/testdata/limits.json`) |

The numbers of the rows for the request body and for elements, nesting, signals and the type descriptor are those of `browser/testdata/limits.json`; the single-flight rows' are those of `browser/testdata/procedures.json`.

## What stops

| Construct | Where and how |
| --- | --- |
| `{ v }` of a value whose type has a `Format(fmt.State, rune)` method | a page's view or block stops at generation: the server prints it through `fmt`, the browser cannot; `writes { v }, whose type T has no text the browser writes as fmt does` (`internal/templgen/blockjs.go`) |
| a reactive attribute named `srcdoc`, also with a prefix (`data-srcdoc`, `x:srcdoc`) | `templstack generate` where the element is known (`a reactive srcdoc would load a document the browser does not check`); `Attr` panics at run time (`internal/templgen/check.go` `attrProblem`, `rx/ref/forms.go` `checkAttrName`) |
| a reactive attribute name that is no attribute name (a space, control character, quote, backtick, `<`, `>`, `/`, `=` or `&`) | `it is no attribute name` at generation; `Attr` panics at run time (`rx: ... is not a valid attribute name`) |
| a handler or trigger option that holds a comma | refused, in a block at generation and elsewhere by a panic of `rx/ref` naming the event: `option "a,b" is not one option`; joined, it would stand as two options (`internal/render/options.go`) |
| a trigger name that is none | refused the same way: `unknown trigger "name"` (`internal/render/options.go`) |
| a component of another package whose code middleware guards (a static one too) called by a block or a page's view whose requests that middleware does not guard | the block stays on the server, the page has no view (class `guardedCode`): `calls X of the package P, whose code is behind the middleware of M, ...: its markup would be public; mark the page //templstack:server REASON to render it on the server only, move the component to a package outside that middleware, or put this package behind it` (`internal/templgen/guards.go`); the server renders it anywhere |
| `<script>` in a block or a page's view (any type; inside `ui.Head`, a data block of type `application/ld+json` or `application/json` has its own message) | the block or the page's view stops at generation (class `script`): `writes a <script> element`; `ui.Head` with a data block: `calls ui.Head with <script type="application/ld+json">, a data block; put it in the page's body: ...`, and the same refusal at render. Structured data: the resource returns the whole element, the page writes `@templ.Raw(p.LD)` in its body (`docs/migrationrecipes.md`, 3.21 "Structured data (JSON-LD)") |
| `<input type="password" { f.Field(path)... }>` whose path or form's input type the generator cannot follow (a path that is no constant and no parameter, an input type without a name of its package) | the block or the page's view stops at generation: `writes a password input with ..., whose path the generator cannot follow to keep it from ever being given back` (`internal/templgen/passwords.go`); the server renders it, and keeps a password it renders out of the page's table |
| `ui.DescribedBy(ids...)`, the option of `{ f.Field(path, ...)... }` that names a field's hints | `templstack generate` refuses an option not written inline as `ui.DescribedBy(...)` (a variable, `options...`), `ids...` or no id, a constant id that is empty or holds ASCII whitespace (`ui.DescribedBy: "a b" is no id: write a text without whitespace`) and the option on a hidden input; a computed id that is no id panics when the page renders, on the server (`ref.FormField`) and in the browser alike (`internal/templgen/formhints.go`) |

## For contributors

Rules implemented in Go and in JavaScript are pinned by shared tables that both
sides' tests read:

- `browser/testdata/pagematch.json`: which paths are pages for a page list,
  `!` entries included.
- `browser/testdata/names.json`: valid class names, style properties and
  values, event names, URL attributes and schemes, bindable attribute names,
  field names, references, signal identities, shard instances, scopes, page
  patterns, and the text forms of integers and floats.
- `browser/testdata/limits.json`: the limits above. `protocol.json`: the names
  of the headers and attributes above.
- `browser/testdata/markers.json`: the kinds of the attribute markers (`b`
  attribute, `c` class, `y` style, `e` handler on the element, `w` on the
  window, `d` on the document).
- `browser/testdata/redirects.json`: the form of redirect destinations (path,
  absolute URL, refused), and the origins the server's test admits.
- `browser/testdata/forms.json`: a form submission's answers and the
  runtime's reaction to each, the stay answers among them.
- `browser/testdata/flash.json`: the limits of a flash, the value of its
  cookie and header, and values that carry none.

The browser accepts from the server only canonical values: integers and floats
in the server's text form, struct field names by Go's identifier rule, signal
identities and shard instances in the server's forms.

## Events

The runtime fires these custom events on `document`, for the page's own
scripts; they do not bubble and cannot be cancelled; only
`templstack:beforeshard` and `templstack:leave` let a listener delay what
follows (`examples/runtime_events`):

- `templstack:ready` once per document load, when the runtime has bound the
  page and set `data-templstack="ready"` on the `html` element; a navigation
  in place fires none (`docs/files.md`).
- `templstack:navigate` after each navigation in place, with
  `detail: { url, driver, swap, render, status }`: `url` is absolute (`https://host/path`);
  `driver` is `api` (the Navigation API) or `history` (`docs/navigation.md`);
  `swap` is `page` when the page region alone was replaced (the layouts
  stayed) and `body` when the body was (`docs/layouts.md`); `swap` is `none`
  when only URL state changed: nothing was fetched or replaced
  (`docs/urlstate.md`). `render` is `browser` when the page's view rendered
  the region in the browser (`ui.ServerNavigation(false)`,
  `docs/pageviews.md`), `server` when the server did, `none` with `swap`
  `none`. `status` is the HTTP status of the answer the page on screen came
  from: the fetched answer's (404 or 500 for an error page shown in place,
  the final answer's after a redirect, the answer fetched again on back or
  forward), 200 for a page its view rendered (no page was fetched), the
  document's for the loaded page (Navigation Timing's `responseStatus`, 200
  where the browser does not report it); with `swap` `none` the status of
  the page the change kept (`docs/errorpage.md`).
  After a refresh of the page (`ui.RefreshPage`, `cx.RefreshPage`,
  `docs/refresh.md`) the detail has one more member, `refresh: true`.
- `templstack:leave` before a navigation in place replaces the page, after
  the leave guards let it go and before the destination is requested, with
  `detail: { url, hold }`, `url` the destination as an absolute URL; the
  page's `on.Leave` handlers run after its listeners, and the swap waits for
  them at most 2 seconds. `e.detail.hold(promise)`, with the contract of
  `templstack:beforeshard`'s, makes the navigation fetch the destination only
  once every held promise settled, or 2 seconds after the leave began, as
  `on.BeforeFetch` does for a handler. A document that goes away fires the
  browser's `pagehide` instead (`docs/leaving.md`, Leaving a page; Leave
  work before the fetch).
- `templstack:shard` after a shard's markup was replaced: the first load of a
  deferred shard and every render again, after the update is complete, also
  when it ran in a view transition. `detail: { name, instance, elements }`:
  `instance` is a string (`"1"`, `"2.1"` for a nested one); `elements` are the shard's top-level elements as they are on the page when
  the event fires, in document order, without its text and comments (empty
  for a shard without elements). An answer that was superseded replaced
  nothing and fires nothing.
- `templstack:beforeshard` before a shard answer that changes the page is
  applied, after it was received and checked, before anything of it changes
  and before a view transition starts. `detail: { name, instance, hold }`,
  `name` and `instance` as in `templstack:shard`. A listener calls
  `e.detail.hold(promise)` during dispatch, as often as it needs, to make the
  update wait: it is applied once every held promise settled, fulfilled or
  rejected alike, or 5 seconds after the event, whichever comes first. A value
  that is not a thenable is ignored; `hold` called after dispatch does
  nothing (reported once in development mode). Without a hold, and with no
  pointer held inside the shard or after it (next entry), the update is applied
  in the same task, as without a listener. Every cause of a shard
  update fires it: `Refresh()`, a signal argument's change, a poll, a frame of
  a live shard, a procedure's or form's refresh header, a lazy or deferred
  load; a page's first render, a navigation, a 204 and an answer equal to
  the last one the instance received do not. A held update still shows as
  pending (`Pending()`, `data-templstack-busy`) until it is applied. A newer
  request of the instance drops the held answer, as a superseded one, and its
  own answer fires its own event; an instance that leaves the page (a
  navigation, its parent shard rendered again) drops it without an error.
  Nothing else waits: other shards, procedures and navigation go on.
- A pointer held inside a shard, or on something after it in the document,
  holds the shard's updates by itself, with no script, so a click is not lost
  to an answer that moves or removes what is pressed. While a primary press
  (the main button, a finger or a pen, without Ctrl) is down on something
  inside the shard, also inside a shard within it, or on something that comes
  after the shard in the document, which a taller or shorter shard would move,
  an answer that would be held for `templstack:beforeshard` waits: the event
  fires as the answer comes, the click runs its handlers, then the update is
  applied and `templstack:shard` fires. The press ends as that pointer goes up
  (for a finger or a pen after its click, or 350 ms later without one) or is
  cancelled, as a context menu opens, as the window loses the focus, as the
  pressed field itself changes, so a range input that is dragged goes on
  updating the shard it feeds, as any key but a modifier alone (Shift, Control,
  Alt, AltGr, Meta) goes down anywhere on the page, Caps Lock and a key of an
  input method included, a key's repeats not, as that pointer moves with no
  button down, and as the next primary press begins. The key and the move are
  for a release the page is not told of: in Chrome (measured on Linux) a click
  that opens a `<select>`'s list, its button let go with the list open, has no
  `pointerup` when Escape, or Enter on the same option, closes the list; the
  move Chrome reports as the list closes then ends the press. Choosing with the
  mouse, a click outside the list and the release of a scrollbar have theirs. A
  key pressed while the button is in fact down ends the press too: the update
  may then be applied under the pointer and that click be lost. An answer waits
  5 seconds at most, the listeners' holds included, and a press holds nothing
  10 seconds after it began; then the update is applied under the pointer. A
  click that changes an argument of the shard drops the waiting answer for its
  own request's. Answers that wait for the same press are applied in the order
  they came.

  What a long press costs: a text selection or a press on a fixed toolbar holds
  every shard before it in the document, each answer for 5 seconds at most and
  all of them until 10 seconds after the press began; the shards show as
  pending meanwhile. A control made of other elements that is dragged or held
  down (a slider, a resize handle, a button that repeats) and feeds a shard
  that contains it or comes before it costs more: each value sends a request
  that drops the waiting answer, so the shard shows nothing new until the
  release, or until 10 seconds after the press began. A native range input
  updates it live, since its own `input` ends the press. So does a control that dispatches an `input` event on the element that was pressed,
  and one that stands before the shard in the document, wherever the style
  shows it. The answers a press holds also keep their places among the 4
  requests that frames of live shards and resources may have under way in a
  page: with 4 held, the next frame's request waits for one of them, also for a
  shard below the press; it is late, not lost.

  What does not wait: a shard that comes after the pressed element in the
  document, a navigation, a refresh of the page, a 204 and an answer equal to
  the last one. What is not covered:

  - a block that renders again in the browser during the press;
  - a shard that comes after the pressed control in the document and still
    moves it, through a flex `order`, a reversed column, centered content or
    positioning;
  - a shard inside a shadow tree, for a press outside that tree;
  - a press inside an `<iframe>`, which the page is not told of;
  - a shard that updates in a view transition (`docs/transitions.md`) when the
    press begins after its answer arrived and before the browser runs the
    update, usually a frame later.

- `templstack:error` when a request of the runtime failed and its `Failed()`
  was set to a non-empty text. `detail: { kind, name, status, reason }`:
  `kind` is `procedure`, `stream`, `shard`, `resource` or `form`; `reason` is the text
  `Failed()` shows; `status` is the answer's HTTP status as a number once
  its headers arrived, also when reading its body failed and `reason` is
  `network`; it is 0 when no answer arrived (no connection, a `timeout`
  whatever arrived before it, `docs/timelimits.md`; a request
  refused in the browser as `too large`, fired when a shard first goes over
  the limits and again only after a request fit). A form submission the
  runtime refuses before sending it (over a limit) fires it too, with
  `reason` `too large` and `status` 0, besides setting `Failed()`. Not fired for a form's well-formed 422
  (its errors, one of the whole form under the key `""` included, are shown
  by the form; a 422 the runtime cannot read fires it as `malformed
  response`), a call that was dropped (superseded, replaced by its policy,
  redirected, a stream whose part of the page was released, or a procedure
  whose page was released), a
  form submission stopped by `f.Cancel()` or by the release of its page, a
  form of a page already replaced in place, a request whose page reloads
  for another build, or an error of a stream's own function, which
  `Failed()` does not show either. A stream declared with `ui.Restart` fires
  once for each run of failed attempts, and not for `["shutdown"]`. A form's state is per page: it fires
  while its page is shown, also after a shard render replaced the form.
- `templstack:flash` when an answer of a procedure call or a form
  submission in place carries a flash (`ui.Flash`, `X-Templstack-Flash`).
  `detail: { kind, text }`. Once per answer: after a procedure's result is
  in and its call's bookkeeping ended, before its application events; after a form's 422 is shown and its
  `Pending()` is false; after a stay's shards were asked for and its form is
  no longer pending, before its application events. A value that breaks the
  rules of `ui.Flash` is reported in the console and fires nothing
  (`docs/sessions.md`).
- `templstack:content` when content appeared or changed on the page: the one
  event a script listens to for setting up what it adds to elements
  (`docs/scripts.md`, Running a script when content appears or changes).
  `detail: { cause, elements }`, `elements` the elements to set up, in
  document order; no listed element is inside another. `cause` is `ready` right after `templstack:ready`
  (`elements`: the body); `navigate` right after a `templstack:navigate`
  that swapped something, whichever side rendered the page (the page
  region's top-level elements for `swap` `page`, the body for `body`; none
  for `none`); `shard` right after `templstack:shard`, with the same
  elements in a list of its own, less those its listeners removed from the
  page, and the shard's `name` and `instance`; `block` when blocks rendered again in the
  browser (`docs/structure.md`): the rows of a loop added or changed, or,
  when the markup outside rows or the whole block was rendered, the
  block's top-level elements alone; an untouched row, a removed row and an
  element no longer in the page are not listed. One `block` event per
  update of the page's state, once every binding of the update ran, for
  every block it rendered: writes in one task make one event, three live
  answers three; an update that changed nothing in the page fires none. A
  block's first render, when its content was just put on the page (a
  navigation, a shard's answer, the block around it), is part of that
  moment's event: a view's region rendered in the browser fires `navigate`,
  never also `block`. A listener may change the elements: the runtime does
  not watch the page; a later render of a changed row resets what it wrote,
  as for shards, but for the attributes `Keep` names. With no listed element
  left in the page there is no event: a shard whose answer rendered no
  element (text only, or nothing) and a navigation that swapped nothing
  (`swap` `none`) fire none; a script that must act on every shard answer
  or every navigation listens to `templstack:shard` or `templstack:navigate`.

`templstack:shard` and `templstack:error` are dispatched after the runtime's
bookkeeping: `Failed()` is set, `Pending()` is false and the request's policy
turn has ended, so a listener may send the request again. Markup bound to
`Failed()` or `Pending()` updates in the microtask after the event: a listener
that reads the page sees the old text. `templstack:flash` of a procedure's result and
the procedure's application events come after the call's bookkeeping too
(`Pending()` false, `Failed()` cleared, the policy turn ended, so a listener
may call it again), flash first, before the code that awaits the call
resumes; that of a form's 422 or stay comes after its `Pending()` ended and
its busy count stopped. For every one of them, a listener and an `on.Flash`
or `on.Failure` handler read `Pending()` false while the markup still shows
pending: it updates in the next microtask. `templstack:beforeshard` comes
before that bookkeeping: its listeners read `Pending()` true and the old
markup.

`on.Flash` and `on.Failure` handlers (`docs/triggers.md`, Flash and
failure handlers) run for `templstack:flash` and `templstack:error` without
listening to them: the runtime calls them after the document's listeners
returned, each with its own copy of the values, read before the event.
Through these events a script cannot forge, replay, change or stop what a
handler receives; a script that patches built-ins before the runtime starts
is outside this.

Application events (`rx.Dispatch`, `cx.Emit`) cannot use the `templstack:`
prefix.
