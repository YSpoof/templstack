# Migrating to universal templates

For the agent session that migrates one application: one that loads data at the top of its templates, or is built
from live shards. After the migration every page and component renders the same on the server (SSR) and in the
browser (CSR), or says in one line that it does not. Breaking changes are allowed. You do the work: this guide says
what to run, move and in which order.

Every statement describes the framework at the commit the pin names; what is not built: "Not built" in section 1.

## How much of this is yours

Measured on two applications (59 and 9 pages) at an earlier state of the line, counting what only the application
can change: 55 of 59 and 7 of 9 pages stop on such a construct. Each recipe in 3 carries its pages (larger /
smaller application): reads of `ctx` 31 / 5, of the request 20 / 1, `ui.Fail` and `ui.Redirect` 17 / 2, Go pages
15 / 0, domain types 33 / 2, keyless rows 8 / 0, package variables 6 / 1, `style={}` 6 / 0, a `bare` page whose
component writes the document 2 / 0 (a generation error, 3.11).

The framework cannot know which value a template may read from `ctx`, what a failure means for a page or which
fields of a type the visitor may see. Moving the load, the viewer and the failure decision into resources (3.1,
3.2) is most of the migration; the rest is local rewrites. A page with only framework-side stops needs no change.

## 0. Before you start

1. Upgrade: pin the framework to the commit the framework session named in its notice, `go get
   github.com/yspoof/templstack@COMMIT` (a pseudo-version; no tag exists), `go mod tidy`, then regenerate
   EVERYTHING in one run, `templstack generate ./...`. Generated files of the old shape do not compile, and a
   package generated alone leaves stale fingerprints, form, handle and file registrations: the start-up panics
   name the stale package. Fix what the build breaks (the notice lists the breaking changes); commit, with the new
   `forms_templstack.go` files. The forms file is `forms_templstack.go`; `templstack generate` removes the old
   `templstack_forms_templ.go`.
2. The first run reports every page that breaks the rule of 1 as an ERROR and writes nothing for its route tree.
   Run `templstack generate -mark` once. It generates in memory, writes `//templstack:server todo: CLASSES` on the
   line above the declaration of every violating page (the stop classes of 2, in source order), prints `marked
   PATH:LINE NAME: todo: CLASSES` per page and `templstack: marked N pages; generating again`, then generates as
   usual: the application builds and behaves exactly as before. It marks pages only (never a component, a package,
   a block, a `csr=false` or an `ssr=false` page) and is idempotent; the generated Go changes only by the comment
   line templ copies and the line numbers below it (`docs/structure.md`). When anything but a violation fails it
   marks nothing (`templstack: nothing marked`) and prints the problems. Remove each mark as its page is migrated:
   a `todo:` mark on a page the browser now renders as the server does warns. `-mark` takes no `-explain`. Commit.
3. Run `templstack generate -explain=all > explain-before.txt` and `templstack generate -explain=all -json >
   explain-before.jsonl`, from inside the application's module. Keep both until the end: the task list (2) and the
   baseline for counts.
4. A page whose own template, or a component it calls, writes `<!DOCTYPE html>`, `<html>`, `<head>` or `<body>`, or
   calls `ui.Styles()`/`ui.Scripts()`, fails generation, `bare` and marked pages included. Recipe 3.11; do it first.
5. Migrate shared components first, leaves first (4): a page's verdict includes the components it calls. Commit
   after each page or component, with `templstack generate ./...` and the tests green.

Decisions of the framework's owner:

- Navigations the browser renders are opt-in: `ui.ServerNavigation(false)` at start-up turns them on
  (`docs/pageviews.md`, "View navigation (experimental)"); leave it off unless the framework session asks otherwise.
  The switch holds back no resource: from its first deploy each is an endpoint (`POST /_templstack/resource/NAME`,
  any arguments), and a read the browser follows writes its whole result into the page. `ssr=false` ignores the switch.
- A page always answers `text/html` inside the document; its Content-Type cannot be set. A feed, a sitemap, plain
  text or JSON is an `http.Handler` mounted beside the tree (`mux.Handle("/feed.xml", feed)`, the rest to
  `Handler()`; `docs/routing.md`), or a `//templstack:handler GET` function, which writes its own header.
