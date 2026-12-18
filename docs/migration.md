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
   `templstack_forms_templ.go` files.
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
parameter, `SET.URL("constant")` of a file set (3.19), `Query`, `QueryFlag`, `LocalStorage`, `SessionStorage` and
`Snapshot` at page level (not inside an `if`, `for` or `switch` over state, not in a shard), `ui.Head` at page level
(3.11), shards placed with `Component`, `Defer`, `Lazy` at page level (3.16), a server event as the event of
`on.Window(on.Event(ev, …))` (3.16), `Style`, handlers, `Bind`, `BindGroup`, `BindField`, `BindAt`, `ConfirmLeave`,
`on.Leave`, `on.Flash`, `on.Failure`, forms (`f.Attrs()`, `f.Field(path)`, `f.ErrorFor(path)`, `f.Error`,
`f.Values`, `f.Pending`, `{{ rf := f.At(key) }}`; 3.14), `@ui.NotFound(c)` (3.1), `@templ.Raw(s)` of a string the
browser computes (3.13), and every page of a `//templstack:slash` tree. In expressions: every integer type but
`uintptr`, struct literals of the module's types, `append`, `make`, `min`, `max`, a range over a string's runes and
function values as arguments (`docs/values.md`). Refused: slicing and indexing a string, `int(f)` of a float,
slicing a slice, maps, arrays, `copy`.

Not built (a page or component that holds one stays server-rendered: mark the page, classes in 2):

