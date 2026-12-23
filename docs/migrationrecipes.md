# Migration recipes

Section 3 of `docs/migration.md`, the guide for migrating an application to universal templates: one recipe per
kind of stop. Section numbers (3.1 to 3.24) are those the guide and its table of classes cite.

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
<form>
	<input type="search" name="q" value={ q.Get() }/>
	<button>Search</button>
</form>
{{ list := posts.Get(ctx, q.Get(), page.Get()) }}
<ul>
	for _, p := range list.Rows {
		<li data-templstack-key={ p.ID }>{ p.Title }</li>
	}
</ul>
{{ term := q.Get() }}
@Pager(list.Pages, page.Get(), func(n int) string {
	return "/posts?q=" + url.QueryEscape(term) + "&page=" + strconv.Itoa(n)
})

templ Pager(count, current int, link func(page int) string) {
	<nav>
		for n := 1; n <= count; n++ {
			<a href={ templ.URL(link(n)) } aria-current={ If(n == current, "page", "false") }>{ strconv.Itoa(n) }</a>
		}
	</nav>
}
```

`Query` takes `int`, `float64`, `string`, `bool`; `QueryFlag` is the presence of a key (`docs/urlstate.md`). A value
over 1024 bytes, a repeated key or a malformed value gives the initial value. A resource never sees the page's URL
and clamps `page` itself. `templ.URL(link(n))` sanitises the link, in the view as on the server (`templ.SafeURL` skips that: a `javascript:` link would run); `internal/coherence/pages/view/kit/urlpager.templ` runs it. The link function is a function of the module, a literal or a parameter passed on; it may
capture values, never a signal, a form or a handle (`docs/values.md`, "Function values"): a literal that reads `q.Get()` stops (class `expr`, "capturing q of type rx.Signal[string] in a function value … reads only values"), so read it first (`{{ term := q.Get() }}`) and capture `term`. Build the query with `url.QueryEscape` (`url.Values` is a stop; `templ.URL` and `url.PathEscape` translate too). The read in a statement, `{{ term := q.Get() }}` and the pager's arguments read both keys where the browser does not follow them, so both are render keys (`docs/urlstate.md`): a pager link, the search form and back render the page again for the new address, list, pager and links together. The search is a GET form, a navigation: its address holds `q` alone, so the page starts again at 1. A field bound to `q` (`Bind(q)`) searches as the visitor types: each write renders the page again, list, pager and links; set `page` to 1 in an `on.Input` beside it, or the search shows that page of its results; `Bind(q, Lazy)` searches on Enter (`docs/urlstatewrites.md`, "Writing a render key"). Declare `Query` at page level, not in an `if`, `for` or `switch` over state.

A paginated list whose title follows the page reads the resource once, in a statement, and shows it in plain markup:

```templ
{{ page := Query(ctx, "page", 1) }}
{{ list := posts.Get(ctx, page.Get()) }}
@ui.Head() {
	<title>{ "Posts · page " + strconv.Itoa(list.Page) }</title>
}
<ul>
	for _, p := range list.Rows {
		<li data-templstack-key={ p.ID }>{ p.Title }</li>
	}
</ul>
<nav data-templstack-noscroll>
	for n := 1; n <= list.Pages; n++ {
		<a href={ templ.URL("/posts?page=" + strconv.Itoa(n)) }>{ strconv.Itoa(n) }</a>
	}
