# Examples

One small example per feature: each directory is a program of its own that
shows one thing, with a README that says what to try and which guide to read.
Run any of them from the repository's root, then open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/counter    # or go run ./examples/counter without systemd
scripts/capped.sh go run ./examples/counter -addr 127.0.0.1:9000
```

Every example listens on `127.0.0.1:8080` by default; `-addr` changes it.
Their `main.go` serves `Handler()`, to stay as small as the feature: no
`ui.Hosts` around it, but for `listeners` and `live`. That is a simplification
of the examples, not the way to serve an application: without the wrapper a
page of another site can reach a running example, its sign-in and its
procedures included, under a name that resolves to the listener's address
(DNS rebinding), on a loopback address too, and for an application with a
route tree the framework only warns, once
(`ui: Handler() serves plain HTTP ... without ui.Hosts`). Wrap the handler of
an application with `ui.Hosts(h, "host:port")`
(`docs/securitymiddleware.md`, "Route trees and listeners"). For
reloading while you edit, run `go run ../../cmd/templstack dev` in the
example's directory (`docs/dev.md`). What only an application of several
features can show is tested in `internal/integration`, which is no example.

Reading order for a newcomer:

1. First steps: [counter](counter), [events](events), [fields](fields),
   [components](components).
2. The server: [procedures](procedures), [forms](forms), [shards](shards),
   [sessions](sessions).
3. Navigation: [routing](routing), [layouts](layouts),
   [live_layout](live_layout), [navigation](navigation), [links](links).
4. The rest, by need: the index below; [styles](styles) for a styled page.

## Index

| Example | Shows | Guide |
| --- | --- | --- |
| [app_events](app_events) | events of the application: `cx.Emit` heard on the window, `Dispatch` to the elements around | `docs/server.md`, `docs/handlers.md` |
| [attributes](attributes) | reactive attributes, boolean and URL attributes, `If`, a details toggle, a `picture` | `docs/templates.md` |
| [carousel](carousel) | a carousel with no script: `ScrollToChild` for Previous, Next and the dots, `on.ScrollEnd` with `e.ScrollLeft()` and `e.ClientWidth()` for the current dot, `on.Interval` autoplay paused by `on.PointerEnter`, a space shortcut with `on.NotEditable`, a menu at the pointer (`e.ClientX()`, `e.TargetMatches`), `ScrollIntoView(AlignCenter, Smooth)`, `RequestFullscreen` and `ui.ExitFullscreen`; a playlist read by `e.TargetData`, a menu anchored with `ShowPopoverAt`, lyrics centred with `ScrollToChild(i, AlignCenter, Smooth)` | `docs/refs.md`, `docs/expressionhandlers.md` |
| [components](components) | components, children, one state per call of a component; a shared `Button` and `Dialog` that take handlers and a ref from their caller (`Join`) | `docs/templates.md` |
| [cookies](cookies) | a preference kept in a cookie: `ui.SetCookie` in a procedure, `ui.Cookie` in a resource the page reads | `docs/sessions.md` |
| [copy](copy) | a copy button with no script: `ui.CopyText` for the clipboard, `ui.After` for a "Copied" check that goes away after 2.5 seconds | `docs/browsercalls.md` |
| [counter](counter) | signals, a derived value, a field bound to a signal | `docs/templates.md`, `docs/reactivity.md` |
| [csp](csp) | a nonce-based content security policy around the handler | `docs/security.md` |
| [daisyui](daisyui) | daisyUI through `templstack daisyui`: components as class names, light and dark themes | `docs/styles.md` |
| [deferred](deferred) | a deferred shard: the page first, the slow part after it | `docs/shards.md` |
| [dev_signals](dev_signals) | the development list of signals, `@debug.Signals()`: shown under `TEMPLSTACK_DEV=1`, nothing written without it | `docs/dev.md` |
| [direct_uploads](direct_uploads) | files straight from the browser to object storage: `ui.StoredFile` fields, `ui.Direct` presigning parts, a fake store on another origin, progress, cancel, `uitest.Direct` | `docs/directuploads.md`, `docs/security.md` |
| [effects](effects) | `Effect`: a function the browser calls when a value changes, one that calls a procedure | `docs/effects.md` |
| [endpoints](endpoints) | `//templstack:handler`: an image and a JSON feed beside pages | `docs/endpoints.md` |
| [error_hook](error_hook) | `ui.OnError`: the last failures kept in memory and listed; a chosen status not reported | `docs/serveranswers.md` |
| [events](events) | `on.Click`, `on.Input`, `e.Value()`, `e.Key()`, `on.Change` with `e.Checked()`, `on.Event` with a custom name | `docs/templates.md` |
| [expressions](expressions) | 64-bit integers, the text form of floats, division, text length in bytes | `docs/expressions.md` |
| [field_component](field_component) | shared field components for a text input, a textarea, a select and a checkbox, options as parameters or in one struct: error text, error class and `aria-invalid` following each submission, values kept without JavaScript | `docs/templates.md`, `docs/forms.md` |
| [fields](fields) | `Bind` on each kind of field, `BindGroup`, `BindField` on two fields of a struct signal | `docs/templates.md` |
| [files](files) | the application's own public files: `ui.Files` at `/static/` beside the generated handler, `URL` with one content hash for the set, a module's relative import and a stylesheet's image | `docs/files.md` |
| [form_rows](form_rows) | a form with rows: a service order whose items are `Items.0.Description`, `Form.Name`, `ui.Again` for "Add a row" and "Remove" without JavaScript, a shard over the rows' keys with it, totals that follow typing from the shard's state with no request, the field components in the row loop | `docs/formrows.md` |
| [forms](forms) | a form that works without JavaScript and in place: `ui.NewForm`, `ui.Invalid`, `Error`, `Values`, `Field` and `ErrorFor` (name, kept value, `aria-invalid`, `aria-describedby`), `ui.Sensitive` for a password never given back, `Pending`, `Failed`; a dialog that stays (`cx.Stay`, `Reset`), flash messages (`ui.Flash`, `ui.Flashed`, a toast filled by `on.Flash`); one form per row with `Form.At`, busy and failing per row | `docs/forms.md`, `docs/formfields.md`, `docs/sessions.md` |
| [gate](gate) | a gate at the root: one middleware decides every request, a list of public pages each with its own forms (`ui.FormName`), a `csr=false` sign-in page that loads no code, and a public page in the default mode whose refused code module leaves it unbound without a reload | `docs/middlewarecode.md`, `docs/pageviews.md` |
| [get_forms](get_forms) | a GET form followed in place, `data-templstack-replace` tabs, a `data-templstack-noscroll` pager | `docs/navigation.md` |
| [handler_options](handler_options) | options of handlers and bindings: `on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`, `on.Keys`, `on.Debounce`, `on.Throttle`, `on.Outside`, `e.PreventDefault()` in a picker, `Bind` with `Debounce` or `Lazy` | `docs/handleroptions.md`, `docs/templates.md` |
| [keep](keep) | `Keep()`: an element kept whole through a shard's render again, and a kept `class` | `docs/shardstate.md` |
| [keep_nav](keep_nav) | `Keep()` across a navigation in place: a panel that stays the same node with its typed text, scroll and frame; a menu that keeps `open` | `docs/keptelements.md` |
| [language](language) | `cx.RefreshPage`: a language switch kept in a cookie, the page rendered again in place, what the visitor entered into bound controls with an id kept; a row removed on the server keeps the ticks on their own rows | `docs/refresh.md` |
| [layouts](layouts) | nested layouts, `bare`, `root`, groups, the error page of a directory; a sidebar whose count, open group, typed text and clock survive navigation between pages of the same layouts | `docs/layouts.md`, `docs/routing.md`, `docs/navigation.md` |
| [leave](leave) | `on.Leave`: a note kept as a draft, without a question, when its page is left in place; `on.BeforeFetch`: a step saved before the next page is fetched | `docs/leaving.md` |
| [leave_guard](leave_guard) | `ConfirmLeave`: asking before unsaved input is lost, and where it cannot ask | `docs/leaving.md` |
| [links](links) | typed links from `//templstack:links`: one function for each page | `docs/typedlinks.md` |
| [listeners](listeners) | two route trees on two listeners: each `Handler()` serves only its own tree, `//templstack:attach`, `ui.Hosts` and `ui.PlainHTTP` on plain HTTP | `docs/trees.md`, `docs/listeners.md`, `docs/security.md` |
| [lists](lists) | structs and slices in state: `Append`, `With`, `Without`, shown by a `for` loop the browser renders again | `docs/reactivity.md`, `docs/structure.md` |
| [live](live) | a local tool: a job's progress in every open window through a live shard (`ui.Live`, `ui.Invalidate` from the job's goroutine), and a stop button that sends every window to `/stopped` and shuts the server down; an inbox per account on `/inbox` (`ui.Audience`, `ui.InvalidateFor`), a toast per account from a server event (`ui.NewEvent`, `ui.EmitFor`), and the job's progress from a restarting stream on the page's one live connection; a team's board on `/plans` whose handlers run to their end while the board renders again mid-call | `docs/liveshards.md`, `docs/serverevents.md`, `docs/streams.md`, `docs/shards.md` |
| [live_layout](live_layout) | a layout fed by live data: a player bar whose position a restarting stream keeps current (`LiveState`), a live shard "now playing" a button invalidates, the page's scroll container in the layout; navigations between its pages keep the bar playing; the same bar under `State`, whose every navigation replaces the body | `docs/layouts.md`, `docs/streams.md`, `docs/liveshards.md` |
| [live_resource](live_resource) | a live resource: a counter every open page shows (`ui.Live` on a resource), a button's procedure that adds one and calls `ui.Invalidate`: every page that shows it asks again, one request each, no page load | `docs/resources.md` |
| [marks](marks) | the pending mark of a slow navigation and the current-page mark, shown by CSS | `docs/navigation.md` |
| [middleware](middleware) | a `middleware.go` guarding a directory's pages, a procedure, a shard and the code below it, and a logger at the root marked `publiccode`, whose code stays public | `docs/server.md`, `docs/middleware.md` |
| [money](money) | package functions in reactive expressions: `1.234,56` read into cents with `strings.Split`, `strings.ReplaceAll` and `ParseInt`, a line total rounded half up, `R$ 1.851,84`, the same Go on the server and in the browser | `docs/functions.md`, `docs/expressions.md` |
| [morph](morph) | a shard updated in place: focus and typed text kept, keyed rows with `data-templstack-key` | `docs/shardstate.md` |
| [navigation](navigation) | links followed in place, `ui.Go`, `ui.Replace`, `ui.Back` (and `ui.BackOr`), `data-templstack-reload` | `docs/navigation.md`, `docs/redirects.md` |
| [optimistic](optimistic) | `SetOptimistic`: the new state at once, the server's answer after it, the old state back after a failure | `docs/reactivity.md` |
| [own_session](own_session) | a session cookie of the application's own, set and deleted by plain `net/http` handlers beside the route tree: `ui.SessionChanged` tells the browser's other tabs, `ui.SessionNewsScript` does from a page without the runtime, and a guard's `ui.SessionGone` marks an open page or leads it to the login after a restart; a page left open for another account says so and offers a refresh | `docs/ownsessions.md`, `docs/visitorcheck.md` |
| [own_worker](own_worker) | the application's own service worker: `serviceWorker.js` as `Source`, importing `version`, `buildFiles`, `publicFiles` | `docs/serviceworker.md` |
| [page_head](page_head) | `ui.Head`: a title and a description per page | `docs/templates.md`, `docs/navigation.md` |
| [page_modes](page_modes) | the modes of a page: SSR+CSR with `ui.Head`, a `Query` pager and an island; `csr=false` without the runtime; `ssr=false` rendered by the browser on its first load | `docs/pageviews.md` |
| [params](params) | path parameters: string, typed, rest, optional, directory | `docs/routing.md` |
| [prefetch](prefetch) | `data-templstack-preload`: `hover`, `visible`, `off` | `docs/navigation.md` |
| [proc_policy](proc_policy) | the request policy of a procedure: `Overlap`, `Drop`, `Latest`, `Queue` | `docs/server.md` |
| [procedures](procedures) | a server function called from a handler, `Pending`, `Failed` | `docs/server.md` |
| [redirects](redirects) | `cx.Redirect` in a resource a page reads and in a procedure after `ui.LocalPath`, `ui.Moved`, `ui.AllowRedirect` | `docs/serveranswers.md`, `docs/securityanswers.md` |
| [refresh](refresh) | `cx.Refresh` from a procedure, `x.Refresh()` in a handler; `ui.Refreshes(&list)`: the call's answer carries the list, one round trip | `docs/shards.md`, `docs/singleflight.md` |
| [refs](refs) | element references: `Ref`, `Attr`, `Focus`, `Select`, `ShowModal`, `Close`, a dialog; `ElementByID` gives the focus back to a button of another shard | `docs/refs.md` |
| [resources](resources) | a list read from a resource that follows a search box (`ui.Debounce`) and a page number in a block, a detail a handler waits for, `cx.Refresh` after an add with `ui.Refreshes`: the call's answer carries the list, `Pending`, `Failed` and a retry with `Refresh` | `docs/resources.md` |
| [routing](routing) | pages from files, a path parameter, a layout, the error page | `docs/routing.md` |
| [rules](rules) | `ui.Rules`: a redirect with a wildcard, one over a page followed in place, a header | `docs/rules.md` |
| [runtime_events](runtime_events) | a page's own script on `templstack:shard` (set up inside the shard's elements after a render) and `templstack:error` (one message for any failed request); a bar on `data-templstack-busy` | `docs/shards.md`, `docs/serveranswers.md`, `docs/runtimeevents.md`, `docs/reference.md` |
| [service_worker](service_worker) | the built-in service worker: the tree's generated `ServiceWorker`, files listed in `PublicFiles`, a web manifest | `docs/serviceworker.md` |
| [sessions](sessions) | sign-in and sign-out: `ui.StartSession`, `ui.Session`, `ui.EndSession`, a store in memory | `docs/sessions.md` |
| [shard_options](shard_options) | when a shard asks the server: `ui.Debounce`, `ui.Every`, `Lazy` | `docs/shardoptions.md` |
| [shard_state](shard_state) | state declared inside a shard, kept across its renders | `docs/shardstate.md` |
| [shards](shards) | a shard with signal and plain arguments, two instances of it, `Pending` and `Failed` | `docs/shards.md` |
| [shared_funcs](shared_funcs) | input masks of one helper package of the module, `masks.CPF` and `masks.Phone`, called from the handlers of pages in two packages | `docs/functions.md` |
| [single_page](single_page) | one page served with `ui.Page`, no route tree | `docs/templates.md` |
| [slash](slash) | `//templstack:slash`: page addresses that end in `/`, the 308 of the other form followed in place, typed links and current marks, a file-like `robots.txt` and an endpoint that answers both forms | `docs/routing.md`, `docs/navigation.md` |
| [snapshots](snapshots) | `Snapshot`: a draft kept with the history entry, back after a link or another site | `docs/reactivity.md`, `docs/navigation.md` |
| [statuses](statuses) | `cx.Fail` in a resource a page reads and in a procedure, `ui.Fail` in a layout, an error page that shows the status, `ui.NotFound` | `docs/serveranswers.md`, `docs/routing.md` |
| [stored](stored) | `LocalStorage` and `SessionStorage`: favourites on every card and in a deferred grid, a second tab that follows, a tip closed for the tab | `docs/storedstate.md`, `docs/shards.md` |
| [streams](streams) | `ui.NewStream1` and `Each`: values arriving one by one, `Pending`, `Failed`; a clock that stays open (`ui.NoLimit`, `ui.Restart`) | `docs/server.md` |
| [structure](structure) | `if`, `for` and `switch` that follow state with no request: a list filtered as you type with keyed rows, a panel made in the browser whose handler timer outlives it and whose `Effect` timer does not, a list from `LocalStorage`, rows with their own `State`, a block inside a shard, 1000 rows at `/many` | `docs/structure.md` |
| [styles](styles) | Tailwind CSS: `styles/app.css`, the built stylesheet, linked by the default document | `docs/styles.md` |
| [toasts](toasts) | a toast stack with no script: `on.Flash` for the flash of an answer in place, `on.Failure` for a failed request, `ui.Flashed` for a redirect's, counted down by `on.Interval` | `docs/triggers.md`, `docs/sessions.md` |
| [toggles](toggles) | `Class` and `Style` that follow state | `docs/reactivity.md` |
| [transitions](transitions) | view transitions: navigations in place (`forward`, `back`, `same`) and a shard's update (`shard`), opted in with `data-templstack-transition`, animated in CSS | `docs/navigation.md`, `docs/shards.md` |
| [triggers](triggers) | handlers for the time, a size and the viewport: `on.Interval`, `on.SizeChange`, `on.Visible` with `on.Once` | `docs/triggers.md` |
| [universal](universal) | pages the server renders first and the browser on navigation, from the same templates: a list over a resource with a `Query` pager, rows as a component of another package with children and attributes, statements, loops, classes and formatted cells; a detail page with a route parameter, a ref, derived values, an editor bound field by field with a leave guard, a deferred island; procedures whose answers carry the list | `docs/pageviews.md` |
| [uploads](uploads) | a form that takes files: `*multipart.FileHeader` fields, `ui.UploadLimit`, `Progress`, `Sent`, `Total`, `Cancel`, a rule per file | `docs/formuploads.md`, `docs/security.md` |
| [url_state](url_state) | `Query`: a search term and a page number in the address, written back, set by back, forward and links; `QueryFlag`: a dialog open while the address holds `add` | `docs/urlstate.md`, `docs/navigation.md` |
| [window_events](window_events) | `on.Window` and `on.Document` | `docs/handlers.md` |