- typed (`MarshalText`) and optional (`*string`) route and link parameters in a view, `links.ColorsColor(colors.Hex(…))`
  and `links.Docs(nil)`: the page keeps `//templstack:server` with the reason (3.5);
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
  `Snapshot`, `Effect`, `Keep`, `Ref`, `ConfirmLeave`, every `Bind*`, every `on.*`, a shard placed with `Defer` or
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
  or not the visitor is an admin (behind the package's middleware for a guarded package, `docs/middleware.md`). Put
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
`c.Resource(res, args...)` of `uitest`, and expects the refusal status.

## 2. The workflow

`templstack generate -explain` prints one line per page with its mode: `SSR+CSR` (a page with a view), `SSR+CSR; CSR
navigation through the server: WHY`, `CSR, ssr=false: …`, `SSR, csr=false: no runtime`, or `SSR: WHAT` (the first
stop; `SSR: //templstack:server REASON` for a marked page); totals end `server: N (views navigate after
ui.ServerNavigation(false) only); marked //templstack:server: N (todo: N); not universal: N` and `universal rule: X
of Y pages universal; …`. `-explain=all` lists, per page, every stop with a class and a position, following into
the components the page calls (`in A > B`; each followed once), then counts the pages each class stands on; with
`-json` one object per page (`tree`, `pattern`, `component`, `verdict`, `reason`, `stops`; a stop has `class`,
`text`, `file`, `line`, `col`, `calls`, `under`). A last section per package says which components render in the
browser. Fix one component or page by class, rerun, commit. A stop of a callee is named at the call (class
`callee`): fix the callee first.

| Class (as printed) | What stops it | What to do | § |
| --- | --- | --- | --- |
| `ctxRead`, `requestRead` | a use of `ctx` other than the first argument of a framework call; `ui.Request(ctx)`, a `context.Context` parameter, `url.Values`, `*url.URL`, `*http.Request` | read inside a resource, return fields; `Query` for the URL | 1, 3.1 to 3.3 |
| `fail` | `ui.Fail`, `ui.Redirect`, `ui.Moved` | `cx.Fail`, `cx.Redirect` in the resource | 3.1 |
| `stmt` | `a, err := load(…)`, a call for its effect, two values, `a, b := x, y`, any statement the translator refuses | resource; procedure; one value per statement | 3.1, 3.8 |
| `expr`, `pageLocal`, `unread`, `float`, `paramType` | `error` captured, a type with unexported fields, a pointer, an `int64` field, `x.ID.String()`, a field nothing reads, a product of floats, string slicing; `uuid.UUID`, a pointer or a `MarshalText` type as route or link parameter | resource returning a view type; `string` parameter parsed in the resource | 3.5 |
| `goPage`, `goComponent`, `serverComponent` | a page or component written in Go; a call of a component marked `//templstack:server` | templ; a shard (an island); `//templstack:server` on a page | 1, 3.4, 3.16 |
| `rowState`, `declared`, `packageVar` | `State` in a row whose element has no key; a package variable read in a template | `data-templstack-key`; constant, `switch` function, resource | 3.6, 3.7 |
| `outsideVar`, `handle`, `handleShadowed` | a component reads a package variable that is no handle; a page reads a ref handle or a field of a handle; a local hides a handle's name | parameters; rename | 3.9 |
| `guarded`, `foreignComponent`, `unresolved` | a component behind middleware the caller does not run; of another module; of a package that does not generate | move it out of the guarded directory or put the page behind it; templ; a shard | 3.9, 3.16 |
| `styleExpr`, `classItem`, `classExpr` | `style={ … }`; a class item that is no string, `[]string`, `templ.KV`, `templ.Classes` | `Style(...)`, a class; `string(x)` | 3.10 |
| `attrsSpread`, `attrName`, `componentValue`, `children`, `genericComponent` | a `templ.Attributes` map from outside, a computed attribute name, a component value made in Go or held in a field of a struct not built at the call, `templ.GetChildren`, a type-parameter value read | literal inside the template; templ; the struct literal at the call; children or an argument | 3.9, 3.10 |
| `doctype`, `head`, `headBlock`, `headChild`, `uiHead`, `uiComponent` | a component writes the document; `ui.Head` inside a block or with elements it refuses; `ui.Styles()` or `ui.Scripts()` in a block; another component of package `ui` | drop the shell; `ui.Head` at page level | 3.11 |
| `rawHtml`, `form`, `marker` | `templ.Raw` of HTML the browser cannot compute or with errors; a form spread the generator cannot follow (a non-constant `Field` path, a generic `Field`); a handler or option the browser cannot write | return the HTML from a resource; follow the stop's text | 3.13, 3.14 |
| `shard`, `shardDecl`, `eventName`, `shardFallback`, `query`, `storage`, `snapshot`, `derived` | a shard placed in a block, declared or named where the generator cannot read it, with a fallback that is no component call; a server event whose name is not constant; `Query`, storage, `Snapshot` declared in a block; `Derived` that reads no state | place and declare at page level; `var x = ui.NewShardN(…)`, `var ev = ui.NewEvent("name")` | 3.10, 3.16 |
| `textType`, `script`, `styleElement`, `forLoop`, `typeSwitch`, `fallthrough`, `initStmt`, `recursive`, `nestedBlock`, `rawText`, `foreignNS`, `attrContext` | `{ v }` of a type with `String()` or `Error()`; `<script>`, `<style>`; a range over a map or channel; a type switch; `fallthrough`; an attribute in the event, `srcdoc`, `srcset` or animation context; a block inside `<svg>` | `{ v.String() }` when it translates (3.12); a stylesheet (`docs/styles.md`), a layout or an island; the resource returns a slice; `switch` on a value; a constant attribute or a handler | 3.12 |
| `csrFalse`, `server` | the page is `csr=false` or marked | none: its choice | 1 |
| `defect`, `skipped`, `otherStop` | the generator failed or does not know the stop | report the line to the framework session | – |

## 3. Recipes

Each tag: class, pages stopped in the measurement (larger / smaller).

### 3.1 A page that loads at the top (`ctxRead`, `fail`, `stmt`, `expr`: 31, 17, 33 / 5, 2)

Before: the page calls `load(ctx, id, guard.Viewer(ctx))`, which returns two results, decides from `err`, and a Go
component picks `ui.Fail(status)`. After, loading and the decision live in a resource that returns a **view type**:

```go
type CourseView struct {
	ID, Title, Intro string
	DueMs, PriceCents int // Unix milliseconds; cents
}

var course = ui.NewResource1("courses.show", func(cx *ui.Cx, id string) (CourseView, error) {
	c, err := courses.Load(cx, id, guard.Viewer(cx)) // parses id, checks the viewer may read it
	switch {
	case errors.Is(err, courses.ErrNotFound), errors.Is(err, courses.ErrForbidden):
		cx.Fail(http.StatusNotFound)
		return CourseView{}, nil
	case err != nil:
		return CourseView{}, err
	}
	return viewOf(c), nil
})
```

```templ
templ Show(id string) {
	{{ c := course.Get(ctx, id) }}
	@ui.Head() { <title>{ c.Title } · Site</title> }
	<h1>{ c.Title }</h1>
	<p>{ c.Intro } { Day(c.DueMs) } { Price(c.PriceCents) }</p>
}
```

The `err` branch disappears: a failure ends the render as `ui.Fail` did. The template has no `ctx` read, no `error`,
no domain type. View type rules: 3.5. Float products are computed in the resource (class `float`).

Failures move into the resource: `@ui.Fail(404)` is `cx.Fail(404)` (nearest error page, not logged; a missing
record is `cx.Fail(404)` in the by-id resource); `@ui.Redirect(to)` and a moved slug are `cx.Redirect(to)`; an error
that is a failure is `return zero, err` (500, logged with the resource's name); "no results" is a field (`Empty
bool`). A resource whose function calls `cx.Fail(200)` is a 500. A page whose only job is to refuse or redirect
reads a resource whose function calls `cx.Fail(403)`, `cx.Fail(410)` or `cx.Redirect(to)`; the result is a dummy
`string` the template writes (`examples/statuses`, `gone`). A resource cannot call another resource's `Get` (panic:
`Get needs the ctx of a component`): share a plain Go helper between the two functions. In a universal template
`ui.Fail`, `ui.Redirect` and `ui.Moved` stop it (class `fail`):

```
calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server
```

Where the template decides from data, `@ui.NotFound(c)` stays: `c` is a call of a component of the module, or `nil`;
the document load answers 404 with `c`'s HTML (not the error page's), a view navigation's answer stays 200 and the
browser renders `c` (`examples/statuses/thing`):

```templ
{{ found := thing.Get(ctx, name) }}
if found == "" {
	@ui.NotFound(noThing(name))
} else {
	<h1>{ found }</h1>
}
```

An `err` that the page shows becomes a `string` field of the view type. Answer "missing" and "not yours" alike when
existence is private. Every resource is an endpoint anyone calls directly, with any arguments: a check the page made
once at its top (`@ui.Fail(403)`, a refusing resource read first) covers no other read. Each resource checks itself.

### 3.2 The viewer and other request-derived values (`ctxRead`: 31 / 5)

A resource reads cookies and the session (`cx` is a `context.Context`); it cannot set cookies, flash or start
sessions, and `ui.Flashed` in it panics. Read the viewer there and return fields (`examples/sessions`):

```go
var viewer = ui.NewResource0("session.viewer", func(cx *ui.Cx) (ViewerView, error) {
	v := guard.Viewer(cx)
	return ViewerView{Name: v.Name, Admin: v.Role == guard.Admin}, nil
})
```

A helper component that reads the viewer from `ctx` either reads the resource itself, `{{ me := viewer.Get(ctx) }}`
in its body, or takes the values (`templ AdminLink(admin bool)`) and the page fills them, `@AdminLink(me.Admin)`.
Both work; where the read stands decides whether the page navigates in the browser (3.18). The branch's markup is
public; the admin procedures, and a resource read only inside the branch, check the role themselves. Prefer data per
visitor in the row: a field `Faved bool` that the list resource computes for this viewer beats a component that asks.

In a resource's function `cx.Request()` is the page's GET only while the server renders the page; on a page data
request, a view navigation and a refetch it is the resource endpoint's request (`POST /_templstack/resource/NAME`,
no query). A "return to this page" value cannot come from it: pass the path as an argument (a page parameter).

A flash (`ui.Flashed`) is read in the root layout: layouts are server-rendered and may read the request
(`examples/forms`, `Layout`). Cost: the navigation after a flash goes through the server (the frame differs).

### 3.3 Pagination and search from the URL (`requestRead`: 20 / 1)

Before: `ui.Request(ctx).URL.Query()`, and a pager taking `url.Values`. After: URL state signals, passed as resource
arguments; the pager takes numbers and a link function:

```templ
{{ q := Query(ctx, "q", "") }}
{{ page := Query(ctx, "page", 1) }}
<input type="search" { Bind(q)... }/>
<ul>
	for _, p := range posts.Get(ctx, q.Get(), page.Get()).Rows {
		<li data-templstack-key={ p.ID }>{ p.Title }</li>
	}
</ul>
@Pager(posts.Get(ctx, q.Get(), page.Get()).Pages, page.Get(), func(n int) string {
	return "/posts?q=" + url.QueryEscape(q.Get()) + "&page=" + strconv.Itoa(n)
})

templ Pager(count, current int, link func(page int) string) {
	<nav>
		for n := 1; n <= count; n++ {
			<a href={ templ.SafeURL(link(n)) } aria-current?={ n == current }>{ strconv.Itoa(n) }</a>
		}
	</nav>
}
```

`Query` takes `int`, `float64`, `string`, `bool`; `QueryFlag` is the presence of a key (`docs/urlstate.md`). A value
over 1024 bytes, a repeated key or a malformed value gives the initial value. A resource never sees the page's URL
and clamps `page` itself. `templ.SafeURL(link(n))` is the shape `internal/coherence/pages/view/kit/pager.templ` runs. The link function is a function of the module, a literal or a parameter passed on; it may
capture values, never a signal, a form or a handle (`docs/values.md`, "Function values"). Build the query with
`url.QueryEscape` (`url.Values` is a stop; `templ.URL` and `url.PathEscape` translate too). A read in the loop
header follows the signals; a `{{ rows := … }}` read is made once with their initial values. Declare `Query` at
page level, not in an `if`, `for` or `switch` over state.

### 3.4 A page or component written in Go (`goPage`, `goComponent`: 15, 6 / 0)

A page that is a Go function returning a component becomes a templ page with the same route and `//templstack:page`
line (class `goPage`): `func Terms() templ.Component { … }` becomes `templ Terms() { … }` with the markup written
out. If it must stay Go, put `//templstack:server` and its reason in its doc comment beside `//templstack:page`. A
component written in Go (class `goComponent`, as `@shared.Failed(ctx, err)`) cannot render in the browser: make it a
templ component with values as parameters (`Failed(msg string)`; the decision is `cx.Fail`, 3.1), or place it as a
shard (3.16). `//templstack:server` on a component (1) is for components that stay server-made, not to silence a stop.

### 3.5 A type the template cannot hold (`expr`, `paramType`, `unread`: 33, 3 / 2)

Typical stops: `capturing err of type error`, `reading a field of X with the unexported field f`, `calling
c.ID.String`, a `time.Time` or `uuid.UUID` field, a pointer. Before: `{ post.Author.DisplayName() } · {
post.ID.String() } · { post.Created.Format("2006-01-02") }`. After: the resource returns `PostView{ID, Author string;
CreatedMs int}` and the template writes `{ p.Author } · { p.ID } · { Day(p.CreatedMs) }`.

Route parameters of a universal page are `string`, `int`, `[]string`: any other type (`uuid.UUID`, a type with
`UnmarshalText`, a pointer for an optional parameter) stops the page (class `paramType`). Take a `string` and parse
it in the resource; an invalid id is `cx.Fail(404)`; an optional parameter is `""` or `0`. Typed links are the same:
`links.X(…)` with a typed or optional parameter stops the view (`calling links.ColorsColor, whose parameter hex has a
type of the application`; `parameter lang of links.Docs of type *string`), and such a page keeps `//templstack:server`
with the reason (`//templstack:server typed route parameter`). Links with `string`, `int` and rest parameters
translate, `links.Files(parts...)` too.

A struct with an unexported, embedded or tagged field cannot travel, also nested in a view type. Only `int` travels
between server and browser (resource results, signals, procedure arguments, `f.Values`): an `int64` or `uint` field
is refused with a message naming it; make it `int` in the view type, converting in the resource. Inside expressions
and the functions a template calls every integer type translates, with Go's wrapping; `int(f)` of a float stays
refused (`format.Fixed`). A field no template reads makes the generator warn (`unread`): remove it. A page that
reads a resource only for `len(…)` gets the warning whenever the view type has fields: add a count resource that
returns an `int`. Slices of domain types become slices of view types. Slicing and indexing a string do not
translate: `strings.Split`, `strings.Index`, or build the value in the resource.

### 3.6 Rows that hold state need a key (`rowState`, `declared`: 8 / 0)

A loop whose rows declare `State` stops the page when the row's element has no key: `<li>{{ open := State(ctx,
false) }}…</li>` becomes `<li data-templstack-key={ r.ID }>…` (or an `id`), unique per row (3.5). When the row is a
component call, the key is that of the element the component starts with. Rows with buttons or handlers rendered
from resource data need the key too. The output then carries the key attribute and render markers: a test that
asserts exact markup reads `Clean()` of the `uitest` answer, which drops every `data-templstack-*` attribute and the
markers. A bare `{ res.Get(ctx).Name }` writes `ts$` markers around the text and a `{{ x := res.Get(ctx) }}` local
does not: assert on `Clean()`.

### 3.7 Static content in a package variable (`packageVar`: 6 / 1)

A package-level variable read in a template is refused: it may change after start. Three forms, by shape:

- a scalar or text: a `const`, which every expression may read;
- a table by name (icon name to string, status to label): a function with a `switch` that returns one constant per
  case; its body is public and each expression that reaches it carries a copy, so call it from few places;
- a list of structs (benefits, links, licences): a resource without arguments (`ui.NewResource0("site.benefits",
  …)`) that returns the list as view types, read with `for _, b := range benefits.Get(ctx) { … }`.

A file of a `ui.Files` set is no package variable: 3.19.

### 3.8 `{{ }}` statements (`stmt`: 3 / 1)

Allowed when they translate: `x := expr`, `var`, `=`, `op=`, `++`, `--`, `if`, `switch`, `for`, writing locals the
template declared (`docs/expressions.md`). One statement per `{{ }}`. A refused statement is class `stmt`:

- `a, err := f()`, `v, ok := m[k]`, `_, ok := favesOf(ctx)`: two values from one expression. The load is a resource;
  its `err` is `cx.Fail` or a returned error; the `ok` is a field of the result (3.1).
- `{{ openItem(ctx, id) }}`, a helper called for its effect: a render has no effects. What the template needs from
  the helper becomes part of the resource; an effect (a visit counted) is a procedure called from a handler: `<div {
  on.Mount(func() { visit.Call(id) })... }></div>`. A resource only reads. The procedure is an endpoint: it checks
  that this visitor may open `id` (the page's own checks no longer stand before it), and anyone calls it at will.
- `a, b := x, y` in a template: one assignment per statement. A write to a field, index, state, captured or package
  variable: a local. A component that assigns to its PARAMETER (`id = …`) writes a local of ANOTHER name (`eid`).
- `cmp.Or(a, b)` does not translate: a small function of the package (`func fieldID(id, name string) string`,
  `examples/field_component`).

### 3.9 Components that take handles and values (`outsideVar`, `handle`: 3 / 5)

A component takes values. Before, `Heart(trackID string)` read the viewer's favourites from `ctx` and called the
package-level `toggleFav`. After, `faved` comes from the row view type and the handle is a parameter:

```templ
templ Heart(trackID string, faved bool, toggle ui.Proc1[string, bool]) {
	<button { on.Click(func() { toggle.Call(trackID) })... }>
		if faved { ♥ } else { ♡ }
	</button>
}
```

The caller writes `@Heart(t.ID, t.Faved, toggleFav)`; the procedure calls `cx.Refresh(listTracks)` and the row's
`Faved` follows. A procedure, stream, resource, form or shard handle passed as an argument of a component works. So
does a component that reads a procedure, stream, resource, form or shard its OWN package declares as a package
variable, or ANOTHER package exports (`kit.Loud.Call(s)`, `kit.Loud.Pending()`), called from its package or another:
the generated code passes the handle on. A handle passed to a Go function is refused (`… a handle goes to a
component, not to a function: call its methods in the template, or pass the values they return`). A page or
component holds a shard handle with `Pending`, `Failed` and `Refresh` as for any handle (3.16):

```templ
<button { on.Click(func() { results.Refresh() })... } aria-busy?={ results.Pending() }>again</button>
<p class="failed">{ results.Failed() }</p>
```

A local variable that hides the handle's name stops the call (class `handleShadowed`: `calls X, which reads save, a
handle its package declares, which a variable of the same name hides here: rename one of them`). A component that
reads a package variable that is no handle stops (class `outsideVar`: `calls X, which reads Y, a variable outside
its parameters`): make it a parameter. A page that reads a ref handle, or a field of a handle, stops (class
`handle`: `uses X, a T, which a page view cannot hold yet`).

Components of other files and packages of the module render in the browser with their own `State`, handlers and
markers: no change needed. Three cases stay server-rendered, with a warning naming the component: another module
(`foreignComponent`), written in Go (`goComponent`, 3.4), and a guarded package called by a caller that did not run
its middleware (`guarded`: move the component out of the guarded directory or put the caller behind the middleware,
`docs/middleware.md`).

### 3.10 Children, spreads, `class`, `style`, structs (`styleExpr`: 6 / 0; the rest built)

Nothing to change for the forms below; they render in the browser.

- Children and component values made by templates work, also forwarded (`{ children... }` inside a call's
  children) and stored in a local (`{{ c := Chip("a") }}`, `@c`). A component value made in Go (`templ.Raw` in Go,
  a function returning `templ.Component`) is a stop (class `componentValue`).
- A struct of values and components works when it is written at the call: `@Card(kit.CardOptions{Title: "t",
  Actions: Buttons(), Footer: templ.NopComponent})`, every component field given; the callee renders `@o.Actions`,
  reads `o.Title` and passes `o.Footer` or `o` on. A struct built elsewhere and passed in (a package variable, a
  parameter forwarded from Go), one that leaves a component field out, or one with an embedded or unexported field
  stops: write the literal in the call, or pass the component as the call's children or as an argument of its own.
- `class={ … }` takes `string`, `[]string`, `templ.KV(name, bool)` and `templ.Classes(...)` of those. A named string
  type: `string(x)`. A `map[string]bool`: one `templ.KV` per class. A `css` template: a stylesheet class.
- A `templ.Attributes` spread works for a literal with constant keys (values `string`, `int`, `float64`, `bool`,
  `templ.SafeURL`, `templ.KV`), a local made from one, or a parameter that callers pass so: `@Dialog(false,
  templ.Attributes{"aria-modal": true})`. Handlers and triggers of package `on`, `Class(...)`, `Bind`, a ref's
  `Attr()` and `Join` pass as `templ.Attributer` or `templ.Attributes` parameters too (the handler runs in the
  caller's scope). A map from a resource or from outside the template stops: a map never travels.
- `style={ … }` (class `styleExpr`) becomes a constant `style="…"`, a class, or `{ Style("color: red", "width",
  w)... }`.
- Supported too: `Ref`, `.Attr()`, `Derived` (it must read state), `Keep`, generic components (they pass
  type-parameter values on, never write them as text), initializers, `for range n`, `for cond`, three-clause `for`.

### 3.11 The document: `bare` pages, `ui.Head`, `ui.Styles()` (`doctype`, `head`: 2 / 0)

Pages never write the document. A page whose tree has no root layout, or a page marked `bare`, is wrapped in the
framework's default document (`ui.Document`): `<!DOCTYPE html><html lang="en-US">`, charset, viewport, `ui.Styles()`
for a program with a stylesheet, `ui.Scripts()`, no title. `ui.Lang("pt-BR")` at start-up sets another language (a
BCP 47 tag, one for the whole application, panics when malformed; `ui.Lang("")` restores `en-US`); a language per
visitor, body classes, a favicon, fonts or an own script need a root layout. A page or error page whose own
template, or a component it calls, writes `<!DOCTYPE>`, `<html>`, `<head>` or `<body>`, or calls `ui.Styles()` or
`ui.Scripts()`, is a generation ERROR at the call:

```
calls frame, which writes a doctype (at page.templ:37:2): pages do not write the document: the root layout or the framework's default document writes it; remove <!DOCTYPE>, <html>, <head> and <body> and set the title with ui.Head
calls scripts, which calls ui.Scripts (at page.templ:51:4): the layout or the framework's document writes it: remove it
```

A `bare` page adds: `the old //templstack:page bare is a page without a layout, whose document the framework writes
with its scripts: for a page without the runtime write //templstack:page csr=false`. Go pages and Go components are
not checked: `ui.Document` fails the render of one that starts with those elements. Before: `//templstack:page bare`
on `Offline`, which calls a component that writes the whole document. After: drop the shell, set the title with
`ui.Head`, move body attributes to a wrapping element, remove `ui.Styles()` and `ui.Scripts()`; add `csr=false` when
the page must carry no runtime:

```templ
//templstack:page bare csr=false
templ Offline() {
	@ui.Head() { <title>Offline</title> }
	<div class="plain"><h1>Offline</h1></div>
}
```

`ui.Head` takes `title`, `meta` and `link` elements (also under an `if` or `for` that reads no state), at page
level, outside an `if`, `for` or `switch` over state. A `meta`'s `name`, `property`, `itemprop` and a `link`'s `rel`,
`as` are constants; a `meta` must be descriptive (`description`, `keywords`, `robots`, `og:`, `twitter:`);
`http-equiv`, stylesheet links and scripts are refused (use the root layout). Texts may be parameters, constants and
resource results (`<title>{ c.Title } · Site</title>`, 3.1). A title component takes values and no children:
`templ Title(text string) { @ui.Head() { <title>{ text } · Site</title> } }`, called as `@pagehead.Title(c.Title)`;
forwarding `{ children... }` into `ui.Head` is not covered.

### 3.12 Dates, money, counts, plural, case, methods

Package `github.com/yspoof/templstack/format` has one Go and one JavaScript implementation (`docs/format.md`). Wrap
it in package functions, which translate:

```go
func Day(ms int) string      { return format.Date(ms, format.DMY, -180) }
func Price(cents int) string { return format.Money(cents, format.BRL) }
```