- The default document writes `<html lang="en-US">`; `ui.Lang("pt-BR")` changes it (3.11).

## 1. The rule

### What a universal template may contain

A page or component template is a function of its parameters and constants; state and the other signals (`State`,
`Query`, `QueryFlag`, the storage signals, `Snapshot`, `Derived`, `Ref`, `Keep`; the browser renders their initial
value and restores the stored one at bind); resources (`res.Get(ctx, args)`), procedures, streams, forms and shards
of any package; package functions and methods that translate (`docs/functions.md`), package `format` (3.12),
`strings.ToUpper`, `strings.ToLower`, `url.QueryEscape`, `url.PathEscape`, `templ.URL`; and markup. The generator
writes all of this in a page's view and in blocks: elements, text, attributes, `{ expr }`, `{{ }}` statements (one
per `{{ }}`; `templ fmt` splits others), `if` and `switch` with an initializer, `for` over a slice, `for range n`,
`for cond`, three-clause `for`, `class={ … }`, children and component values made by templates, `templ.Attributes`
literals and locals, attributes, handlers and triggers (`on.*`, a ref's `Attr`, `Join`) passed to components,
generic components, procedures, streams, resources, forms and shards as handles (also as arguments; of a shard:
`Pending`, `Failed`, `Refresh`), components of other files and packages, components that read a procedure, stream,
resource, form or shard their own package declares or another package exports, function values as arguments of
function parameters, also of components (a pager taking `link func(page int) string`), a struct of values and
components written at a component's call, the generated `links.X(…)` functions and functions with a variadic
parameter, `SET.URL("constant")` of a file set (3.19), `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`,
`Memory`, `Broadcast`, `Leader` and `Snapshot` at page level (not inside an `if`, `for` or `switch` over state, not
in a shard), `ui.Head` at page level
(3.11), shards placed with `Component`, `Defer`, `Lazy` at page level (3.16), a server event as the event of
`on.Window(on.Event(ev, …))` (3.16), `Style`, handlers, `Bind`, `BindGroup`, `BindField`, `BindAt`, `ConfirmLeave`,
`on.Leave`, `on.Flash`, `on.Failure`, forms (`f.Attrs()`, `f.Field(path)`, `f.ErrorFor(path)`, `f.Error`,
`f.Values`, `f.Pending`, `{{ rf := f.At(key) }}`; 3.14), `@ui.NotFound(c)` (3.1), `@templ.Raw(s)` of a string the
browser computes (3.13), and every page of a `//templstack:slash` tree. In expressions: every integer type but
`uintptr`, struct literals of the module's types, `append`, `make`, `min`, `max`, a range over a string's runes and
function values as arguments (`docs/values.md`). Refused: slicing and indexing a string, `int(f)` of a float,
slicing a slice, maps, arrays, `copy`.

Not built (a page or component that holds one stays server-rendered: mark the page, classes in 2):

- typed (`MarshalText`) route and link parameters in a view, `links.ColorsColor(colors.Hex(…))`, an optional one other
  than `*string`, `&s` for a link: the page keeps `//templstack:server` with the reason (3.5);
- a variadic function literal or value; string slicing;
- a generic options struct that holds a form (`FieldOptions[T]`); `f.Field(path)` with a non-constant path in a
  generic helper (3.14);
- a flash read outside a layout (3.2); a page's Content-Type (feeds are handlers, 0).

`ctx` appears only as the first argument of a call into the framework's module: `State(ctx, …)`, `Query(ctx, …)`,
`res.Get(ctx, …)`. Anything else is a violation. The generator stops with (class `ctxRead`, and `requestRead` for
the second):

```
f(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server
ui.Request(ctx).URL.Path reads the request: take the path from the page's parameters, the query from URL state (Query), cookies, headers, the session or the viewer from a resource; or mark the component //templstack:server
```

The second form covers every function of package `ui` given `ctx` (`ui.Request`, `ui.Cookie`, `ui.Flashed`,
`ui.Session`) and any value of the request (`*http.Request`, `http.Header`, `url.Values`, `*url.URL`).
`guard.Viewer(ctx)`, `app.From(ctx)`, a service call, a package variable, Go that does not translate and a value of
a type that does not travel are violations too. For a page the way out is a resource, or `//templstack:server`.

A violation is a generation ERROR, judged per page: a page of a route tree (default mode) with a stop and no server
mark, a Go page without the mark, and a universal page whose called component stops (a `callee` stop; the component
alone is no violation) or is marked `//templstack:server`. Exempt: layouts, error pages, shards, `csr=false` and
`ssr=false` pages (their own errors remain), blocks that stop in any of those (warnings), a page whose only stops
are generator defects (a warning). Each violating page prints one error at the page and at most 3 at its stops; the
run ends with a summary and the way out (`-mark`) and exit status 1. Real output:

```
stops.templ:10:1: page TestUniversalRuleErrors.Stops is not universal: 7 constructs keep the browser from rendering it as the server does (the first 3 below; templstack generate -explain=all lists every one); rewrite them, or keep the page on the server with //templstack:server and the reason after it
stops.templ:12:7: in page TestUniversalRuleErrors.Stops: viewer(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server [ctxRead]
templstack: 3 pages are not universal; pages per class: packageVar 2, callee 1, classItem 1, ctxRead 1, fail 1, goPage 1, serverComponent 1, stmt 1
```

A Go page prints `page NAME is written in Go: the generator cannot check that the browser renders it as the server
does; write it as a templ page, or keep it on the server with //templstack:server and the reason after it`.

### What marks a template server-only

- `//templstack:server` on a page: the region is rendered by the server only, no view, navigations go through the
  server; the rule does not check it (`docs/routing.md`). Above the package clause it covers that directory's
  pages. Free words after it are its reason (`//templstack:server reads the session`; `-mark` writes `todo:
  CLASSES`). A mark on a page that needs none warns: a `todo:` mark is stale (`remove the mark`), a mark without
  a reason says `remove the mark, or write the reason after it`; one with another reason is a choice, no warning.
- `//templstack:server` on a component: its body is not checked, no view is built from it (a block in it is still a
  block, public as any: `docs/security.md`), callable from server-rendered templates only (marked pages, layouts,
  error pages, shards). A call from a universal page or block gives (class `serverComponent`): `calls X, which is
  marked //templstack:server, so the browser cannot render it; place it as an island: var x = ui.NewShard1("pkg.x",
  X) and @x.Component(a), or mark the page //templstack:server` (more than three parameters: `a shard of X with at
  most three arguments (ui.NewShard0 to ui.NewShard3)`; a component of another package: declare the shard in that
  package and place `@pkg.XShard.Component(a)`). The mark does not make the calling page pass.
- `ui.NewShardN`: an island, a server-only component placed in a universal template (3.16). Layouts stay
  server-rendered; they may read `ctx`, the session and flashes, and the rule does not check them.

### Page options

```
//templstack:page                 SSR and CSR (default)
//templstack:page ssr=false       the browser renders the first load too
//templstack:page csr=false       no runtime script
//templstack:page bare csr=false  with the layout word
```

Each word is written once and only as `false`. `ssr=true`, both words together, and either beside
`//templstack:server` are errors.

- `csr=false`: SSR only, no runtime script, no signal table. Allowed: resources, `Query` read by `Get`, plain forms,
  `ui.Head`, shards placed with `Component`. Errors, in the page and the components it calls (also of other
  packages of the module, at the call): `State`, `LiveState`, `Derived`, `LocalStorage`, `SessionStorage`,
  `Memory`, `Broadcast`, `Leader`, `Snapshot`, `Effect`, `Keep`, `Ref`, `ConfirmLeave`, every `Bind*`, every `on.*`,
  a shard placed with `Defer` or
  `Lazy`, a shard declared with `Live`, `Every` or `Debounce`: `csr=false page: X needs the browser runtime, which
  this page does not load`. Also refused, since a handler in it would silently never run: a component of another
  module, one whose package does not generate, a shard whose declaration it cannot read, a Go function (not templ's
  or the framework's) whose result implements `templ.Component` or is `templ.Attributes`, `templ.Attributer` or a
  signal, and a component or attributes that reach the template as a value (`@banner` of a variable, `@s.Body` of a
  field, `{ attrs... }` of a parameter; children and `templ.NopComponent` pass). Layouts: not checked.
- `ssr=false`: a document load answers the layouts around an empty region; the runtime reads the page's data and
  renders it. The page needs a view whose reads are known before rendering: without one `generate` fails naming
  why. Without JavaScript the visitor sees the layouts only.
- `bare`: no application layout; the framework's document wraps the page (3.11).

### What is public

- **Everything a resource returns**, every exported field, also those no template shows. The generator warns, once
  per resource and file, of an exported field of a followed read, or of a read a navigable view lists, that the
  file never reads (a count resource, 3.5); `-explain` prints `note: the view reads R` under a page whose view
  evaluates a read itself.
- **The markup of every branch** a template can render: an `if me.Admin { … }` branch is in the code module whether
  or not the visitor is an admin (behind the package's middleware for a guarded package, `docs/middlewarecode.md`). Put
  no secret in markup. A `//templstack:server` page has no view; a block in it still publishes its branches.
- **Arguments** of resources, procedures and islands come from the visitor. **The bodies** of the package functions
  and methods a template calls, and the constants they read, are in the code module too (`docs/functions.md`), and
  so is the HTML of a `templ.Raw` field. No argument is signed: authorise each one in the function.

### Where authorisation runs

Two layers, both required for every resource, procedure, form and island: the package's middleware
(`//templstack:middleware`: authenticate, coarse roles; the framework runs it for every read, also inside a page
data request), and **inside the function**: this visitor may read these arguments. Middleware wrapped around a
tree's `Handler()` does not guard resources: a wrapper that guards by path with exemptions lets a page data request
to an exempt page reach resources that `POST /_templstack/resource/NAME` refuses. Move the rule into
`//templstack:middleware`, or apply to a `POST` carrying `X-Templstack-Data: 1` the rule you apply to
`/_templstack/resource/` (`docs/pageviews.md`). Write one test per resource that reads it as an anonymous visitor,
`c.Resource(res, args...)` of `uitest`, and expects the refusal status; `c.Resources()` lists every resource of the
tree, so one test can cover them all (`docs/testingguards.md`, "Every resource refuses an anonymous visitor").

## 2. The workflow

`templstack generate -explain` prints one line per page with its mode: `SSR+CSR` (a page with a view), `SSR+CSR; CSR
navigation through the server: WHY`, `CSR, ssr=false: …`, `SSR, csr=false: no runtime`, or `SSR: WHAT` (the first
stop; `SSR: //templstack:server REASON` for a marked page); totals end `server: N (views navigate after
ui.ServerNavigation(false) only); marked //templstack:server: N (todo: N); not universal: N` and `universal rule: X
of Y pages universal; …`. `-explain=all` lists, per page, every stop with a class and a position, following into
the components the page calls (`in A > B`; each followed once), for a marked page as for any, also the arguments
and children of a call that stops (those of a `//templstack:server` component), then counts the pages each class stands on; with
`-json` one object per page (`tree`, `pattern`, `component`, `verdict`, `reason`, `stops`; a stop has `class`,
`text`, `file`, `line`, `col`, `calls`, `under`). A last section per package says which components render in the
browser. Fix one component or page by class, rerun, commit. A stop of a callee is named at the call (class
`callee`): fix the callee first.

| Class (as printed) | What stops it | What to do | § |
| --- | --- | --- | --- |
| `ctxRead`, `requestRead` | a use of `ctx` other than the first argument of a framework call; `ui.Request(ctx)`, a `context.Context` parameter, `url.Values`, `*url.URL`, `*http.Request` | read inside a resource, return fields; `Query` for the URL | 1, 3.1 to 3.3 |
| `fail` | `ui.Fail`, `ui.Redirect`, `ui.Moved` | `cx.Fail`, `cx.Redirect` in the resource | 3.1 |
| `stmt` | `a, err := load(…)`, a call for its effect, two values, `a, b := x, y`, any statement the translator refuses | resource; procedure; one value per statement | 3.1, 3.8 |
| `expr`, `pageLocal`, `unread`, `float`, `paramType` | `error` captured, a type with unexported fields, a pointer, an `int64` field, `x.ID.String()`, a field nothing reads, a product of floats, string slicing, a constant of the build target (`runtime.GOOS`: `expr` in an expression, `stmt` in a `{{ }}` statement, `initStmt` in an initializer, `forLoop` in a loop's header); `uuid.UUID`, a pointer or a `MarshalText` type as route or link parameter | resource returning a view type; `string` parameter parsed in the resource | 3.5 |
| `goPage`, `goComponent`, `serverComponent` | a page or component written in Go; a call of a component marked `//templstack:server` | templ; a shard (an island); `//templstack:server` on a page | 1, 3.4, 3.16 |
| `rowState`, `declared`, `packageVar` | `State` in a row whose first node is not the keyed element (an `@Effect` or an element before it, or no key); a package variable read in a template | `data-templstack-key`; constant, `switch` function, resource | 3.6, 3.7 |
| `outsideVar`, `handle`, `handleShadowed` | a component reads a package variable that is no handle; a page reads a ref handle or a field of a handle; a local hides a handle's name | parameters; rename | 3.9 |
| `guarded`, `guardedCode`, `foreignComponent`, `unresolved` | a component or a shard behind middleware the caller does not run, or (`guardedCode`) of a package whose route tree does not generate; of another module; of a package that does not generate | move it out of the guarded directory or put the page behind it, or fix the route tree's error; templ; a shard | 3.9, 3.16 |
| `styleExpr`, `classItem`, `classExpr` | `style={ … }`; a class item that is no string, `[]string`, `templ.KV`, `templ.Classes` | `Style(...)`, a class; `string(x)` | 3.10 |
| `attrsSpread`, `attrName`, `componentValue`, `children`, `genericComponent` | a `templ.Attributes` map from a helper or outside, a computed attribute name, a component value made in Go or held in a field of a struct not built at the call, `templ.GetChildren`, a type-parameter value read | the `templ.Attributes` literal at each spread, or a component with the element (3.10); templ; the struct literal at the call; children or an argument | 3.9, 3.10 |
| `doctype`, `headBlock`, `headChild`, `uiHead`, `uiComponent` | a component writes the document; `ui.Head` inside a block or with elements it refuses; `ui.Styles()` or `ui.Scripts()` in a block; another component of package `ui` | drop the shell; `ui.Head` at page level | 3.11 |
| `rawHtml`, `form`, `password`, `marker` | `templ.Raw` of HTML the browser cannot compute or with errors; a form spread the generator cannot follow (a non-constant `Field` path, a generic `Field`); a password input whose form or path it cannot follow; a handler or option the browser cannot write | return the HTML from a resource; follow the stop's text | 3.13, 3.14 |
| `shard`, `shardDecl`, `eventName`, `shardFallback`, `query`, `storage`, `snapshot`, `derived` | a shard placed in a block, declared or named where the generator cannot read it, with a fallback that is no component call; a server event whose name is not constant; `Query`, storage, `Snapshot` declared in a block; `Derived` that reads no state | place and declare at page level; `var x = ui.NewShardN(…)`, `var ev = ui.NewEvent("name")` | 3.10, 3.16 |
| `textType`, `script`, `styleElement`, `forLoop`, `typeSwitch`, `fallthrough`, `initStmt`, `recursive`, `nestedBlock`, `rawText`, `foreignNS`, `attrContext` | `{ v }` of a type with `String()` or `Error()`; `<script>`, `<style>`; a range over a map or channel; a type switch; `fallthrough`; an attribute in the event, `srcdoc`, `srcset` or animation context; a block inside `<svg>` | `{ v.String() }` when it translates (3.12); a stylesheet (`docs/styles.md`), a layout or an island; the resource returns a slice; `switch` on a value; a constant attribute or a handler | 3.12 |
| `static` | a block holds a block marked `//templstack:static`, itself or through a component | remove the mark, or move the marked block out of the outer one | – |
| `shadowRoot` | a `<template shadowrootmode>`, also in the constant HTML of `templ.Raw`, or a `<template>` with a spread whose names are unknown there: the browser attaches a declared shadow root only while it parses a document | attach the root from a script of yours, with `host.attachShadow({ mode: "open" })` (loading one: `docs/files.md`); `//templstack:server` on the page, which navigations then load as a document (`docs/navigation.md`) | – |
| `csrFalse`, `server` | the page is `csr=false` or marked | none: its choice | 1 |
| `skipped`, `otherStop` | the generator failed or does not know the stop | report the line to the framework session | – |

The numbers in the last column are recipes, in `docs/migrationrecipes.md` (3.14 to 3.17: `docs/migrationforms.md`).

A page with a view that renders in the browser but navigates through the server says so after `SSR+CSR;`:
`CSR navigation through the server: WHY (at FILE:LINE:COL)`. The page works; its navigations make one more request.
R is a resource, as `status`, or `status through card` when the component `card` reads it. WHY, as printed:

| WHY | Where the read stands | Recipe |
| --- | --- | --- |
| `reads R in a branch` | an `if`, `switch` or `select` body | 3.18 |
| `reads R in a row` | the body of a `for` | 3.18, 3.20 |
| `reads R in children, which the component renders where and as often as it chooses` | the children of a component call, `@section(t) { @card() }` | 3.20 |
| `reads R in a function literal, which rendering may call` | a `func` in the template | 3.18 |
| `reads R in the second operand of && or \|\|, which may not run` | the right side of `&&` or `\|\|` | 3.18 |
| `passes R on whole: a component or a function may read it while rendering` | a resource handle passed as a value | 3.18 |
| `reads R with an argument that depends on the read of R2` (or `…on S, which only rendering gives`, `…that uses state S otherwise than by Get`, `…the browser cannot compute: ERR`) | an argument of the read that the page cannot know before it renders | 3.18 |

A component that stands at page level and has the read in one of these places is named first: `renders card, which
reads status in a branch`.

## 3. Recipes

The recipes are in `docs/migrationrecipes.md`; the numbers in this guide (3.1 to 3.20) are its sections; 3.14 to 3.17
are in `docs/migrationforms.md`. Each recipe
carries its tag: class, pages stopped in the measurement (larger / smaller).

- 3.1 A page that loads at the top
- 3.2 The viewer and other request-derived values
- 3.3 Pagination and search from the URL
- 3.4 A page or component written in Go
- 3.5 A type the template cannot hold
- 3.6 Rows that hold state need a key
- 3.7 Static content in a package variable
- 3.8 `{{ }}` statements
- 3.9 Components that take handles and values
- 3.10 Children, spreads, `class`, `style`, structs
- 3.11 The document: `bare` pages, `ui.Head`, `ui.Styles()`
- 3.12 Dates, money, counts, plural, case, methods
- 3.13 Markdown, computed HTML, icon sets
- 3.14 Forms
- 3.15 A live shard that carries data
- 3.16 What stays a shard; server events
- 3.17 A mutation that refreshes what the page shows
- 3.18 Where a resource is read: at page level or inside a component
- 3.19 Files of a set in a template
- 3.20 A wrapper component around components that read resources

## 4. Order of work

Most app-side work uses the framework as it is. Do it first, in this order, committing after each step.

1. Upgrade, regenerate everything in one run, `-mark`, save `-explain=all` (0). Fix pages whose component writes the
   document (3.11).
2. **Shared components, leaves first**: icons, headings, cards, rows, pager, heart, dialog, title. Values instead of
   `ctx` and `url.Values` reads; handles as parameters or read in the component (3.2, 3.3, 3.9).
3. **Resources and view types per section**: the viewer resource, then the list and detail resources of one section
   (3.1, 3.5).
4. **Pages of that section**, one at a time: `res.Get` instead of the load, no `ctx` reads, `Fail` and `Redirect` in
   the resource, retyped parameters, keyed rows (3.6), static content (3.7). Go pages become templ (3.4). Remove the
   page's `todo:` mark and run `templstack generate ./...`.
5. **Shape B**: live shards one at a time (3.15).
6. Rerun `-explain=all` after each step. A page you leave marked gets a reason a person can read (typed route
   parameters, a flash read in a page): `todo:` marks are for pages you have not reached.

In development (`TEMPLSTACK_DEV=1`) the runtime renders each page that has a view with the browser's code on first
load and reports the first difference from the server's markup in the console, prefixed `templstack: page PATH:`
(`docs/dev.md`, "The check of a page's view"). Open every such page once and read the console. Browser-rendered
navigations are not checked.

At start-up `ui.Assets()` (which a tree's `Handler()` builds) panics for a view whose handle was never created (`ui:
the view of page P: its handle H was never created: assign it in its declaration, or in an init function of its
package`): assign every resource, procedure, stream, form and shard variable a page names there, never in `main`.

## 5. What cannot be universal, and how to mark it

| Content | Mark |
| --- | --- |
| Server-made page: raw HTML from Go, request values, a side-effect render, typed route parameters | `//templstack:server REASON` on the page |
| Component that reads `ctx`, runs Go components, writes raw HTML from Go, or has side effects | `//templstack:server` on it; place it from universal templates through a shard (1, 3.16) |
| Markup only the server makes, loaded after first render (its arguments are the visitor's: check them) | an island: `ui.NewShardN` with `Component`, `Defer`, `Lazy`, `Live`, `Every` (3.16) |
| Legal, landing or print page, no JavaScript | `//templstack:page csr=false` |
| Page whose first server render would be wrong, or a heavy tool behind a sign-in | `//templstack:page ssr=false` (no guard: the sign-in is the package's middleware; the view's markup is public outside one, and each resource answers by its own checks) |
| A part that must differ before the runtime binds (a chart) | `{{ mounted := State(ctx, false) }}` and `on.Mount`; no new word |
| Cookies, flashes, sessions set while rendering; zone-aware dates, relative time, `time.Now()` | a form or a procedure; a string from the resource; a flash in the root layout |
| A feed, a sitemap, plain text, JSON | an `http.Handler` beside the tree, or `//templstack:handler GET` (0) |

## 6. Checklists

### Shape A: loads at the top of templates

- [ ] Each loading `{{ x, err := svc.Load(ctx, …) }}` and Go page: a resource returning a view type, read with
  `res.Get(ctx, args)`; authorisation inside it; one anonymous-visitor test per resource (`c.Resource`).
- [ ] `ctx` reads in components: a `viewer` resource, or values and handles as parameters; URL reads: `Query`
  signals as resource arguments.
- [ ] `uuid.UUID`, `time.Time`: `string` and ms, parsed in the resource; `ui.Fail`, `ui.Redirect`: `cx.Fail`,
  `cx.Redirect`; `ui.NotFound(c)` where the template decides.
- [ ] Go pages and components, package variables, `style={}`, keyless rows: 3.4 to 3.8, 3.10. Dates and money:
  `format`. Raw HTML: `templ.Raw(s)` or an island.
- [ ] No shell, `ui.Styles()` or `ui.Scripts()` in a page or its components; title in `ui.Head`; `csr=false` where
  no runtime is wanted.
- [ ] Forms: options structs split, file fields without `f.Values`, no hand-written aria (3.14); tests that assert
  exact markup use `Clean()` (3.6).

### Shape B and both

- [ ] Live shards of data: a live resource, `ui.Invalidate(res)`, `Audience` as `ui.Live(ui.Audience(fn))` plus the
  function's own check; a render with a side effect becomes a procedure; procedures: `cx.Refresh(res)`,
  `ui.Refreshes(res)` (not where it signs in or out). `uitest`: `ShowingResources`, `Carried`, `Listening`.
- [ ] `-explain=all` shows no stop except behind a mark with a reason you chose; every `todo:` mark is removed; the
  development check is silent; the application starts (no view names a handle never created, no file set made in
  `main`); every resource, procedure, form and island checks its arguments.