### Still to write

Every feature built so far has its example.

## How an example is built

Copy the shape of `counter` (reactive), `procedures` (a server call),
`routing` (a route tree) or `deferred` (a browser test):

- One directory per feature, named for it in lower case, one word:
  `examples/window_events`. A `package main` of this module, with no `go.mod`
  of its own.
- `main.go`: the doc comment says what the example shows and how to
  regenerate; `main` takes `-addr` with the default `127.0.0.1:8080` and serves
  `Handler()`, wrapped only when the feature is the wrapper: `ui.Rules`
  (`rules`), the tree's `ServiceWorker` (`service_worker`, `own_worker`), plain
  handlers beside the tree (`own_session`) or
  `ui.Hosts` and `ui.PlainHTTP` (`listeners`), and `ui.Hosts` around a tool
  whose procedure stops the server (`live`).
- `app.templ` holds the root of the route tree. As small as the feature
  allows: one page when one page is enough, in the framework's default
  document, its title set with `ui.Head` (a page never writes the document);
  a layout, navigation or more pages only when the feature needs them. No
  styles unless the feature is styles. Go code (resources, procedures,
  shards, data) in a `.go` file named for what it holds.
- Every page is universal: the browser renders it as the server does, so it
  reads the request and its data through resources. A page that shows a
  thing only the server does carries `//templstack:server` with the reason
  after it (`marks`, `links`, `params`).