- `format.Date(ms, layout, offsetMinutes)`: `ms` is Unix milliseconds. Layouts: `ISODate`, `ISODateTime`, `DMY`,
  `DMYHM`, `MDY`, `HM`, `HMS`, `DateLongEN` and the `…PT` and `…EN` forms (`docs/format.md`); another constant is a
  translation error. The offset is **fixed** (BRT is -180): an instant before 2019 inside a former daylight-saving
  period shows one hour off. Zone rules, relative time and `time.Now()` are computed in the resource and travel as
  a string.
- `format.Money(cents, currency)` for `BRL` and `USD` only; another currency is `format.Decimal(cents, 2,
  format.PT)` plus a literal. Also `format.Number`, `format.Fixed(f, places, style)`, `format.Plural(n, one, other)`,
  `format.UpperFirst`; `strings.ToUpper` and `strings.ToLower` give Go's result in the browser.
- No `fmt.Sprintf`, `strings.Title`, `strings.EqualFold`, `url.Values`, maps, `cmp.Or`: join with `+`,
  `strconv.Itoa` and the functions above. A function with a variadic parameter (`func joined(prefix string, parts
  ...string)`) and the generated `links.X(…)` functions translate; the body may not `append` to the variadic
  parameter, and a variadic function literal or value is refused.
