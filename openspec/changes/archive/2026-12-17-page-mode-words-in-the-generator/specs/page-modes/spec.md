## ADDED Requirements

### Requirement: An ssr=false page needs a view that navigates in the browser
The generator SHALL report, as an error at the page's template, an
`ssr=false` page whose view does not exist (`ssr=false page: the browser
renders its first load, but it has no view: it WHY (at FILE:L:C); make it
renderable in the browser or remove ssr=false`) or whose view navigates
through the server (`ssr=false page: the browser renders its first load, but
its view navigates through the server: it WHY (at FILE:L:C); make its reads
known before rendering or remove ssr=false`), WHY the construct the page
check names. A page with `//templstack:server` SHALL be left to the routes
generator's error.

#### Scenario: No view
- **WHEN** an `ssr=false` page writes a `<script>` element
- **THEN** generation fails at the template with `ssr=false page: the browser renders its first load, but it has no view: it writes a <script> element (at page.templ:14:2); make it renderable in the browser or remove ssr=false`

#### Scenario: A view that navigates through the server
- **WHEN** an `ssr=false` page reads a resource inside an `if` over a state
- **THEN** generation fails at the template with `ssr=false page: the browser renders its first load, but its view navigates through the server: it reads count in a branch (at page.templ:23:8); make its reads known before rendering or remove ssr=false`

#### Scenario: A page that qualifies
- **WHEN** an `ssr=false` page holds a paragraph
- **THEN** it has a view that navigates and `-explain` says `CSR, ssr=false: the browser renders the first load`

### Requirement: A csr=false page has no view and runs nothing that needs the runtime
The page check SHALL give a `csr=false` page no view and the verdict stop
`csr=false: the page loads no runtime`. The generator SHALL report, as an
error at its call, each construct of the page and of the components of its
package it calls, each followed once, that only the runtime makes work:
`State`, `LiveState`, `Derived`, `LocalStorage`, `SessionStorage`,
`Snapshot`, `Effect`, `Keep`, `Ref`, `ConfirmLeave`, `Bind`, `BindGroup`,
`BindAt` and `BindField` of package `rx`, any function of package `on`, a
shard placed with `Defer` or `Lazy`, and a shard declared with `ui.Live`,
`ui.Every` or `ui.Debounce` placed with `Component`, as `csr=false page: X
needs the browser runtime, which this page does not load`, X naming the
construct (`on.Click`, `later.Defer`, `the shard live, with Live, Every or
Debounce,`). A component called by two `csr=false` pages SHALL be reported
once. Resources, `Query` read by `Get`, forms, `ui.Head` and a shard placed
with `Component` and no words SHALL be no error, and layouts and components
of other packages SHALL not be checked.

#### Scenario: Constructs of the runtime
- **WHEN** a `csr=false` page declares `State`, writes `on.Click(...)` and `Keep()`, and places `later.Defer(nil)` and `live.Component()`, `live` declared with `ui.Every`
- **THEN** generation fails at each call with `csr=false page: State needs the browser runtime, which this page does not load`, and the same for `on.Click`, `Keep`, `later.Defer` and `the shard live, with Live, Every or Debounce,`

#### Scenario: A component of the page's package
- **WHEN** two `csr=false` pages call a component that declares `LocalStorage` and writes `Bind(v)`
- **THEN** each of the two calls is reported once, at the component's file and line

#### Scenario: What works without it
- **WHEN** a `csr=false` page reads `Query` with `Get`, reads a resource, calls `ui.Head` and places `later.Component()`
- **THEN** no error is reported for them, and `-explain` says `SSR, csr=false: no runtime`

### Requirement: A page does not write the document
The generator SHALL report, as an error at the element, each `<!DOCTYPE>`
and each `html`, `head` and `body` element of a page template, whatever its
mode and also when it is `bare`, also among the nodes of an `if`, a `for` or
a `switch`: `pages do not write the document: the root layout or the
framework's default document writes it; remove <!DOCTYPE>, <html>, <head> and
<body> and set the title with ui.Head`. A template that is no page SHALL be
no error.

#### Scenario: A bare page that writes the document
- **WHEN** a `//templstack:page bare` template writes `<!DOCTYPE html>` and `<html><body>…</body></html>`
- **THEN** generation fails at the doctype and at `<html>` with the message

#### Scenario: A head in an if
- **WHEN** a page writes `<head>` inside an `if` and `<body>` after it
- **THEN** each is reported

#### Scenario: A component that is no page
- **WHEN** a template without `//templstack:page` writes `<!DOCTYPE html><html></html>`
- **THEN** no error is reported
