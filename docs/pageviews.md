# Page views (experimental)

A page's view is its body as one browser function: with it the browser
renders the page as the server does. Every page of a route tree has one or
carries `//templstack:server` (`docs/structure.md`, "The universal rule").
Three things use a view: the development check, on every first load; an
`ssr=false` page, which the browser always renders; and navigations in
place, once the application calls `ui.ServerNavigation(false)` ("View
navigation", below). Without that call navigations go through the server,
and a program without an `ssr=false` page serves the pages and files it
served without views.

## What exists

- **The page check.** `templstack generate` judges every page. A page gets
  a view when it takes parameters of type `string`, `int`, `[]string` or
  `*string` (optional, `docs/routing.md`), carries no `//templstack:server` (`docs/routing.md`), and its body
  follows the rules of a block (`docs/structurebodies.md`, "What a body may
  hold") plus what the sections below add: state declared at page level
  (`State`, `LiveState`), blocks of its own, and reads of resources,
  procedures, streams, forms and shards (of any package: a package variable
  `var Items = shared.Items` and `shared.Items` itself are the same
  handle). The rules of a block cover the components of the
  module the page calls, in any file or package: a page whose component of
  another file stops shows `SSR: calls X, whose body ... (at
  OTHER.templ:L:C)` in `-explain`. A read is placed as in any render: a resource
  behind middleware the page's chain does not start with fails the page
  at render, as before, and is answered 400 in its data request.
  Everything it renders is then a function of its parameters, constants,
  state initials and resource results. `templstack generate -explain`
  lists every page with its mode (`SSR+CSR`, ...) or the first construct
  that keeps it on the server (`docs/reference.md`).
- **The view.** The page body as one browser function, written by the
  block builder. Registered from the page's generated `init`; served in
  development, and once views navigate (below), at `view-X.js` in the
  runtime directory (`docs/reference.md`).
- **The development check.** On the first load of a page with a view, the
  runtime renders the region with the view and reports the first
  difference in the console (`docs/dev.md`, "The check of a page's view").
- **The page data request.** A `POST` to the page's URL with
  `X-Templstack-Data: 1` and the reads the page makes, `[[NAME, ARGS],...]`,
  answers their results as the resource endpoint does, for a route-tree
  page with a view: a batch of endpoint calls behind the page's
  middleware, each read of a resource the page may read (400 otherwise:
  unknown, of another tree, or behind middleware the page's chain does
  not start with), each resource then behind its own middleware run
  against its endpoint's request, built from the request as it arrived,
  so it never answers a visitor what the endpoint would refuse them. It
  is off by default, and the runtime sends it only to navigate: until the
  application calls `ui.ServerNavigation(false)` at start-up, the header is
  ignored (but for an `ssr=false` page) and such a `POST` is answered as
  without it (405 for a page without a form). `docs/securityanswers.md`
  lists its checks, and `uitest.PageData` sends it in tests, which turn
  it on and restore it (`docs/testingfeatures.md`).

Every page has a page region, inside its layouts or the framework's default
document (`docs/layouts.md`); `templstack generate -explain ./examples`
counts the pages with a view.

## SSR and CSR

SSR is the server's render, CSR the browser's. Words on the page directive,
after the layout word or before it, choose a page's mode:

| Directive | Mode |
| --- | --- |
| `//templstack:page` | SSR and CSR (the default) |
| `//templstack:page ssr=false` | CSR only: a document load gets the layouts around an empty page region, which the runtime fills from the page's view after one page data request |
| `//templstack:page csr=false` | SSR only, no browser runtime: HTML and plain forms |
| `//templstack:page bare csr=false` | with the layout word |
| `//templstack:server` | SSR only for the region; the runtime binds; navigation through the server. Words after it are its reason; a page that is not universal needs it (`docs/structure.md`, "The universal rule") |

Each of `ssr=` and `csr=` is written once and only as `false`: `ssr=true`
is an error (`remove ssr=true: it is the default`), and so are both
together (`nothing would render the page`) and either beside
`//templstack:server`, on the page or above its package clause. The route
handler lists the marked routes in `TreeSpec.Modes`; an `ssr=false` page
whose view the browser cannot render stops the program at start
(`CheckModes`, called by `Handler()`, which names the route).

What each mode sends:

| Mode | First load | Navigation to it | Runtime | Without JavaScript |
| --- | --- | --- | --- | --- |
| default | the full page | the browser renders it (view navigation, one `POST`) when the frame matches and the page has a view that navigates, else the server's page | yes | the full page |
| `//templstack:server` | the full page | the server's page | yes, binds the region's markers | the full page |
| `csr=false` | the full page, with no script element, no preload link, no head or frame attribute, no signal table and no comments of the page region or the head region | a link from it is a document load; from a page with the runtime, the fetch is answered `204 No Content` after its render (`docs/navigation.md`), so the runtime loads it as a document | none | the full page; forms post as plain HTML |
| `ssr=false` | the layouts around an empty page region (`PageRegion`'s comments with nothing inside); the page component never runs | as for the default; a navigation, by the server or by view, is answered with the page whole | yes | the layouts only, the region empty |

For `csr=false`, the page's data request and view navigation are refused as
for a page without a view, and its views are not in `pages.js`. An error
page that a `csr=false` page falls back to keeps the runtime.

The framework's other markers stay in the bytes, inert, since no runtime reads
them: the reactive-text comments (`<!--ts$ ...-->`) of the page's own
expressions and of the components it places (one that reads a form's error,
say), the `data-ts-...` attribute written beside each of their attributes,
classes and styles that read state (`aria-busy={
strconv.FormatBool(save.Pending()) }` writes one), the attributes of a form and
its fields (`data-ts-form`, `data-ts-field`), and the comments of blocks
(`<!--ts% ...-->`) and of shards (`<!--ts# ...-->`). So a test that reads an
element's text reads its text content, not its inner HTML. Layouts are not
checked (`internal/templgen/nojs.go`): their markers, those of handlers among
them, stay the same way.

For `ssr=false`, the head carries the `modulepreload` link of the page's
view module (left out, for a guarded view, when the request did not pass its
group's chain). A `GET` or `HEAD` without `X-Templstack-Navigate` is the only
request answered with an empty region. The runtime fills it at boot with the
view navigation of the page's own URL in place: the view module, its reads
with the URL's parameters and query, one page data request, the render, the
swap and the bind (`browser/bootView.js`). When that fails, the runtime
loads the same URL from the server, which answers it whole; the URL is marked
in the tab's session storage, so that the boot does not repeat in a loop.
`pages.js` lists the patterns of the `ssr=false` pages in `export const csr =
[...]`, after `views`; with `ui.ServerNavigation(true)`, `views` holds only
their views. The page's data request, its view navigation and its view
module are served whatever `ui.ServerNavigation` says, with the checks of
every other (the module also when another page of the tree has a view of the
same text, which shares its name): a program without an `ssr=false` page has the files it had.

An `ssr=false` page needs a view whose reads are known before rendering, and
the program stops at start without one (above); what a `csr=false` page may
contain is checked at generation ("Page modes", below). `templstack generate
-explain` says which pages have a view and which construct stops the others.
A page of the default mode whose view stops, and that carries no
`//templstack:server`, fails generation (`docs/structure.md`, "The
universal rule").

## View navigation (experimental)

`ui.ServerNavigation(false)` turns on, beyond the data request, navigations
the browser renders. The one exception is an `ssr=false` page: the browser
renders it, its first load and the navigations to it, whatever
`ui.ServerNavigation` says (above). `pages.js` names the view module of each page whose
reads are known before rendering (`views`); a navigation in place to such a
page sends its data request with `X-Templstack-Navigate: 1` and the frame
digest and visitor's tag on screen, and the server answers the page's
layouts around an empty region with the reads' results (`X-Templstack-View:
1`), which the view fills, or, for another frame or visitor, a failed read
or a flash, the page as its `GET` navigation would. Anything the browser
cannot do falls back on that `GET`. The first navigation to a page whose view
module is not loaded yet (or one made before the runtime read `pages.js`) is
that `GET` and loads the module, so every later one is the browser's. A link
to such a page fetched ahead (`docs/navigation.md`, on press, hover, focus,
touch or in view) loads the module and sends this data request, marked
`X-Templstack-Prefetch: 1` (`ui.IsPrefetch`), whose answer its click renders
in the browser. `templstack:navigate`'s `detail.render`
says which one rendered: `browser`, `server` or `none`
(`docs/runtimeevents.md`).

A view navigation is a `POST` to the page's URL: a middleware tells it from
a form submission by `ui.IsViewNavigation(r)` (`ui.IsDataRequest(r)` for any
data request), never by `r.Method` alone. The page's chain runs first, then
each read behind its resource's chain with the request as it arrived, so
what the page's chain hands on in the context does not reach the reads. A
middleware of the page's chain that changes the visitor for the rest of the
request (a rotated session token) calls `ui.AnswerWithPage(r.Context())`
before `next`: the navigation is answered with the page, as its `GET`
navigation, whose render reads with that context, at the cost of one server
render (`docs/middlewareruns.md`, How often a middleware runs).

A guard of the page's chain that refuses a view navigation with a plain
answer (`http.NotFound`, a 401 or 403) gives the runtime no page of its
build: it turns that page's view off for the document, sends the `GET`
navigation, and loads the document when that is refused too. A redirect is
followed in place; a page that fails with `ui.Fail` shows its error page in
place (`docs/middleware.md`, What a guard answers a navigation in place).

A derived value's expression runs on the server where the `Derived` is
declared, so a resource it reads at page level is among the page's reads,
sent with the navigation's request, even when only a closed block shows the
value; the browser computes the value once something reads it, from those
results.

A tree whose addresses end in a slash (`//templstack:slash`,
`docs/routing.md`) navigates the same way; its `pages.js` says so after
`views` (`export const slash = true;`). The request goes to the page's
address with its final slash, which the address bar and the history keep: a
link written without it (`/posts/7`) is sent to `/posts/7/` at once, where
the server's redirect would have it end, in one request instead of two.
Outside such a tree a link's final slash is left out alike. In a slash tree
a page whose last segment is a name with a dot (`/feed.xml`) navigates
through the server. An `ssr=false` page may be in either tree.

## Forms, raw HTML and NotFound in a view

A view holds the forms it writes, of any package, as handles, as it holds
resources:

- A form spread (`f.Attrs`, `f.Field`, `f.ErrorFor`) renders in the
  browser from the form's descriptor, which the page's table carries in
  member `d` while the browser renders views (development, or
  `ui.ServerNavigation(false)`); nothing changes with the default.
- A view navigation is answered only where the page's chain placed every
  form of the view; else it is the server navigation's answer.
- A 422 page carries in member `o` the texts sent and the input, never a
  sensitive, stored or file field's: always while the browser renders views,
  with the default where an expression or a block may render them again; a
  422 in place carries the same (`docs/forms.md`, "What a refused form writes
  back"). `f.Values` in a browser render gives that input back until an
  answer shows another state or until the page is left: back on the page, its view renders
  it without the failure, as the server's `GET` does. `f.Values` needs an
  input that travels (no file or stored file field; optional values
  travel): read initial values from a
  resource. `{{ rf := f.At(key) }}` translates; `At` inside an expression
  stays refused.
- `ui.NotFound(c)` in a universal template, `c` a call of a component of the
  module or `nil`: 404 on a document load; a view navigation's frame answer
  stays 200 and the browser renders `c`. `ui.Fail`, `ui.Redirect` and
  `ui.Moved` stop the view: decide in the resource (`cx.Fail(status)`,
  `cx.Redirect(to)`).
- `templ.Raw(s)` of a string the browser computes goes in unescaped, as on
  the server. A script element in it runs on a first load and never after a
  browser render (reported once in development). Constant HTML that declares a
  shadow root (`<template shadowrootmode>`) stops the view; in computed HTML the
  generator cannot see it: a navigation that finds one loads the document
  (but for an `ssr=false` page; `docs/navigation.md`), any other browser render leaves the template inert. An unbalanced fragment is
  the same text at the same place on both sides, so the region parses the
  same; what it opens or closes past the region (an unclosed element around
  the layout after the page, a stray end tag of an ancestor) differs, and
  only the development check sees it: write balanced fragments.
- `ctx` in a universal template only as the first argument of a call of the
  framework (`State`, `Query`, `res.Get`, …); anything else, and
  `ui.Request(ctx)`, stops the view with the way out (a resource, URL state,
  the page's parameters, or `//templstack:server`).
- A component marked `//templstack:server` is never rendered by the browser:
  a page or a block that calls it stops; place it through a shard.
- The browser code of these (`formRender.js`, `formAction.js`, about 5 KB
  gzip) loads only with a module of generated code that writes a form or
  raw HTML, or calls `f.Values` or `f.At` (`ui/assets.go` `builderImports`).

## ui.Head, URL state, storage and islands in a view

A view writes `@ui.Head() { ... }` as the server does: each call is a block of
head elements, merged into the head region in render order. The generator
computes each element's key, so a `meta`'s `name`, `property` and `itemprop`
and a `link`'s `rel` and `as` must be constants; what the server refuses at
render (a stylesheet, `http-equiv`, a reactive value, text, another element)
keeps the page rendered by the server, with the server's reason. A title from
a resource is read in a declaration: `{{ post := posts.Get(ctx, id) }}` then
`<title>{ post.Title }</title>` (a `{ posts.Get(ctx, id).Title }` inside
`<title>` is a reactive text, refused at generation). A component of any
package of the module that wraps `ui.Head` (a `Title(text)`) works too.

`Query` and `QueryFlag` at page level start from the destination URL's query,
so a read whose argument is URL state stays known before rendering.
A page signal (`Query`, `QueryFlag`, `LocalStorage`, `SessionStorage`,
`Memory`, `Broadcast`, `Leader`, `Snapshot`) written where it is used
(`@Pager(Query(ctx, "page", 1))`, `{{ n := Query(ctx, "n", 1).Get() }}`) is
declared by the view before its expression, as `{{ page := Query(ctx, "page",
1) }}` is, one signal per call, where the page evaluates it once,
unconditionally; inside a block it stops the view as a declaration there
does, and in a branch, a loop, a component's children, a shard's fallback, an
`else if`, a `case` or the right of `&&` or `||` it stops it: declare it at
page level. A use the browser cannot run with a declared signal
(`offset(page)`, `opts{Step: page}`) stops it the same way written inline.
A declared `Query`, `QueryFlag` or `Snapshot` in a loop's body or a
component's children stops the view too (the server refuses its key's
second declaration): declare it before; one in a branch of `if` or `switch`
is declared in that branch, and a storage signal keeps the view there.
`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast` and `Snapshot` render
their initial, as the server does; the bind restores them, a `Broadcast` to
the value this tab holds (another tab's answer comes later). A `Leader` renders
false and turns true once this tab leads. A shard placed with `Component`, `Defer`
or `Lazy` outside blocks is an island: the view writes its comments and its
fallback, and the runtime loads it with one shard request after the bind (a
`Component`'s content shows after that request; `browser/blockIsland.js`).
The shard is declared in the page's package or exported by another package
of the module (`@kit.Cards.Component(…)`), `var x = ui.NewShardN("name", F,
options)` or set once in that package's `func init`, with constant options.
A shard of a package behind middleware that guards code stops the view of a
page outside that middleware that places it (class `guardedCode`): ui places
it only in a render that ran that middleware, so the server refuses such a
page. Reading its handle (`Pending`, `Failed`, `Refresh`) builds, as the
server answers those without a check. Children of a placement are an error in any template: the shard's
request does not carry them. Inside a block, which renders again in the
browser, each of these stops the block: to show an island by state, keep it at
page level inside an element whose `hidden?={ … }` follows the state (a
`Lazy` island with a fallback element then loads when first shown;
`docs/migrationrecipes.md` 3.24). The development check
(`docs/dev.md`) compares the islands' comments too. `examples/page_modes`
holds a `ui.Head`, a `Query` pager and an island.

## Handles in components

A component may read the procedures, streams, forms and resources its own package
declares as package variables, as a page does: `@saveButton(label)` whose
body calls `save.Call(label)` or reads `save.Pending()`. Its browser form
takes each such handle as a hidden parameter after the builder, and every
caller passes it: a block or a view of the same package captures the
variable by name (`BlockOpen(..., save)`); one of another package names it
through the registry the component's package fills from init,
`templstackui.Handle("PKGPATH.listen")` (forms_templstack.go,
`RegisterHandles`), so an unexported handle needs no import. A handle's
name is public already (it is an endpoint). A component of a package
behind middleware that guards code is refused where the middleware does
not run, as before. A view whose component reads a resource this way lists
the component's reads with its own when the reads are known before
rendering: the page renders the component at page level (not in a
branch, a loop, the children of another component or a function literal,
and not passed on as a value), and the component reads at its own top
level with arguments it computes from its parameters, constants and its
own page-level declarations, by the rules of a page's reads; transitively
through the components it renders so. The page's reads export applies
each such component's reads function to the page's captures of its
handles, the call's arguments and the URL's query, in render order.
Anything else keeps the page's navigation through the server, with the
reason (`renders Header, which reads viewer in a branch (at
kit/header.templ:9:3)`, `reads viewer through Header in a branch`,
`passes Header, which reads viewer, to another component as a value, ...`).
The unread-field warning covers such reads: at the page, once per read,
it names the fields of the read's result that the COMPONENT never reads
("read nowhere by that component"); a read of the page's own
file of a resource the browser follows is warned of once, as followed. A
form (`ui.NewForm`) of its package is taken the same way: a
view that reaches it through a component answers a view navigation only
where the form's package placed it, as for a form the page writes itself.

## When a view's handles are read

A generated file registers its pages' views from init, and the init
functions of one package run in file order: a view's handles are therefore
not read at registration. `gen.RegisterView(key, source, reads, names,
handles)` takes the handles' names and a function that returns them; the
runtime calls it at first use, and every tree's `Handler()` (through
`ui.Assets()`) checks every registered view once every init ran: a handle
never created (a procedure, stream, resource or form variable never
assigned), or one the wire format cannot write, panics at start-up:
`ui: the view of page PKG.Page: its handle save was never created: assign
it in its declaration, or in an init function of its package`. A handle
assigned in `main` is too late for a tree whose `Handler()` is built
first, and a file set (`ui.Files`) a view names must exist earlier still,
when the generated init of the template's file runs (`docs/files.md`). The
same check panics for a view's code that names a file no file set registered
(`ui: the view of page P names the file ID, which no package registered`). A
procedure declared with `ui.Refreshes(&list)`, `list` assigned in a later
file's init, is fine. `RegisterHandles` records pointers to the handles'
variables, which `gen.Handle` reads at each use.

## Attributes passed to a component

A component that takes `attrs templ.Attributer` (or `templ.Attributes`)
and spreads it, `<dialog { Join(own.Attr(), attrs)... }>`, renders in the
browser when the caller passes a `templ.Attributes` literal, a handler or a
trigger of package `on`, a ref's `Attr()`, `Join` of those (nil parts
dropped, duplicate keys kept in order, as `rx.Join`), `Join()`, or `nil`
for a map. A handler passed on is the caller's: its table entry and
captures are the caller's, and its marker is written where the caller
makes the value. Attributes that may hold a handler stop when the
component spreads them inside a `for` loop, or makes a component value of
them; attributes a Go function returns stop: write the literal in the
template.

## Page modes

`//templstack:page ssr=false` needs a view that navigates (reads known before
rendering): otherwise `templstack generate` fails, naming the view's stop or
why it navigates through the server. `//templstack:page csr=false` has no
view, and what it may hold is checked at generation (next section). A page
template that writes `<!DOCTYPE>`, `<html>`, `<head>` or `<body>` is an
error in every mode: `pages do not write the document: ...`
(`docs/layouts.md`).

## What a csr=false page may hold

A `csr=false` page loads no runtime, so nothing that only the runtime makes
work may stand in it or in the components it calls: `State`, `Derived`,
`Ref`, the storage and snapshot signals, `Effect`, `Keep`, the bindings,
`ConfirmLeave`, every function of package `on`, a shard placed with `Defer`
or `Lazy`, and a shard with `Live`, `Every` or `Debounce`. Each is an error
of `templstack generate` at its line (on a page that loads the runtime, `Keep` works in
blocks: `docs/scripts.md`, "What a block keeps when it renders again"). The check follows the calls: into the
components of the page's package, and into the templates of the other
packages of the module, whose package is generated for it; such a call is
an error at the call, naming the first construct and its place:

    page.templ:11:3: csr=false page: calls kit.Counter, which uses State (at kit/kit.templ:18:10): it needs the browser runtime, which this page does not load

What the generator cannot look into is refused, since a handler in it
would never run: a Go function whose result implements `templ.Component`
(the interface, `templ.ComponentFunc`, any type with its `Render` method),
or is `templ.Attributes`, `templ.Attributer` or a type of package `rx` (a
signal); a component of another module; a shard whose
declaration it cannot read (built by a call, options spread, declared in
another package):

    page.templ:15:3: csr=false page: kit.Badge is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false
    built.templ:7:3: csr=false page: the options of the shard built cannot be read here: declare it as var built = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked

A Go function that returns a plain value, templ's functions (`templ.Raw`)
and the framework's components (`ui.Head`, `ui.Scripts`) may stand there.

## csr=false pages and values without a call

A `csr=false` page refuses every component and attributes that reach it
without a call, whose origin the generator cannot read: `@pkgVar`,
`@s.Body`, `@param` and `{ attrs... }` of a variable or a parameter (`csr=false
page: X is a component value the generator cannot check: call the component
by name, or remove csr=false`; `... X are attributes the generator cannot
check: write them in the template, or remove csr=false`). A call by name,
children, `templ.NopComponent` and an attributes literal pass.

## What a view publishes

On a page the server renders, a resource read in `{{ }}` (or in any
expression the page evaluates once) reaches the page only through what the
template writes from it (`docs/resources.md`). In a view the read is a
local of the view, and every branch that depends on it is in the view's
source:

```templ
{{ acct := account.Get(ctx) }}
if acct.Admin {
	<a href="/admin/x">Admin</a>
}
```

When views navigate, the read's whole result travels as data, and the admin
branch is in the view's module for every visitor who may load it.
`templstack generate -explain` prints a note under each such page (`note:
the view reads R: its whole result and every branch that depends on it
reach the browser on a navigation`), and the generator warns of each
exported field of such a result that the page never reads, counting what
the components it passes the value to read (`docs/resources.md`):

```
the resource account is read by the view of page Home, so its whole result reaches the browser on a navigation: field Account.Email is read nowhere by the page; return a view type that holds only what the page shows
```

Return a view type per resource, and put no secret in markup.

The view module holds the markup of every branch of the page. A guard written
in a layout, or a page that refuses in its own template, does not cover it: the
module is public code, served to a visitor the guard refuses, unless the
package sits behind guarded middleware, which then serves it only through that
middleware (`examples/statuses/staff` and `TestStaffRoomMarkupIsPublicCode`;
`docs/layouts.md`, "A guard written in a layout"). It holds the markup of the
components it calls too: a component of a package whose code middleware
guards, with markers or without, keeps the page without a view unless the
view is served through that middleware (`docs/middlewarecode.md`, class
`guardedCode`); mark such a page `//templstack:server`, or move the component.

A read a view lists is an endpoint all the same: every visitor its package's
middleware admits calls `POST /_templstack/resource/NAME` directly, with any
arguments, whether or not a page shows it to them. Neither the page's
parameters nor a read's arguments are signed: authorise inside the resource
(`docs/resources.md`, "Security").

None of the page words is a guard:

- `ssr=false` keeps the page's HTML out of a document load, nothing more. Its
  view is served to every visitor (through the package's middleware when
  that guards code), its data by each read's own checks, and a `GET` with
  `X-Templstack-Navigate: 1` gets the page rendered whole by the server.
- `csr=false` leaves the runtime out of the page. The resources, forms and
  shards the page uses stay endpoints, reached without the page.
- `//templstack:server` on a page registers no view, so a branch the server
  does not render stays off the browser. What it renders is the visitor's, a
  block inside it publishes its branches and captures as any block
  (`docs/security.md`, "What reaches the browser"), and its procedures,
  resources and shards are endpoints. On a component it keeps the markup out
  of the browser's code only until a render shows it; placed as an island,
  whoever passes the shard's middleware asks for it with any arguments.
- A view outside guarded middleware is named by its content and cached for a
  year (`public, immutable`): guarding the page in a later deploy takes back
  no copy (`docs/middlewarecode.md`, "Published code stays published").

While the browser renders views, a page carries in its table (member `d`) the
descriptor of every form its view reaches: the form's name, its upload
limit, the paths of its sensitive and direct fields (a row's sensitive
field once, without its index: `Users.Pin`, a field's name, never a value)
and the names it refreshes. It carries it also for a form in a branch the server did not
render, but only for a form placed for the request: a form of a guarded
package whose middleware did not run for the page is left out, on a full
page as on a view navigation; an error page carries none.

That is the whole entry of a form the page does not render for this visitor
(`if admin { @form }`): its name, whether it uploads, the upload limit, and
the paths of its direct and sensitive fields and what it refreshes, such as
`["admin.invite",false,0,null,["Token"],null,null]`
(`TestViewNavigationFormDescriptors`). It holds no value, no initial input
and no token. A form's name and shape are public to every visitor of a page
whose view can reach it; its values are not. A form whose existence must stay
private belongs to a package behind guarded middleware: a page outside that
middleware gets neither its descriptor (`TestViewFormDescriptorNeedsPlacement`)
nor a view that uses its code (class `guardedCode`, `docs/middlewarecode.md`;
a guard written in a layout does not cover the view module, `docs/layouts.md`).

Member `o` of a 422 page leaves out file fields, stored file fields, the fields named in
`ui.Sensitive` and those written as password inputs (`docs/formfields.md`).

## Middleware around the handler

Middleware wrapped around a tree's `Handler()`,
outside the chains the framework runs, sees a data request at the page's
URL, once, and never in the form of the resource endpoint: a wrapper that
guards by path with exemptions (`/login` open, every other path signed in)
would let a data request to an exempt page reach resources that
`POST /_templstack/resource/NAME` refuses. Before `ui.ServerNavigation(false)`
such a wrapper must apply to a `POST` carrying `X-Templstack-Data: 1` the
rule it applies to `/_templstack/resource/`, or guard with the tree's own
middleware (`//templstack:middleware`), which the framework runs in the
endpoint's form for every read. Such a wrapper does not know the page's
route yet: `ui.IsViewNavigation(r)` is false there, and `ui.IsDataRequest(r)`
true only while `ui.ServerNavigation(false)` is set; the tree's middleware
gets both right.

## Before views could navigate by default

The points to settle before `ui.ServerNavigation` could default to
`false`:

- Method-sensitive middleware. Every view navigation is a `POST` to the
  page's URL: rate limits on `POST`, CSRF filters, page-view counters and
  access logs that tell reads from writes by method now see one per
  navigation.
- A resource chain's response headers. Each read's chain writes on the
  frame answer: a `Content-Security-Policy` or `Set-Cookie` it sets lands
  there, and a policy header can change the head digest: the frame no
  longer matches and the page renders again on the server.
- A guarded view's address. A view behind middleware that guards code is
  named, as a code module is, by its directory and key, not its text, so
  `pages.js` confirms no guess of its markup: its address stays when its
  text changes, revalidated by its ETag, its text in the build value.

## Parameters

A view takes an `int` parameter as a BigInt, `[]string` as a list and an
optional `*string` as `null` or its string. For a navigation it renders, the
browser reads the parameters from the address as the generated readers do
(`readParam` in `browser/navigateView.js`, pinned by
`browser/testdata/params.json`); an optional one is `null` when the address
leaves its segment out. A value the server would refuse, or of which the
browser is not sure, leaves the navigation to the server.

In the view, `p == nil`, `p != nil`, `*p` and passing `p` to a component or
a function that takes a `*string`, a link among them (`links.Docs(p)`,
`links.Docs(nil)`), run as on the server; `*p` of nil panics in both. Two
optional values are not compared with each other (Go compares the
pointers), and `&s` is refused: a view has no pointers of its own. A typed
parameter (`UnmarshalText`), also optional, or an optional `*int` keeps the
page on the server: `parameter c has type *Code, whose UnmarshalText runs
only on the server`; `parameter n is optional (*int): a view's optional
parameter has type *string`.

## Text that is not UTF-8

A resource whose result holds such text fails the navigation's read, and the
page is rendered on the server instead, where a read the browser follows fails
it (500): pass the text through `ui.ValidText` in the resource
(`docs/values.md`, "Strings").

## What a later stage would add

A navigation cache; navigations that skip the layouts' render when they
cannot change; reads whose arguments come from another read.

## The gates

Measured by `internal/gate` (`internal/gate/README.md`): pages written to
qualify, a navigation in place against the page data request of the same
page, best of five runs, on a shared machine (load average 3 to 7).

| Page | navigation gz | data gz | gz ratio | navigation µs | data µs | CPU ratio | data + frame check µs (estimate) |
| --- | --- | --- | --- | --- | --- | --- | --- |
| rows 50 | 3411 | 1254 | 2.72 | 344 | 57 | 6.0 | 84 |
| **rows 500** | 22156 | 8638 | **2.56** | 2601 | 486 | **5.35** | 513 |
| rows 5000 | 203832 | 80044 | 2.55 | 26526 | 5262 | 5.0 | 5289 |
| item | 1226 | 444 | 2.76 | 102 | 14 | 7.1 | 41 |
| small | 584 | 84 | 6.95 | 40 | 8 | 4.9 | 35 |

- Gate 1, the data answer at least 2x smaller in gzip on the 500-row page:
  passes, 2.56x.
- Gate 2, server CPU per navigation at least 2x lower: passes, 5.35x (5.07x
  with the frame check's estimate: the navigation of a page of the same
  layout whose region holds a heading, about 27 µs, added to the data
  request).
- Gate 3, an uncached navigation no slower: not measured.

The resources here cost next to nothing; a resource that does real work
lowers both ratios by that work on both sides.