- Methods with a value receiver on a named type of the module (no unexported fields in the receiver) translate: `{
  p.Label() }`, also `{ v.String() }`. A pointer receiver, a promoted method, a call through an interface and
  generic types are refused (`docs/functions.md`). The method's body is public.

Anything else: the resource returns the ready string.

### 3.13 Markdown, computed HTML, icon sets (`rawHtml`: 1 / 5)

The resource renders and sanitises; the template writes the string: `@templ.Raw(p.BodyHTML)` is universal when the
argument is a string the browser computes: a resource field, a parameter, a constant, a function that translates.
`templ.Raw(s, err)` and HTML the browser cannot compute are refused (class `rawHtml`: `writes templ.Raw of HTML the
browser cannot compute (MESSAGE): return the HTML from a resource, or place it through a shard`). Write a balanced
fragment: what it opens or closes past the region differs between server and browser, and only the development
check sees it. A `<script>` in it runs on a first load and never after a browser render. HTML made by Go while
rendering, or that must not travel as data, is an island (3.16). Never `templ.Raw` a route parameter or URL state.

An icon set in a package-level map is refused (class `packageVar`, 3.7). Write `iconSVG(name string) string` with a
`switch` that returns one constant SVG string per name: `<svg viewBox="0 0 24 24">@templ.Raw(iconSVG(name))</svg>`.
A large set: an SVG sprite, `<svg><use href={ "/static/icons.svg#" + name }/></svg>`.