</nav>
```

`page` is read in a statement, so it is a render key: a pager link is a navigation in place to the same page for
`?page=2`, which the server or the page's view renders again; the list, the links and the title follow together, with
the scroll position kept (`data-templstack-noscroll`). A first load of `/posts?page=2` is that page rendered by the
server: the list and the title of page 2, and no copy of the read's result, which nothing in the browser follows; a
navigation the view renders lists and carries the read in its one request (`docs/resources.md`). Nothing warns.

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

Route parameters of a universal page are `string`, `int`, `[]string` and `*string`, optional (`nil` when the address
leaves it out; `p == nil`, `*p`, which panics for nil as on the server, and passing `p` on translate): any other type
(`uuid.UUID`, a type with `UnmarshalText`, `*int`) stops the page (class `paramType`). Take a `string` and parse it in
the resource; an invalid id is `cx.Fail(404)`. Typed links are the same: `links.X(…)` with a typed parameter stops
the view (`calling links.ColorsColor, whose parameter hex has a type of the application`), and such a page keeps
`//templstack:server` with the reason (`//templstack:server typed route parameter`). Links with `string`, `int`, rest
and `*string` parameters translate, `links.Files(parts...)` and `links.Docs(nil)` too; `&s` does not.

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
component call, the key is that of the element the component starts with; it may read the component's parameters
and its own locals declared before that element from them (`{{ id := c.ID }}` then `data-templstack-key={ id }`). A
local made from state or `ctx`, or assigned again, stops it (class `outsideVar`: `calls X, whose row's key reads id, a
local the generator cannot express by the component's parameters: write the key from the parameter`). Rows with buttons or handlers rendered
from resource data need the key too. The output then carries the key attribute and render markers: a test that
asserts exact markup reads `Clean()` of the `uitest` answer, which drops every `data-templstack-*` attribute and the
markers. A bare `{ res.Get(ctx).Name }` writes `ts$` markers around the text and a `{{ x := res.Get(ctx) }}` local
does not: assert on `Clean()`.

The key stands on the loop body's one top-level node: the row's element is the first node after the `{{ }}`
declarations and Go comments, which write nothing (a `{{ open := State(ctx, false) }}` before the element is fine).
An `@Effect(…)` or another element before it makes that node the row, and the stop stays
(`declares state in a row whose element has no data-templstack-key or id`, class `rowState`, `calls X, whose body
declares …` when a component declares it) although the key is on a later element. Put the `@Effect` inside the keyed
element: `<label data-templstack-key={ it.ID }>@Effect(sel.Get(), …) @row(it)</label>` builds, with the `@Effect`
before the `<label>` it stops. A second element after the keyed one does not stop the page, but the loop is then
no list of rows rendered one by one (`docs/structure.md`, "Rows rendered one by one"): keep the row one element.

### 3.7 Static content in a package variable (`packageVar`: 6 / 1)

A package-level variable read in a template is refused: it may change after start. Three forms, by shape:

- a scalar or text: a `const`, which every expression may read;
- a table by name (icon name to string, status to label): a function with a `switch` that returns one constant per
  case; its body is public; each expression that reaches it carries a copy: one per `.templ` file that renders it;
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
- `cmp.Or(a, b)` does not translate: a small function of the package (`func fieldID(id, name string) string`, `examples/field_component`).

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
<button { on.Click(func() { results.Refresh() })... } aria-busy={ strconv.FormatBool(results.Pending()) }>again</button>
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
`docs/middlewarecode.md`).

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
  templ.Attributes{"aria-modal": "true"})`. Handlers and triggers of package `on`, `Class(...)`, `Bind`, a ref's
  `Attr()` and `Join` pass as `templ.Attributer` or `templ.Attributes` parameters too (the handler runs in the
  caller's scope). A map from a resource or a helper (`{ DocumentLink()... }`, class `attrsSpread`) stops: a map never
  travels. Write `{ templ.Attributes{"target": "_blank", "rel": "noopener"}... }` at each call site, or a component with
  the element (`templ ExternalLink(href string) { <a href={ templ.URL(href) } target="_blank" rel="noopener">{ children... }</a> }`).
- `style={ … }` (class `styleExpr`) becomes a constant `style="…"`, a class, or `{ Style("color: red", "width", w)... }`.
- Supported too: `Ref`, `.Attr()`, `Derived` (it must read state), `Keep`, generic components (they pass
  type-parameter values on, never write them as text), initializers, `for range n`, `for cond`, three-clause `for`.

### 3.11 The document: `bare` pages, `ui.Head`, `ui.Styles()` (`doctype`, `head`: 2 / 0)

Pages never write the document. A page whose tree has no root layout, or a page marked `bare`, is wrapped in the
framework's default document (`ui.Document`): `<!DOCTYPE html><html lang="en-US">`, charset, viewport, `ui.Styles()`
for a program with a stylesheet, `ui.Scripts()`, no title. `ui.Lang("pt-BR")` sets another language (a
BCP 47 tag, one setting for the process, not per tree or handler, panics when malformed; `ui.Lang("")` restores `en-US`; call it before the first request, in an `init` of the tree's root package when tests or tools build the handler without `main`); a language per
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
A large set: an SVG sprite, `<svg><use href={ assets.Static.URL("icons.svg") + "#" + name }/></svg>` (a file set's addresses carry a content hash).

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
  (`examples/field_component`; `docs/bindings.md`, "Shared field components"):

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
  form's own type (not generic) may call `f.Field` with a constant path. Each call of a generic helper passes a
  constant path, checked against the form's input at generation; any other path stops the view or the block.

What stops a form's spread (class `form`):

```
spreads the attributes of X, which is no variable: bind the form first, {{ rf := f.At(key) }}, or pass it as a parameter
spreads X with a path the generator cannot follow: write a constant path, or f.Name with constant parts
spreads X on a checkbox or radio whose value V its field reads as B: write value=B, as a failed submission writes it back
```

A YES/NO SELECT THAT MUST BE CHOSEN: a `bool` field reads a disabled placeholder left chosen (nothing sent) as
`false`, a silent "No". Make the field a `*bool` and refuse nil in the function; the select stays as it is:

```go
type Offer struct{ PurchaseOnly *bool }

// in the form's function
if in.PurchaseOnly == nil {
	return ui.Invalid("PurchaseOnly", "choose one")
}
```

The failure page shows the placeholder again (`docs/formfields.md`, "A choice that must be made"). A checkbox stays
`bool`: unchecked, it sends nothing. A universal page that reads `f.Values` of such a form fails generation (a pointer does
not travel to the browser): write the controls with `f.Field` alone, or mark the page `//templstack:server`.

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

The browser follows a live resource where its `Get` stands in the markup of the component that shows it, or in a
`Derived`. A read into a local at page level, passed down, renders once:

```templ
{{ s := status.Get(ctx) }}
@Card(s) // not followed: Card shows the first value; no warning
@Card(status.Get(ctx)) // not followed either; warns "status.Get(ctx) is read once here: …"
```

Two forms follow it (`examples/live_resource` reads in the markup, `{ counter.Get(ctx) }`):

```templ
templ Card() { <p>{ status.Get(ctx).Label }</p> } // read in the component that shows it: @Card()

{{ s := Derived(ctx, status.Get(ctx)) }} // at page level; the card reads s.Get()
@Card(s) // templ Card(s Computed[Status]) { <p>{ s.Get().Label }</p> }
```

`Derived` takes an expression: `Derived(ctx, func() Status { return status.Get(ctx) })` is a function literal, and the
page navigates through the server (`reads status in a function literal, which rendering may call`).

### 3.16 What stays a shard; server events

