# templstack

`templstack` is a full-stack web framework for Go built on templ, modeled on
Topcoat from tokio-rs. The server renders the HTML; signals update it.

Templates are [templ](https://templ.guide) files. A plain templ expression that
reads state, such as `<p>{ count.Get() }</p>`, is translated to JavaScript, so
one expression gives the same result on the server and in the browser. The
framework also adds signals, event handlers, and procedures: server functions
that a handler in the browser can call.

## Status

Experimental. What works, each with its guide and its example
(`examples/<name>`):

- Templates in templ: reactive text and attributes, event handlers, form
  fields, one page with `ui.Page`: `docs/templates.md`, `docs/bindings.md`; `counter`,
  `attributes`, `components`, `events`, `fields`, `single_page`.
- Shared field components, with the error and the value of each submission:
  `docs/bindings.md`, `docs/forms.md`; `field_component`.
- Expressions translated to JavaScript, the same result on both sides:
  `docs/expressions.md`; `expressions`. Integers, strings, structs,
  slices and function values in translated code: `docs/values.md`.
- Calls of package functions in expressions, of the page's package and of
  the other packages of its module: `docs/functions.md`; `money`,
  `shared_funcs`.
- Dates, numbers, money, case and URL escapes written the same on the
  server and in the browser, package `format`: `docs/format.md`.
- Derived values, effects, class and style toggles, structs and slices in
  state: `docs/reactivity.md`, `docs/effects.md`; `counter`, `effects`,
  `toggles`, `lists`.
- Handler options, window and document events: `docs/handleroptions.md`,
  `docs/handlers.md`; `handler_options`, `window_events`.
- Element references, `ElementByID` for an element of another shard:
  `docs/refs.md`; `refs`. `FocusFirst` and `FocusLast`, for a menu that takes
  the focus: `docs/refs.md`; no example.
- Browser calls from a handler, the clipboard, a timer, vibration, a message
  to the service worker, fullscreen (`ui.CopyText`, `ui.After`, `ui.Vibrate`,
  `ui.PostToWorker`, `ui.ExitFullscreen`), and a carousel with
  `ScrollToChild`, a menu at the pointer (`e.ClientX()`), a centred smooth
  `ScrollIntoView` and a space shortcut that leaves typing alone
  (`on.NotEditable`), a delegated list handler that reads the row's data
  (`e.TargetData`), a popover anchored to its button (`ShowPopoverAt`) and a
  line centred inside its panel only (`ScrollToChild(i, AlignCenter)`);
  `docs/browsercalls.md`, `docs/refs.md`; `copy`, `carousel`. One timer for
  several handlers (`ui.AfterKeyed`): `docs/browsercalls.md`; no example.
- Triggers, a flash or failed request handled with no script (`on.Flash`,
  `on.Failure`): `docs/triggers.md`; `triggers`, `toasts`.
- Conditional `e.PreventDefault()` in a handler: `docs/handleroptions.md`;
  `handler_options`.
- The development signal list: `docs/dev.md`;
  `dev_signals`.
- Optimistic writes: `docs/reactivity.md`; `optimistic`.
- Procedures, their request policy, events of the application, streams
  (restarting ones, `ui.Restart`, ride the page's live connection,
  `docs/streams.md`): `docs/server.md`; `procedures`, `proc_policy`,
  `app_events`, `streams`.
- POST forms, with the field helpers `f.Field`, `f.ErrorFor` and
  `ui.Sensitive`: `docs/forms.md`, `docs/formfields.md`; `forms`.
- Repeated rows in a form, added and removed without JavaScript:
  `docs/formrows.md`; `form_rows`.
- File uploads with progress and `f.Cancel()`: `docs/formuploads.md`; `uploads`.
- Uploads straight to object storage (`ui.Direct`): `docs/directuploads.md`;
  `direct_uploads`.
- Staying on the page after a submission, and resetting a form:
  `docs/forms.md`; `forms`.
- Flash messages: `docs/sessions.md`, `docs/forms.md`; `forms`.
- Cookies and sessions: `docs/sessions.md`; `cookies`, `sessions`. A session
  cookie of the application's own, its changes and its end told to the open
  tabs: `docs/ownsessions.md`; `own_session`.
- A page left open after another account or tenant signed in is refused what it
  asks to do: `docs/visitorcheck.md`; `own_session`.
- Redirects, chosen statuses, the error hook: `docs/serveranswers.md`; `redirects`,
  `statuses`, `error_hook`.
- Routing from files (layouts, error pages, groups, parameters, endpoints),
  typed links, a trailing slash by choice: `docs/routing.md`, `docs/endpoints.md`, `docs/typedlinks.md`; the error page:
  `docs/errorpage.md`; path rules:
  `docs/rules.md`; middleware, which also guards its directory's code unless marked `publiccode`
  (the code files load as `exprs-X.js` and `pages-X.js`, named by their
  content): `docs/middleware.md`; `routing`, `layouts`,
  `params`, `endpoints`, `middleware`, `links`, `rules`, `slash`. A gate at
  the root that lets an anonymous visitor reach some pages and nothing
  else, the code modules included: `docs/middlewarecode.md`; `gate`.
- Route tree isolation: each `Handler()` serves only its own tree, packages
  attached with `//templstack:attach`, two trees on two listeners behind
  `ui.Hosts` or `ui.PlainHTTP`: `docs/trees.md`, `docs/listeners.md`, `docs/securitymiddleware.md`; `listeners`.
- The page head: `docs/templates.md`; `page_head`.
- Navigation in place, prefetch triggers, pending and current marks:
  `docs/navigation.md`; `navigation`, `prefetch`, `marks`. Which links are
  current (pagers, filters, the author's own `aria-current`):
  `docs/currentlinks.md`; `marks`.
- Layouts that stay on screen with their state while only the page is
  replaced, their shards, leave work and guards, and layouts fed by live
  data (`LiveState`, live shards): `docs/layouts.md`; `layouts`,
  `live_layout`.
- The leave guard: `docs/leaving.md`; `leave_guard`. GET forms:
  `docs/navigation.md`; `get_forms`.
- The leave event, `on.Leave`: `docs/leaving.md`, `docs/triggers.md`;
  `leave`.
- Runtime events for the page's own scripts (`templstack:ready` among them), and the busy mark:
  `docs/runtimeevents.md`, `docs/shardstate.md`, `docs/serveranswers.md`,
  `docs/reference.md`; `runtime_events`.
- State in the address (`Query`, `QueryFlag`) and state kept with a history
  entry (`Snapshot`): `docs/urlstate.md`, `docs/navigation.md`,
  `docs/reactivity.md`; `url_state`, `snapshots`.
- State kept in the browser's storage (`LocalStorage`, `SessionStorage`):
  `docs/storedstate.md`; `stored`.
- State every open tab shares (`Broadcast`), and one tab that leads
  (`Leader`): `docs/storedstate.md`; `stored`, page `/tabs`.
- Keep across navigation (`Keep()`): `docs/keptelements.md`; `keep_nav`.
- Refreshing the page in place (`ui.RefreshPage`, `cx.RefreshPage`), what the
  visitor entered and the open dialogs kept: `docs/refresh.md`; `language`.
- Structure that follows state: `if`, `for` and `switch` whose header reads
  state rendered again in the browser, with no request, a list changing row by
  row; `//templstack:static`: `docs/structure.md`; `structure`, `lists`.
- Server data a template reads with `res.Get(ctx, args...)`, followed in the
  browser as its arguments change, refreshed after a mutation (resources):
  `docs/resources.md`; `resources`.
- Page views: a page's body as a browser function, checked against the
  server's render in development; page modes (`ssr=false`, `csr=false`);
  navigations the browser renders from one data request, experimental and
  off until `ui.ServerNavigation(false)`: `docs/pageviews.md`; `page_modes`,
  `resources`.
- The universal rule, by which every page renders alike on the server and in
  the browser or is marked `//templstack:server`: `docs/structure.md`, "The
  universal rule"; `universal`. Moving an application to it:
  `docs/migration.md`.
- Shards, their state, refresh, updates in place with keyed rows:
  `docs/shards.md`, `docs/shardstate.md`; `shards`, `shard_state`, `refresh`, `morph`.
- One round trip for a mutation that refreshes shards (`ui.Refreshes`): the
  call's or the stay's answer carries their new content:
  `docs/singleflight.md`; `refresh`, `forms`.
- Deferred shards: `docs/shards.md`; lazy, debounced and polled shards:
  `docs/shardoptions.md`; `deferred`, `shard_options`.
- Live shards, rendered again when the server says so, for every page or one
  audience (`ui.Live`, `ui.Invalidate`, `ui.Audience`, `ui.InvalidateFor`):
  `docs/liveshards.md`; `live`.
- Live resources, data every open page asks for again when the server says
  so (`ui.Live` on a resource, the same `ui.Invalidate`): `docs/resources.md`,
  "Live"; `live_resource`.
- Server events, a toast or a dialog the server starts from any goroutine
  for every page or one audience (`ui.NewEvent`, `ui.Emit`, `ui.EmitFor`,
  `on.Window(on.Event(ev, ...))`): `docs/serverevents.md`; `live`.
- Keep through a shard's update (`Keep()`): `docs/shardstate.md`; `keep`.
- Scripts of your own: what a block keeps of their marks (`Keep` in a
  block) and one event when content is on screen (`templstack:content`):
  `docs/scripts.md`.
- View transitions for shards and navigations: `docs/transitions.md`;
  `transitions`.
- Deploying: the stale-page check, one build behind one address, the
  `http.Server`: `docs/deploying.md`; no example.
- A content security policy with a nonce and a Trusted Types policy
  (`trusted-types templstack`): `docs/security.md`; `csp`.
- Styles with Tailwind CSS and daisyUI, without Node: `docs/styles.md`;
  `styles`, `daisyui`.
- The application's own scripts, stylesheets and media, served with one
  content hash and cached for a year (`ui.Files`): `docs/files.md`; `files`.
- The service worker, built in or the application's own:
  `docs/serviceworker.md`; `service_worker`, `own_worker`.
- Tests of an application through its handler, without a browser:
  `docs/testing.md`; every example's test.
- `templstack generate` and `templstack dev`: `docs/dev.md`.

## Requirements

- Go 1.27 or later, and `github.com/a-h/templ`, the one dependency the framework
  chooses, which every application needs at run time. `go.mod` also lists
  `a-h/parse` (templ's parser) and `fsnotify` (the development loop's watcher).
- `node` 23.9 or later for the translation tests; Chrome for `scripts/e2e.sh`.
- Linux with systemd, for the capped runner (`systemd-run --user`); see Checks.

Cross-building an application for `windows/amd64` with `CGO_ENABLED=0` works;
the development loop and the tests are exercised on Linux only.

## Use in an application

Add the command as a tool of your module, then generate from its root:

```sh
go get -tool github.com/yspoof/templstack/cmd/templstack@<version>
go tool templstack generate .
```

`go tool templstack dev` runs the development loop; see `docs/dev.md`.

## Run an example

Run `scripts/capped.sh go run ./examples/counter` (or `go run ./examples/counter`
without systemd), then open the address it prints (by default
`http://127.0.0.1:8080`). For reloading pages while you edit, see `docs/dev.md`.
One small example per feature, each runnable on its own: `examples/README.md`.

## Checks

`scripts/test.sh` checks formatting, the syntax of the browser's files and
their Node tests, then builds, vets and tests the whole module, each step but
the format check under a hard memory and time cap. `scripts/capped.sh` runs a command
under `systemd-run --user`, so these scripts need systemd; do not call `go test`
or `node` directly where they work. Without systemd, run `go test ./...` and
`node --test browser/test/` uncapped. `scripts/e2e.sh` drives Chrome against the
examples, the browser pages, `internal/integration`, `internal/browsercases`
and `internal/differ`, under its own cap and in a network namespace of its
own (`unshare`). `scripts/gate.sh` runs all of them before a release, with
the generator, the race detector and the whole differential test.

## Layout

- `rx`: the vocabulary of templates, imported with a dot: signals, `If`,
  `Format`, `Event`. `rx/ref`: forms only generated code uses.
  `rx/internal/link`: how `rx` hands `rx/ref` its unexported parts.
  `rx/debug`: the development signal list (`docs/dev.md`).
- `on`: one function per element, window and document event (`on.Click`,
  `on.PopState`), written by `internal/templgen/eventgen`, and `on.Window`
  and `on.Document` for handlers on the window and the document.
- `format`: dates, numbers, money and case, the same text on the server and in
  the browser (`docs/format.md`).
- `ui`: what application code uses: page handler, browser files, procedures.
  `ui/uitest`: tests an application through its `http.Handler` as the browser
  and the runtime use it, without a browser. `ui/gen`: what generated code
  calls (the route handler); applications do not.
- `cmd/templstack`: the `templstack generate`, `templstack dev` and `templstack daisyui` commands.
- `internal/styles`: the pinned Tailwind CSS compiler and daisyUI files, downloaded and
  verified; `pin` updates the pins, `fake` is a compiler for tests.
- `internal/render`: shared rendering: text form, payloads, URL rule;
  `internal/render/rendertest`: test helpers for the render's token.
- `internal/templgen`: `.templ` files to Go, reactive expressions translated;
  `eventgen` writes `on/events_gen.go`; `migrate` holds a Python script that
  rewrites old handler forms; `pagetest` is a generated page for a test.
- `internal/routes`: the route tree to `routes_templstack.go`.
- `internal/dev`: the development loop.
- `internal/gosrc`: parses and type-checks a directory of Go, with files that
  are not written yet.
- `internal/transpile`, `internal/coherence`: Go to JavaScript translation and
  its tests, which run each case in Go and `node`.
- `browser`: the runtime, navigation and helpers translated code calls.
  `browser/test`: its node tests; `browser/e2e`: its Chrome tests. In the
  runtime and the shared test helpers, a doc comment is a JSDoc block (`/** */`,
  text only today: no types, no `@param`) directly above the declaration;
  comments inside bodies and file headers are `//` lines.
- `examples`: one program per feature; `internal/integration`: tests across
  features in one application; `internal/perf`: pages of many rows for the
  benchmarks of the server's rendering (`perf_test.go` says how to run them).
- `internal/browsercases`: a route tree of pages the browser renders on
  navigation, for the Chrome tests; `internal/differ`: the differential test
  of page views, a server navigation against the browser's; `internal/gate`:
  the pages of the page view gate measurement (`docs/pageviews.md`, "The
  gates"); `internal/testcompare`: a command that checks that a rewrite of
  test files kept their checks.
- `scripts`, `docs`, `openspec`: runners, docs, specs.

## More

- `docs/templates.md`, `bindings.md`, `reactivity.md`, `effects.md`, `handlers.md`, `shards.md`, `shardstate.md`, `server.md`,
  `serveranswers.md`, `routing.md`, `endpoints.md`, `typedlinks.md`, `trees.md`, `navigation.md`, `keptelements.md`, `dev.md`: templates; fields bound to
  signals and shared field components; derived values, effects, toggles; handlers and events;
  re-rendering parts of a page; procedures; redirects, statuses and failures; URLs; endpoints; typed links; route trees,
  what each handler serves; links followed in place; elements kept across them; `templstack generate` and `templstack dev`.
- `docs/middleware.md`, `docs/middlewarecode.md`, `docs/middlewareruns.md`,
  `docs/errorpage.md`, `docs/rules.md`, `docs/shardoptions.md`: middleware of
  a directory, and its code served behind it unless marked `publiccode`; the error page of a directory; redirects and headers by path; when a shard asks (debounce,
  polling, lazy loading).
- `docs/layouts.md`, `docs/structure.md`, `docs/structurebodies.md`, `docs/resources.md`,
  `docs/pageviews.md`: layouts that stay on screen across navigations;
  `if`, `for` and `switch` rendered again in the browser, and the universal
  rule; what their bodies may hold; server data followed in the browser; page views, page modes and
  navigations the browser renders (experimental).
- `docs/migration.md`: moving an application to universal templates; its recipes, one per stop, are in
  `docs/migrationrecipes.md` and `docs/migrationforms.md`.
- `docs/singleflight.md`: shards rendered inside a procedure's or a form's
  answer, one round trip (`ui.Refreshes`).
- `docs/liveshards.md`, `docs/refresh.md`: shards the server renders again
  from any goroutine; refreshing the page in place.
- `docs/serverevents.md`: events the server sends to the open pages, over
  their live connection.
- `docs/runtimeevents.md`: the events the runtime dispatches for the page's own
  scripts, and how to hold a shard's update.
- `docs/functions.md`, `docs/values.md`, `docs/refs.md`, `docs/triggers.md`:
  functions in expressions; the values they compute with; element
  references; handlers for what is not an event.
- `docs/format.md`: package `format`, the formatting with one text on both
  sides, and the standard calls mapped to exact twins.
- `docs/urlstate.md`, `docs/urlstatewrites.md`, `docs/storedstate.md`: state in
  the address; a write of a render key; state in the browser's storage, state
  its tabs share, one tab that leads.
- `docs/files.md`, `docs/directuploads.md`: the application's own files;
  uploads straight to object storage.
- `docs/testing.md`: tests with `ui/uitest`.
- `docs/testingguards.md`: tests of middleware and of the check inside a function.
- `docs/testingfeatures.md`: tests of procedures, streams, shards, resources, forms and time limits.
- `docs/forms.md`, `docs/formfields.md`, `docs/formsbrowser.md`,
  `docs/formrows.md`, `docs/formuploads.md`,
  `docs/sessions.md`: POST forms, their fields and controls, what the
  runtime does with a submission; cookies and sessions.
- `docs/ownsessions.md`: a session cookie of the application's own, and what the
  open tabs are told of it.
- `docs/visitorcheck.md`: a page acts only for the visitor it was rendered for;
  what is refused, what the page shows, how to name the visitor.
- `docs/listeners.md`: several route trees on their own listeners, plain HTTP
  and host names.
- `docs/streams.md`: streams that stay open and start again, on the page's
  live connection.
- `docs/browsercalls.md`: the clipboard, timers, vibration, messages to
  the service worker and leaving fullscreen from a handler.
- `docs/handleroptions.md`, `docs/redirects.md`: the options of handlers and
  bindings, and preventing only sometimes; redirects followed in place, and
  `ui.Go`, `ui.Replace`, `ui.Back`, `ui.BackOr`.
- `docs/leaving.md`: the leave guard and the work that runs before a page is
  left in place.
- `docs/timelimits.md`: how long the browser waits for a procedure's answer,
  `ui.TimeLimit`, the reason `timeout`.
- `docs/styles.md`: Tailwind CSS, and daisyUI on request, without Node.
- `docs/serviceworker.md`: the built-in service worker, your own, the web
  manifest, removing it.
- `docs/transitions.md`: view transitions of navigations and shards.
- `docs/deploying.md`: builds behind one address, the `http.Server` and its
  timeouts, `ui.Hosts`.
- `docs/expressions.md`, `docs/expressionhandlers.md`, `docs/security.md`,
  `docs/securityanswers.md`, `docs/securitystorage.md`, `docs/securitymiddleware.md`,
  `docs/securityforms.md`, `docs/reference.md`, `docs/packages.md`: reactive expressions; their
  events and shared handler functions; what to check and what the framework checks; headers,
  paths, directives, limits; the API lines of the packages and the test helpers.

## License

MIT, see `LICENSE`.