### 3.14 Forms (`form`: 25 / 0)

Nothing to change in the markup. A page's view and a block write `f.Attrs()`, `f.Field(path)` and `f.ErrorFor(path)`
from the form's descriptor and the current URL, as the server does (`docs/formsbrowser.md`, "Forms in a view or a block");
`f.Error`, `f.Values`, `f.Pending` are expressions. Working template (`examples/forms`, `/join`):

```templ
<form { join.Attrs()... }>
	<p><input { join.Field("Name")... }/> <span { join.ErrorFor("Name")... }>{ join.Error("Name") }</span></p>
	<p><input type="checkbox" value="true" { join.Field("Terms")... }/> <span { join.ErrorFor("Terms")... }>{ join.Error("Terms") }</span></p>
	<button disabled?={ join.Pending() }>Join</button>
</form>
```

Also built: an instance, `{{ rf := f.At(key) }}` (`At` inside an expression stays refused); a form passed to a
component, also to a generic `templ Field[T any](f ui.Form[T], …)` that reads `f.Error`, `f.ErrorFor`, `f.Pending`,
`f.Failed`, `f.Attrs`; a component that reads a form its package declares; `BindField`, `BindAt`, `ConfirmLeave`,
`on.Leave`, `on.Flash`, `on.Failure`.

