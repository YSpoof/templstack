# Spec Delta

## ADDED Requirements

### Requirement: ui.NotFound in a view or a block
A view or a block SHALL build with `@ui.NotFound(c)` when `c` is `nil` or a call of a component of the module (of the page's package or of another package of the module that generates), not generic and not written in Go. The browser SHALL write the body of `c`, or nothing for `nil`, where the server renders `c` and sets the status 404 on a document's answer; the browser's render equals the server's markup. The decision SHALL stay in the template: the page's resource data decides, and the browser, which has the same data, takes the same branch.

#### Scenario: A page that decides it has nothing to show
- **WHEN** a page reads a resource and, for 4 rows, calls `@ui.NotFound(goneRow(rows[3].Title, len(rows)))`, otherwise writes `found`, then `after` and `@ui.NotFound(nil)`; and is rendered by the server and by its view
- **THEN** the page region is equal, and the server's answer to the document load is 404 (`/notfound` of the pages suite)

#### Scenario: In a block
- **WHEN** a block calls `ui.NotFound` with a component and with `nil`
- **THEN** the browser's render equals the server's (`NotFound`)

#### Scenario: In the verdicts
- **WHEN** `-explain` lists a page that calls `@ui.NotFound(missing(strconv.Itoa(n)))` and `@ui.NotFound(nil)` in a `switch`
- **THEN** its verdict is `view; navigable`

#### Scenario: A component held in a variable
- **WHEN** a page binds `body := missing("x")` and calls `@ui.NotFound(body)`
- **THEN** the page has no view: `server: has an expression the browser cannot run: result of missing of type templ.Component is not supported in a reactive expression`

### Requirement: templ.Raw in a view or a block
A view or a block SHALL build with `@templ.Raw(s)` of a string the browser computes (a resource's field, a parameter, a constant, a function the translator translates), written by `b.raw(s)`, unescaped as templ writes it. It SHALL stop with `writes templ.Raw of HTML the browser cannot compute (REASON): return the HTML from a resource, or place it through a shard` for HTML Go computes at render, and with `writes templ.Raw with errors: pass the HTML alone, and handle the errors where it is made` for a call with more than one argument or a spread.

#### Scenario: Raw HTML in a view
- **WHEN** a page writes `@templ.Raw(r.Title)` for each row of a resource, `@templ.Raw("&amp;&nbsp;<!-- c --><br><b>open")` and `@templ.Raw(icon("trash"))` of a package function of constants
- **THEN** the browser's render equals the server's, entities, a comment, a void element and an unclosed element included (`/raw`)

#### Scenario: In a block
- **WHEN** a block writes `@templ.Raw` of a parameter
- **THEN** the browser's render equals the server's (`Raw`)

#### Scenario: HTML that Go computes
- **WHEN** a page writes `@templ.Raw(fmt.Sprint(greeting))`, and a block the same
- **THEN** the page's verdict is `server: writes templ.Raw of HTML the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): return the HTML from a resource, or place it through a shard`, and the block's stop is the same text

#### Scenario: With errors
- **WHEN** a block writes `@templ.Raw` with an error as its second argument
- **THEN** the block stops with `writes templ.Raw with errors: pass the HTML alone, and handle the errors where it is made`

### Requirement: The ctx rule in a view or a block
In a view or a block the template's `ctx` SHALL appear only as the first argument of a call whose callee is declared in a package of the framework's module and, in package `ui`, is a method (`State`, `Query`, `res.Get`, `f.At`): any other use SHALL stop with `X reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server`. A function of package `ui` given `ctx` (`ui.Request`, `ui.Cookie`, `ui.Flashed`, `ui.Session`, ...) SHALL stop with `X reads the request: take the path from the page's parameters, the query from URL state (Query), cookies, headers, the session or the viewer from a resource; or mark the component //templstack:server`. The message SHALL replace the translator's where a translation fails on such a use, and name the use as written.

#### Scenario: A function given ctx
- **WHEN** a page writes `{ viewerOf(ctx) }` with `viewerOf` a function of its package that reads `ctx.Value`
- **THEN** its verdict is `server: viewerOf(ctx) reads the request through ctx: a universal template reads data only through resources; call a resource and pass what it returns, or mark the component //templstack:server`

#### Scenario: A value of ctx
- **WHEN** a page writes `{ ctx.Value(viewerKey{}).(string) }`
- **THEN** its verdict is `server: ctx.Value(viewerKey{}) reads the request through ctx: …` with the same text

#### Scenario: A function of package ui
- **WHEN** a page writes `{ ui.Cookie(ctx, "theme") }` or `{ ui.Request(ctx).URL.Path }`
- **THEN** its verdict is `server: ui.Cookie(ctx, "theme") reads the request: take the path from the page's parameters, …` and, for the second, `ui.Request(ctx).URL.Path reads the request: …`

#### Scenario: In a component a block calls
- **WHEN** a block calls `greet`, whose body calls `viewer(ctx)`
- **THEN** the block stops with `calls greet, whose body viewer(ctx) reads the request through ctx: …`, at the place in the callee

### Requirement: Stops that name what to write instead
A view or a block SHALL stop at `ui.Fail`, `ui.Redirect` and `ui.Moved` with `calls ui.NAME: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`; at a read of a package variable with `reads NAME, a package variable: the browser has no value for it; use a constant, a parameter or a resource`; and a page function written in Go with `a page function written in Go: write it as a templ page, or mark it //templstack:server`.

#### Scenario: A decision
- **WHEN** a page calls `ui.Fail` and a block calls `ui.Fail`
- **THEN** the page's verdict and the block's stop say `calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`

#### Scenario: A package variable
- **WHEN** a page reads `greeting`, a package variable
- **THEN** its verdict is `server: reads greeting, a package variable: the browser has no value for it; use a constant, a parameter or a resource`

#### Scenario: A page written in Go
- **WHEN** a page is a Go function
- **THEN** its verdict is `server: a page function written in Go: write it as a templ page, or mark it //templstack:server`

### Requirement: A component marked //templstack:server
A component marked `//templstack:server` SHALL never be built for the browser, and its body, which may read the request, SHALL not be judged. A page or a block that calls it SHALL stop with `calls NAME, which is marked //templstack:server, so the browser cannot render it; place it as an island: var NAME = ui.NewShardN("PKG.NAME", C) and @NAME.Component(ARGS), or mark the page //templstack:server`, `ui.NewShard0` to `ui.NewShard3` by the number of parameters, and with more than three parameters `a shard of C with at most three arguments (ui.NewShard0 to ui.NewShard3)`. `-explain=all` SHALL list the component as `//templstack:server`.

#### Scenario: A page and a block that call it
- **WHEN** a page calls `@Comments("x")` of a marked component, once at page level and once inside an `if` over state
- **THEN** the page has no view, its verdict and the block's stop say `calls Comments, which is marked //templstack:server, so the browser cannot render it; place it as an island: var comments = ui.NewShard1("servermark.comments", Comments) and @comments.Component(id), or mark the page //templstack:server`, and the component's stop is `//templstack:server`

## MODIFIED Requirements

### Requirement: The page check
The generator SHALL give a page a view only when the page has a page
region, parameters of type `string`, `int` or `[]string`, no
`//templstack:server`, and a body that follows the rules of a block plus
page-level state, blocks of its own and reads of resources, procedures and
forms, and, at page level outside every block, calls of `ui.Head`, `Query`,
`QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot`, and shards
placed with `Component`, `Defer` or `Lazy`; otherwise it SHALL name the
first construct that stops it.

#### Scenario: A qualifying page
- **WHEN** a page with a layout reads a resource of its package in a `for` and declares `State`
- **THEN** the page has a view

#### Scenario: Live state counts as state
- **WHEN** a qualifying page declares `LiveState` instead of `State`
- **THEN** the page still has a view

#### Scenario: A resource of another package
- **WHEN** a page reads `shared.Items.Get(ctx)`, a resource of another package
- **THEN** the page has a view, as with an alias of it in its own package

#### Scenario: Each stop has its text
- **WHEN** a page has no layout, takes a `*string`, reads a package variable, writes a checkbox of a `bool` field without a value, or multiplies floating-point values
- **THEN** its verdict is `SSR:` with that construct's text and place

#### Scenario: A defect of the builder
- **WHEN** the view builder panics on a page
- **THEN** that page stops with `the view builder failed here (a defect: please report)` and generation goes on

#### Scenario: Decisions in a template
- **WHEN** a page or a block calls `ui.Fail`, `ui.Redirect` or `ui.Moved`
- **THEN** the stop says `calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`, naming the function

### Requirement: ui.NotFound in a page of a view
A page that calls `ui.NotFound(body)` SHALL answer a document load with 404
and the body, and a server navigation with 404, a frame digest and the body;
a view navigation SHALL be answered 200 with the frame document
(`X-Templstack-View: 1`) and the region left to the browser's render of the
view, which renders the body; the page data request SHALL answer the reads as
for any page. The generator builds a page that calls `ui.NotFound` with a
component of the module or `nil` (see "ui.NotFound in a view or a block"), so
the generated view renders the body.

#### Scenario: A post that is gone
- **WHEN** a page whose region decides from its read that the post is gone calls `ui.NotFound` with a body, and is loaded, navigated to by the server, and by view
- **THEN** the load answers 404 with `<p>no post `, the server navigation 404 with a frame digest, the view navigation 200 with the frame document and none of the body, and the page data request 200 with no view header