- The generated Go is committed beside its sources: `NAME_templ.go`,
  `routes_templstack.go`, and whatever else `templstack generate` writes.
  Regenerate with `go run ./cmd/templstack generate examples/NAME`.
- `README.md`: a title, one or two sentences of what it shows, the command to
  run it, what to try in the browser, one line per file, the guide to read.
- `NAME_test.go`: a server test with `ui/uitest` against `Handler()`, as an
  application's author writes one: the starting state the page renders, the
  answer of a procedure or a shard, the status of each kind of path. A request
  built by hand and sent through `Client.Do` stands where a test checks the
  wire or a refusal on purpose. Public packages, with one exception: a test
  that reads the framework's own wire (the signal table, the tokens, the
  runtime's script element, development mode) takes `internal/render` or
  `internal/render/rendertest` for it.
- `differ_e2e_test.go` (`//go:build e2e`): the tree's pages whose view
  navigates, handed to `internal/differ`, which compares each as the server
  and as the browser render it. Every route tree has one.
- A browser test of its own only when the feature shows only in a browser:
  `NAME_e2e_test.go` with `//go:build e2e`, in the smallest of three shapes
  that shows it. Without input (a deferred load, a mark the runtime sets):
  headless Chrome with `--dump-dom`, as `deferred_e2e_test.go`, which checks
  the settled document, about one second; its Chrome profile goes below the
  example's `testdata/`, with a `.gitignore` of `chrome*/`; a short script
  that types may be joined to the page (`money_e2e_test.go`). With more
  input: a driver, a script the test's server adds to the page, which posts
  what it saw (`testdata/e2eDriver.js`, as `components_e2e_test.go`). Requests
  counted, several windows, a real mouse or keyboard: a client of the
  DevTools Protocol over `--remote-debugging-pipe`, as
  `form_rows/cdp_e2e_test.go`. The last two keep the profile in the example's
  `.templstack/`, which git ignores. Find Chrome as `deferred_e2e_test.go`
  does (`CHROME`, then the usual names).
- Nothing is shared between examples: copy a helper rather than import it,
  the Chrome helpers of the browser tests included. Names of procedures and
  shards start with the example's name:
  `procedures.greet`, `deferred.report`; string identifiers in camelCase.
- Tests run with the rest: `scripts/test.sh` (`PKGS=./examples/NAME/...` for
  one example) and `scripts/e2e.sh`.

The layout follows the examples of [Topcoat](https://github.com/tokio-rs/topcoat/tree/main/examples),
the framework templstack is modeled on: one small program per feature, each
with a short README that says what it shows and how to run it.