- `f.Field(path)` already writes `name`, the value after a failure, and `aria-invalid` and `aria-describedby` (set
  only while there is an error); `f.ErrorFor(path)` writes the id. Remove hand-written ones.
- A checkbox or radio takes the value as its field's type writes it: `value="true"` for a bool, `value="1"` for an
  int; a float64 field takes none in a view.
- A form with a FILE field cannot use `f.Values(…)` (the input has no JavaScript form: no file or stored file
  field): spread `{ f.Field(path)... }` and `{ f.ErrorFor(path)... }` on each control, file inputs included
  (`examples/uploads`), and show the current file from a resource's URL. Initial values of the other fields come
  from a resource result, `{{ v := editPost.Values(post.Get(ctx, id).Edit) }}`. A page for a failed submission
  carries the texts sent, never a sensitive, stored or file field's. That resource checks who may edit `id`.
- An OPTIONS STRUCT that holds a form or a signal is no value the browser can build. Split it: the plain values (id,
  name, label) in the struct, the form and the bound signal as parameters of their own
  (`examples/field_component`; `docs/templates.md`, "Shared field components"):

```templ
type FieldOptions struct{ ID, Name, Label string }

templ OptionsField(f ui.Form[SignUp], o FieldOptions, value Signal[string]) {
	{{ eid := fieldID(o.ID, o.Name) }}
	<p><label for={ eid }>{ o.Label }</label>
	<input id={ eid } name={ o.Name } { Bind(value)... } aria-invalid={ If(f.Error(o.Name) != "", "true", "false") } aria-describedby={ eid + "-error" }/>
	<span id={ eid + "-error" } hidden?={ f.Error(o.Name) == "" }>{ f.Error(o.Name) }</span></p>
}
```

  Called as `@OptionsField(signUp, FieldOptions{Name: "Email", Label: "Email"}, email)`. Not built: a generic
  `FieldOptions[T]` that holds `ui.Form[T]`.
- `f.Field(path)` and `f.ErrorFor(path)` need a constant path, or `f.Name("Items", i, "Title")` with constant parts,
  in a view or block. In a generic helper `f.Field(name)` stops (class `form`: `a form whose type holds a type parameter … spread
  the field in a component of the form's own type`). What works: the caller spreads `f.Field("Name")` on its own
  input, and the generic helper writes the label, `f.ErrorFor(name)`, `f.Error(name)` (a parameter name works
  there), `f.Pending()` and `f.Failed()` (`internal/coherence/pages/view/genericforms.templ`). A helper of the
  form's own type (not generic) may call `f.Field` with a constant path. Not built: a non-constant path in a
  generic helper.

What stops a form's spread (class `form`):

```
spreads the attributes of X, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter
spreads X with a path the generator cannot follow: write a constant path, or f.Name with constant parts
spreads X on a checkbox or radio whose value V its field reads as B: write value=B, as a failed submission writes it back
```

### 3.15 A live shard that carries data

It becomes a live resource and a universal component. `ui.Invalidate` and `ui.InvalidateFor` keep their names and
take a resource as well as a shard (`docs/resources.md`, "Live"). A shard without arguments (now playing) becomes
`NewResource0` with `ui.Live()` returning a view type (artwork is a URL, never a data URI); the invalidation call is
the same. Search results: the shard rendered `@Row(r)` and registered the query with the search service as a side
effect of the render. After:

```go
var searchRows = ui.NewResource1("search.rows", func(cx *ui.Cx, q string) ([]RowView, error) {
	return search.Snapshot(sessionOf(cx), q), nil
}, ui.Live(ui.Audience(sessionOf)), ui.Debounce(300*time.Millisecond))
// startSearch is a procedure: the side effect moves into it
```

The template binds `q := State(ctx, "")` to the input, calls `@Effect(q.Get(), func(v string) { startSearch.Call(v)
})` and ranges over `searchRows.Get(ctx, q.Get())`, writing `@Row(r)`. A resource only reads, and runs on every
refetch, so a render that registered something becomes a procedure called from an `Effect` or from the form that
submits. The service calls `ui.InvalidateFor(searchRows, owner)` when the search is the visitor's. `ui.Audience`
takes `func(ctx context.Context) string` and comes from the visitor, never from the browser; `ui.Debounce` is 1 ms
to 10 s. Check each shard:

- An invalidation makes every page that shows any set of the resource ask again for all its shown sets: one POST
  per viewing page. An audience narrows by visitor, not by argument (rooms by URL: every viewer of every room
  refetches). Return a snapshot the function keeps in memory, not a database query per run. Never call
  `ui.Invalidate` inside a resource function.