Markup only the server can make: a Go-written or other module's component, user HTML, scripts, a heavy HTML list. A
live shard of that kind keeps `Live()`. Declare it in the page's package as `var comments =
ui.NewShard1("posts.comments", Comments)`, or exported in another package of the module (`var CommentsShard = …`,
placed as `@posts.CommentsShard.Component(post.ID)`; a shard of a package behind middleware that guards code is placed
only by pages behind that middleware, as the server refuses it elsewhere: class `guardedCode`, `places the shard X of
the package P, which is behind the middleware of M: …`; reading its handle is fine) (options: `ui.Debounce`,
`ui.Every`, `ui.Live` with constant durations; the generator reads the declaration in its package), place it with `@comments.Component(post.ID)`,
`@comments.Defer(args, fallback)` or `@comments.Lazy(args, fallback)`, and check its arguments inside the function. A shard whose own
component refreshes it (a handler calls `list.Refresh()`, or a procedure declares `ui.Refreshes(&list)`) makes Go
report an initialization cycle: declare `var list ui.Shard0` and assign it once in `func init() { list =
ui.NewShard0("refresh.list", List) }`. The generator reads the name and the options from that one assignment when
they are constants (`examples/refresh`); otherwise the stop is `places the shard X, whose declaration the generator
cannot read`.

A placement at page level is written in a view as the server writes it: in a browser render the runtime loads the
content with one shard request after the bind (`Component` shows nothing for one round trip). The fallback is `nil`
or a call of a component. An island takes no children. A placement inside a block (an `if`, `for` or `switch` over
state) stops it (class `shard`): place it at page level, inside an element that state hides (3.24). A page or component holds the shard's handle: `Pending()`,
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

### 3.20 A wrapper component around components that read resources

`@section(title) { @card() }`, where `section` writes `{ children... }` and `card` has `{ status.Get(ctx).Label }`:
the page builds, but `-explain` says `SSR+CSR; CSR navigation through the server: reads status through card in
children, which the component renders where and as often as it chooses`. The wrapper may render its children where
and as often as it chooses, so the generator cannot list the read before the page renders. Three ways keep the
navigation in the browser (each prints `SSR+CSR` alone):

- (a) Read at page level and pass what the cards show into the children: `{{ s := status.Get(ctx) }}
  @section("S") { @card(s) }`. A value passed down is rendered once (3.15); to keep it followed, pass a
  `Derived`: `{{ s := Derived(ctx, status.Get(ctx)) }}` and `templ card(s Computed[Status])`.
- (b) Make the wrapper a head component and write the rest as plain markup in the page, so the cards stand at page
  level: `@sectionHead("S") <section> @card() </section>`, with `templ sectionHead(title string) { <h2>{ title
  }</h2> }`. The cards read in their own markup, followed.
- (c) Cards in a loop (`for range items.Get(ctx) { @card() }`, `… reads status through card in a row`): one
  resource returns the rows, read in the loop's header, and each card takes its row's values:
  `for _, it := range items.Get(ctx) { @card(it.Label) }`, `templ card(label string) { <p>{ label }</p> }`. The
  header is followed, so the rows change with the resource.

### 3.21 Structured data (JSON-LD)

The page's resource returns the whole data block as a string; the page writes it in its body with
`@templ.Raw(p.LD)`, universal as any `templ.Raw` of a string the browser computes (3.13). Encode the data with
`encoding/json/v2` and `jsontext.EscapeForHTML(true)`: `<`, `>` and `&` become `\u003c`, `\u003e` and `\u0026`,
so the data can neither end the element nor open a comment in it:

```go
func jsonLD(data any) (string, error) {
	b, err := json.Marshal(data, jsontext.EscapeForHTML(true))
	if err != nil {
		return "", err
	}
	return `<script type="application/ld+json">` + string(b) + `</script>`, nil
}
```

A data block (`type="application/ld+json"` or `application/json`) is never executed, so the development check of
`templ.Raw` does not report it. The coherence page `/structureddata` (`internal/coherence/pages`) proves the recipe
with hostile data. What does not work:

- `<script type="application/ld+json">{ p.Data }</script>`: templ reads a script of a type that is not JavaScript as
  raw text, so `{ p.Data }` is written as those characters; the generator stops it (`writes a <script> element`).
- `@templ.JSONScript("ld", data)`: a component value made in Go, which the browser cannot render (`passes a
  templ.Component`).
- A data block inside `ui.Head`: refused, since a head that differs from page to page makes every navigation a
  document load; search engines read JSON-LD in the body.

### 3.22 Marks a script sets on rows

A script marks a row of a list that follows state (a "playing" class, a progress attribute); the next render of
the block removes the mark, because the morph makes the row equal to its render. Two ways keep the mark:

- (a) Put the mark in state: `{{ playing := State(ctx, "") }}`, the row writes `{ Class("track", "playing",
  playing.Get() == t.ID)... }`, and the script (or a handler) sets the state; the mark is then part of the render, on
  the server too.
- (b) Keep what the script wrote: `<li data-templstack-key={ t.ID } class="track" { Keep("class")... }>`, or
  `Keep("data-progress")` for an attribute. The row needs a key; the listed attributes survive the block's renders
  (a row that changed, the whole region rendered again, rows reordered), every other attribute the script set is removed,
  a row with a new key is a new element without the mark. `Keep("class")` keeps the whole `class`: a class the render
  adds does not show; write the mark as a `data-*` name when the render also changes `class`.

A library that moves rows or adds elements of its own inside them (drag and drop) is kept in a shard
(`docs/shardstate.md`). The rules, and what they cost: `docs/scripts.md`, "What a block keeps when it renders again".

### 3.23 Client-only state a layout and its pages share

Before: the layout kept it in `LiveState` or a ctx value, which the page cannot read (`stopCtx`, `packageVar`), or both
declared `SessionStorage(ctx, "playing", "")`, which persists it.

After: declare `Memory(ctx, "playing", "")` with the same constant key in the layout and in each page or component that
reads it: one signal for the document, set by handlers only, kept across navigations until the document loads again,
stored nowhere. The server renders `initial`; a page the browser renders shows the current value from its first paint.
Keep `LocalStorage`/`SessionStorage` for values that must survive a reload, a resource for the server's truth
(`docs/storedstate.md`, "State a layout and its pages share").

### 3.24 Showing a shard by client state: tabs and panels (`shard`)

Before: `if tab.Get() == "files" { @files.Lazy(Spinner()) }` stops the page's view (`places a shard inside a block, which
renders again in the browser`): the block renders again in the browser, an island is the server's alone.

After: keep the island at page level and hide its wrapper; `hidden?=` is a reactive attribute, not a block, so the
switch needs no server round trip:

```templ
{{ tab := State(ctx, "docs") }}
<button { on.Click(func() { tab.Set("docs") })... }>Docs</button>
<button { on.Click(func() { tab.Set("files") })... }>Files</button>
<div hidden?={ tab.Get() != "docs" }>@docs.Component()</div>
<div hidden?={ tab.Get() != "files" }>@files.Lazy(Spinner())</div>
```

What each placement costs:

- `Component` and `Defer` load at bind, hidden or not: the request is sent for the panel nobody has opened.
- `Lazy` with a fallback that writes an element (`Spinner()` writes `<p>`, not bare text) loads when that element first
  comes near the viewport. An element under a `hidden` ancestor has no box and never intersects, so the load waits for
  the first show. `Lazy` with `nil` or a text-only fallback has nothing to watch and loads at once.
- After the load the island stays mounted and keeps following its arguments while hidden; hiding and showing again
  sends no request and keeps the content.

What it does not do: free the island when hidden (it keeps its content and its subscriptions); give each row of a
client-side list its own island: a shard inside a `for` over state stops too, so render the list in one shard and pass
what it needs as arguments. Author CSS that sets `display` on the wrapper beats the browser's `[hidden]` rule: add
`[hidden] { display: none }` there, or the panel is visible, its `Lazy` loads at once.

Pinned by `browser/test/runtime.lazyHidden.test.mjs` (the observer's part, with a fake layout), a Chrome case
`browser/e2e` `TestLazyShardBehindHiddenInRealTime` and the case page `/islandhidden` of the coherence pages.