- A frame's refresh is quiet: a live resource's `Pending()` does not show it (a live shard's does).

### 3.16 What stays a shard; server events

Markup only the server can make: a Go-written or other module's component, user HTML, scripts, a heavy HTML list. A
live shard of that kind keeps `Live()`. Declare it in the page's package as `var comments =
ui.NewShard1("posts.comments", Comments)` (options: `ui.Debounce`, `ui.Every`, `ui.Live` with constant durations;
the generator reads the declaration), place it with `@comments.Component(post.ID)`, `@comments.Defer(args,
fallback)` or `@comments.Lazy(args, fallback)`, and check its arguments inside the function. A shard whose own
component refreshes it (a handler calls `list.Refresh()`, or a procedure declares `ui.Refreshes(&list)`) makes Go
report an initialization cycle: declare `var list ui.Shard0` and assign it once in `func init() { list =
ui.NewShard0("refresh.list", List) }`. The generator reads the name and the options from that one assignment when
they are constants (`examples/refresh`); otherwise the stop is `places the shard X, whose declaration the generator
cannot read`.

A placement at page level is written in a view as the server writes it: in a browser render the runtime loads the
content with one shard request after the bind (`Component` shows nothing for one round trip). The fallback is `nil`
or a call of a component. An island takes no children. A placement inside a block (an `if`, `for` or `switch` over
state) stops it (class `shard`): place it at page level. A page or component holds the shard's handle: `Pending()`,
`Failed()` and `Refresh()` reach every instance of the shard on the page, the islands the view placed included
(3.9).

A server event is declared `var toast = ui.NewEvent("app:arrived")` (a constant name, in the declaration or in one
assignment in `func init`) and listened to as `{ on.Window(on.Event(toast, func(e Event) { msg.Set(e.Detail()) }))...
}`: the view binds it as the server does and the page lists it on its live connection (`docs/serverevents.md`). A
name the generator cannot read stops the page (class `eventName`: `listens to the server event X, whose name the
generator cannot read: declare it … as var X = ui.NewEvent("name", options), with a constant name, or set it so in a
func init`).

### 3.17 A mutation that refreshes what the page shows

`cx.Refresh(res)` makes the browser ask again, one request per name. To carry the new data in the answer declare the
resource in the procedure's or form's options, `ui.NewProc1("posts.add", addFn, ui.Refreshes(listPosts))`
(`docs/singleflight.md`); the function still calls `cx.Refresh(listPosts)`. A procedure or form that signs in, signs
out or changes a role must not declare `ui.Refreshes` (the resources would run as before the call): use
`cx.RefreshPage()` or a redirect.

### 3.18 Where a resource is read: at page level or inside a component

A navigation the browser renders sends, in one request, every read the view lists before it renders. A read is
listed when it stands where the page's function runs it every time: a `{{ }}` declaration, a text, an attribute, a
component's argument, or the header (initializer, condition, range) of an `if`, `for` or `switch`; and when its
arguments are the page's parameters, constants, URL state or state read by `Get` at its initial value. Reading at
page level and passing values, and reading inside the component, both work. What differs is how the page navigates:

- A component rendered unconditionally at page level, whose resource reads are at its own top level, keeps the
  navigation in the browser: its reads join the page's, transitively through the components it renders at its top
  level, also across packages; each read's arguments must be known as for the page's. `@AdminLink()` with `{{ me :=
  viewer.Get(ctx) }}` in its body is such a component.
- A read in a branch, a loop body, children, a function literal or the second operand of `&&` or `||`, or in a
  component rendered in one of those, passed as a value, or whose resource is read through a variadic parameter, is
  found only by rendering: the page navigates through the server (`-explain`: `SSR+CSR; CSR navigation through the
  server: renders X, which reads R in a branch`). It stays correct, with one more request path. To keep the
  navigation in the browser, move the read into a `{{ }}` at the component's top level, or read at page level and
  pass the values as parameters.
- A resource that a component reads, whose result holds fields that component's file never reads, gives the
  unread-fields warning at the page (`the resource R is read at PLACE by a component that the view of page P
  renders, so its whole result reaches the browser on a navigation`): return a view type with only what the
  component shows.

### 3.19 Files of a set in a template

`SET.URL("logo.png")` renders in the browser, in a view, a block and the components they call, when SET is a
package-level `*ui.FileSet` variable (of the template's package or another) and the name a constant string:

```templ
<img src={ assets.Static.URL("logo.png") } alt=""/>
```

```go
var Static = ui.Files("/static/", staticFS) // package level, made where it is declared
```

The generated code registers each file its browser code names from an init, and the server writes each file's
address into the module that names it, and no other (a set is all public by name). A name that is not constant stops the
page: `assets.Static.URL(post.Image): the file's name is not a constant: return the URL from the resource
(Static.URL(name) in the resource's function), or write the constant name`. A set assigned in `main`, or in any
function that runs after the packages' inits, is nil when the generated init registers a file: the program panics at
start-up (`RegisterFile: AT: the set of "NAME" is nil at package initialization`), as it does for a file the set
does not have. `URL` inside a function the template calls is refused (`write it in the template`).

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
