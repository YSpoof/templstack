# templ-integration Specification

## Purpose

Lets reactive expressions be written in templ files as ordinary Go marker
calls, generates the Go for those files in one command, and reports every
error at its place in the `.templ` file.

## Requirements

### Requirement: Template files are plain templ
A template file SHALL be a templ file (`name.templ`) that templ's own parser
accepts as it is. Reactive expressions SHALL be written as calls of the
framework's marker functions in places where templ accepts a component call
or an attribute spread. templ's formatter SHALL leave the marker calls
unchanged.

#### Scenario: templ tools accept the file
- **WHEN** `templ fmt` runs on a template file that holds marker calls
- **THEN** it reports no error and the marker calls are unchanged

### Requirement: Reactive text
`@Text(expr)` SHALL render the text form of the expression's value and keep
it up to date: when a signal the expression read changes in the browser, the
expression SHALL run again and the text SHALL be replaced. A variable other
than a signal that the expression uses SHALL keep the value it had at render
time.

#### Scenario: Counter
- **WHEN** a component renders `@Text(count.Get())` with `count` holding `1` and a handler sets `count` to `2`
- **THEN** the page first shows `1` and then `2`

#### Scenario: Captured variable fixed at render
- **WHEN** a component renders `@Text(count.Get() * step)` with `step` equal to `10` and `count` changes from `1` to `2`
- **THEN** the text changes from `10` to `20`

### Requirement: Reactive attribute
`{ Attr(name, expr)... }` in an opening tag SHALL set the attribute `name`
from the expression and keep it up to date. A `bool` value SHALL add the
attribute when true and leave it out when false; any other value SHALL be
written as its text form. `{ Attrs(name, expr, ...)... }` SHALL do the same
for several name and value pairs.

#### Scenario: Hidden toggled
- **WHEN** `<p { Attr("hidden", !open.Get())... }>` is rendered with `open` false and `open` then becomes true
- **THEN** the element is first hidden and then shown

#### Scenario: Several attributes
- **WHEN** `<b { Attrs("hidden", n.Get() == 0, "title", If(on.Get(), "a", "b"))... }/>` is rendered with `n` holding `0` and `on` true
- **THEN** the element has the attributes `hidden` and `title="a"`

### Requirement: Event handler
An event SHALL be bound in one way, a function of package
`github.com/yspoof/templstack/on`, imported by name, spread on the element:
`{ on.Click(fn)... }`, directly or forwarded through a component. `fn` SHALL be a function literal or shared function
of type `func()` or `func(Event)`, run in the browser each time the event
fires on the element.
It SHALL never run on the server and SHALL still be type-checked when the
application is built. It MAY call a procedure of any package.

#### Scenario: Click handler
- **WHEN** `<button { on.Click(func() { count.Set(count.Get() + 1) })... }>` is clicked twice with `count` holding `0`
- **THEN** `count` holds `2` and the handler never ran during the server render

#### Scenario: Handler taking the event
- **WHEN** `<input { on.KeyDown(func(e Event) { last.Set(e.Key()) })... }/>` receives the key `Enter`
- **THEN** `last` holds `Enter`

#### Scenario: Procedure of another package
- **WHEN** a handler calls `store.Save.Call(name.Get())` where `Save` is a procedure declared in package `store`
- **THEN** the handler calls that procedure in the browser

#### Scenario: Shared function as the handler
- **WHEN** a template declares `{{ reset := func() { count.Set(0) } }}` and writes `<button { on.Click(reset)... }>`
- **THEN** the handler's generated entry equals the entry of `on.Click(func() { count.Set(0) })`

### Requirement: One function per standard event
Package `on` SHALL have one function per standard element event, generated
from one list that follows the HTML standard's global event handlers
(including `command`), and one function per event that fires only on the
window or the document (the HTML standard's window event handlers, the
document's `visibilitychange`, and `prerenderingchange`), generated from a
second list that records each event's target, except for the events without
a handler form.

#### Scenario: Misspelled event
- **WHEN** a template writes `{ on.Clik(func() { ... })... }`
- **THEN** the Go compiler and the editor report `on.Clik` as undefined

#### Scenario: Window-only event
- **WHEN** a template looks for `on.PopState`
- **THEN** the function exists and binds `popstate` inside `on.Window`

#### Scenario: Event without a handler form
- **WHEN** a template looks for `on.BeforeUnload` or `on.DOMContentLoaded`
- **THEN** no such function exists

### Requirement: Custom events
`on.Event(name, fn)` SHALL bind a custom event. A name holding `-`, `:`, `.`
or an upper-case letter SHALL be bound as written. An unknown all-lower-case
name SHALL be bound as written with a warning. A name within two edits of a
standard event SHALL be an error with the suggestion. A standard name in any
case SHALL be an error naming the function to use; outside a wrapper, a
window or document event SHALL be an error that shows the wrapper to write.

#### Scenario: Custom event
- **WHEN** a template writes `{ on.Event("item-added", func() { ... })... }`
- **THEN** generation succeeds and the handler runs when an `item-added` event fires on the element

#### Scenario: Unknown lower-case name
- **WHEN** a template writes `{ on.Event("zzzzzz", func() { ... })... }`
- **THEN** generation succeeds with a warning that the event is not known and is bound as written

#### Scenario: Misspelled standard name
- **WHEN** a template writes `{ on.Event("clcik", func() { ... })... }`
- **THEN** generation fails at the name with `did you mean on.Click?`

#### Scenario: Standard name through Event
- **WHEN** a template writes `{ on.Event("click", func() { ... })... }`
- **THEN** generation fails at the name, naming `on.Click`

#### Scenario: Window event through Event
- **WHEN** a template writes `{ on.Event("popstate", func() { ... })... }`
- **THEN** generation fails at the name, saying `popstate` fires on the window and showing `on.Window(on.PopState(...))`

#### Scenario: Window event through Event inside the wrapper
- **WHEN** a template writes `{ on.Window(on.Event("popstate", func() { ... }))... }`
- **THEN** generation fails at the name, naming `on.PopState`

### Requirement: Valid event names
An event name given to `on.Event` SHALL be a string constant of visible ASCII
characters, without space and without `"`, `'`, `` ` ``, `<`, `>`, `/`, `=`
and `&`.

#### Scenario: Invalid name
- **WHEN** a template writes `{ on.Event("my event.x", func() { ... })... }`
- **THEN** generation fails, saying an event name holds visible ASCII characters only

### Requirement: One handler form
A function of `on` outside a direct spread on an element and outside the
forwarding places (Requirement: Attributes forwarded to a component) SHALL be
an error at generation, and a dot import of `on` SHALL be refused. `rx.On`, `Do`,
`OnEvent`, `OnClick`, `OnInput`, `OnChange` and the attribute form with a
wrapper (`onclick={ ... }`) SHALL NOT exist. The generated form `OnRef`
SHALL stay for Go helpers.

#### Scenario: Handler outside a spread
- **WHEN** a template writes `{{ h := on.Click(func() {}) }}`
- **THEN** generation fails at the call, saying a handler is a spread on an element or passed to a component as an argument

#### Scenario: Dot import of on
- **WHEN** a template file has `import . "github.com/yspoof/templstack/on"`
- **THEN** generation fails at the import, saying `on` is imported by name

### Requirement: Old handler forms name the new one
The old attribute form and `On(...)` SHALL be an error that shows the form to
write. The `OnClick`-style names SHALL give the compiler's `undefined` error
followed by a line naming the function to write (`on.Click`, `on.Input`,
`on.Change`, `on.Event`).

#### Scenario: Old string form
- **WHEN** a template writes `<button { On("click", func() { n.Set(0) })... }>`
- **THEN** generation fails at the call, and the message shows `{ on.Click(func() { ... })... }`

#### Scenario: Old OnClick name
- **WHEN** a template writes `{ OnClick(func() {})... }`
- **THEN** generation fails with `undefined: OnClick` and a line saying the function to write is now `on.Click`

### Requirement: Generated-only names live apart
Names that exist only for generated code SHALL live in package
`github.com/yspoof/templstack/rx/ref`, not in `rx`, so they do not collide with names of a package
that imports `rx` with a dot.

#### Scenario: Component named Toggle
- **WHEN** a package that imports `. "github.com/yspoof/templstack/rx"` declares `templ Toggle()`
- **THEN** generation succeeds without a collision

### Requirement: Generated code imports from the generated-only package
Names of package `ui` that exist only for generated code SHALL live in
`github.com/yspoof/templstack/ui/gen`, and the exported set of `ui` SHALL be pinned by a test, so
application code and the generated code do not collide.

#### Scenario: Generated file imports gen
- **WHEN** `templstack generate` writes a file that registers its expressions
- **THEN** the file imports `github.com/yspoof/templstack/ui/gen` and not a generated-only name of `ui`

### Requirement: Attribute names refused alike on both sides
The browser SHALL refuse exactly the reactive attribute names that the server
refuses, and the limits SHALL agree; a shared table of names and limits SHALL
be read by the tests of both sides.

#### Scenario: Name in the shared table
- **WHEN** the shared table lists a reactive attribute name as refused
- **THEN** the server refuses it at render and the browser refuses it when binding

### Requirement: Static expressions have no binding
A reactive text or attribute whose expression captures no signal SHALL be
rendered as its value only, with no binding and no script reference in the
HTML.

#### Scenario: Text from a parameter
- **WHEN** a component renders `@Text(title)` with `title` a `string` parameter
- **THEN** the HTML holds the escaped title as plain text and no binding marker

### Requirement: Names with and without prefix
The template vocabulary SHALL be usable without a package prefix through
`import . "github.com/yspoof/templstack/rx"` and with the prefix through the ordinary import. Both
spellings SHALL generate the same behavior.

#### Scenario: Prefix-free
- **WHEN** a template imports `. "github.com/yspoof/templstack/rx"` and writes `@Text(count.Get())`
- **THEN** generation succeeds and the page shows the count reactively

#### Scenario: Prefixed
- **WHEN** a template imports `"github.com/yspoof/templstack/rx"` and writes `@rx.Text(count.Get())`
- **THEN** generation succeeds and the page behaves as the prefix-free one

### Requirement: State from the component context
`State(ctx, initial)` SHALL create a signal from templ's implicit `ctx` with
the given initial value. The signal SHALL belong to the render that `ctx`
comes from; two renders SHALL never share a signal. Components SHALL need no
framework parameter.

#### Scenario: Signal in a component
- **WHEN** `templ Counter(start int)` holds `{{ count := State(ctx, start) }}` and renders `@Text(count.Get())` with `start` equal to `5`
- **THEN** the page shows `5` and the browser can change it

#### Scenario: Two requests
- **WHEN** two visitors load the same page and one changes a signal
- **THEN** the other visitor's page does not change

### Requirement: State outside a page render
`State` called with a context that carries no render context SHALL panic
with a message that names `ui.Page`.

#### Scenario: Plain context
- **WHEN** a component that calls `State` is rendered with `context.Background()`
- **THEN** the render panics and the message names `ui.Page`

### Requirement: One generate command
`templstack generate [directory...]` SHALL process every given directory and its
subdirectories that hold `.templ` files, the current directory when none is
given. It SHALL write `name_templ.go` beside each `name.templ`, holding the
Go of the component and the JavaScript of its reactive expressions. Running
`templ generate` SHALL NOT be needed. Exit status SHALL be 0 on success and
non-zero otherwise.

#### Scenario: Two packages
- **WHEN** the command runs on a tree with `.templ` files in two directories
- **THEN** each `.templ` file has its `_templ.go` file beside it and both packages build with `go build`

#### Scenario: No extra files at run time
- **WHEN** an application built with `go build` from the generated files is started
- **THEN** its pages are interactive without any file beside the binary

### Requirement: Output equal to templ's for files without markers
For a `.templ` file that holds no marker call, the generated file SHALL be
byte-for-byte equal to what templ's own `templ generate` writes for it when
run at the root of the file's module, at the pinned templ version, in any
directory of the module. The template's name in templ's run-time errors
SHALL therefore be its path relative to the module's root, whatever
directories `templstack generate` is given.

#### Scenario: Plain templ file
- **WHEN** a `.templ` file without markers is generated by `templstack generate` and by `templ generate` run at the module's root
- **THEN** the two `_templ.go` files are identical

#### Scenario: Nested directory
- **WHEN** a `.templ` file without markers two directories below a package of the module is generated by both
- **THEN** the two `_templ.go` files are identical, both naming the template by its path from the module's root

#### Scenario: Other directories given
- **WHEN** `templstack generate` runs once at the module's root and once on two of its subdirectories
- **THEN** the second run changes no file

### Requirement: Repeatable generation
Generating twice from the same input SHALL give identical bytes, and a
generated file whose content did not change SHALL NOT be written again.

#### Scenario: Second run
- **WHEN** `templstack generate` runs twice without a change to any source file
- **THEN** the second run modifies no file

### Requirement: Errors point into the templ file
Every error SHALL be reported as `file.templ:line:column: message`, with the
position in the `.templ` file. This SHALL hold for templ syntax errors, Go
type errors in the template, reactive expressions outside the vocabulary,
and name collisions caused by the dot import.

#### Scenario: Translator rejection
- **WHEN** a template writes `@Text(strings.ToUpper(name.Get()))`
- **THEN** the error names the `.templ` file, the line and column of the call, and says that the call is not supported in a reactive expression

#### Scenario: Go type error
- **WHEN** a template writes `@Text(nme.Get())` and `nme` is not declared
- **THEN** the error is `page.templ:LINE:COLUMN: undefined: nme` with the position of `nme`

#### Scenario: Name collision from the dot import
- **WHEN** a package that imports `. "github.com/yspoof/templstack/rx"` also declares its own `Text`
- **THEN** the error names a `.templ` or `.go` position of the colliding declaration and generation fails

#### Scenario: templ syntax error
- **WHEN** a template has an element that is never closed
- **THEN** the error names the `.templ` file and the position templ reports

### Requirement: Nothing written for a package with an error
When any file of a package has an error, no generated file of that package
SHALL be created or changed, its whole route tree SHALL stay unwritten, and
packages outside the tree that import an unwritten package, also those of a
second tree, SHALL NOT be written either. The command SHALL exit non-zero.
Packages unrelated to the failure SHALL still be generated.

#### Scenario: Importer outside the tree
- **WHEN** a package of a route tree fails and a package outside the tree imports another package of it
- **THEN** neither the route file nor the importer's generated files are written, and an unrelated package is generated

#### Scenario: Error in one of two files
- **WHEN** a package holds `a.templ` without errors and `b.templ` with an error, and both have generated files from before
- **THEN** neither `a_templ.go` nor `b_templ.go` changes and the command exits non-zero

### Requirement: Packages generated in import order
The directories of one run SHALL be generated in the order of the module's
own imports, also through packages that hold no templates, so a package is
type-checked against the generated code of every package it imports. An
import cycle SHALL be an error that names the packages of the cycle.

#### Scenario: Component from another package
- **WHEN** one run generates `app` and `app/widgets`, and a template in `app` uses a component of `app/widgets` that exists only in a `.templ` file
- **THEN** `app/widgets` is generated first and `app` generates without a type error

#### Scenario: Through a package without templates
- **WHEN** a fresh clone has `blog` importing the plain package `lib`, which imports `widgets` that holds only templates, and one run generates the module
- **THEN** `widgets` is generated first, then `lib` is read against it, then `blog`, and the run succeeds

#### Scenario: Cycle
- **WHEN** two directories of one run import each other
- **THEN** the command fails with an error naming both packages and writes nothing for them

### Requirement: Build constraints are honored
A Go file excluded by its build constraints for the current platform SHALL
NOT be read for type-checking.

#### Scenario: File for another platform
- **WHEN** a package holds `win.go` with `//go:build windows` that declares a name also declared in `unix.go`, and the command runs on Linux
- **THEN** generation succeeds without a redeclaration error

### Requirement: Stray generated-looking files are ordinary Go
A file whose name ends in `_templ.go` SHALL be treated as ordinary Go when no
`.templ` file of the same name stands beside it and it does not start with the
generator's header and is not empty. Such a file SHALL be neither rewritten
nor deleted.

#### Scenario: Hand-written file with the suffix
- **WHEN** a package holds `helpers_templ.go` without the header and no `helpers.templ`
- **THEN** the command type-checks it with the package and leaves it unchanged

### Requirement: Markers not rewritten fail at run time
A marker call that `templstack generate` did not rewrite, as in output of plain
`templ generate`, SHALL make the render fail with a message that names
`templstack generate`. It SHALL NOT render a page without its bindings.

#### Scenario: Generated by templ alone
- **WHEN** a page with `@Text(count.Get())` was generated with `templ generate` and is requested
- **THEN** the response has status 500 and the reported error names `templstack generate`

### Requirement: Reactive text only where the browser keeps it
Generation SHALL reject reactive text inside `textarea`, `title`, `script`
or `style`, and as a direct child of `table`, `thead`, `tbody`, `tfoot`,
`tr`, `colgroup` or `select`, with the position of the marker. Reactive text
inside a `td` or other element that allows text SHALL be accepted.

#### Scenario: Inside textarea
- **WHEN** a template writes `<textarea>@Text(s.Get())</textarea>`
- **THEN** generation fails with an error at the marker

#### Scenario: Directly inside a table row
- **WHEN** a template writes `<tr>@Text(n.Get())</tr>`
- **THEN** generation fails with an error at the marker

#### Scenario: Inside a cell
- **WHEN** a template writes `<tr><td>@Text(n.Get())</td></tr>`
- **THEN** generation succeeds

### Requirement: Reserved and dangerous attribute names
Generation SHALL reject, with the template position, an attribute written in
the template whose name starts with `data-ts-`, and a reactive attribute whose
name is `srcdoc`, `to`, `from`, `values` or `by` on any element, starts with
`on`, belongs to the `hx-on` families in any case, or is `class` or `style`.

#### Scenario: Reactive event attribute
- **WHEN** a template writes `<p { Attr("onclick", code.Get())... }>`
- **THEN** generation fails with an error at the marker

#### Scenario: Reserved name
- **WHEN** a template writes `<p data-ts-x="1">`
- **THEN** generation fails with an error at the attribute

#### Scenario: Reactive srcdoc
- **WHEN** a template writes `<iframe { Attr("srcdoc", html.Get())... }>`
- **THEN** generation fails with an error at the marker

#### Scenario: Animation target
- **WHEN** a template writes `<animate { Attr("to", u.Get())... }/>`
- **THEN** generation fails with an error at the marker

#### Scenario: htmx event attribute
- **WHEN** a template writes `<p { Attr("HX-ON::after-request", s.Get())... }>`
- **THEN** generation fails at the marker, saying an event handler is written with package `on`

#### Scenario: Reactive class
- **WHEN** a template writes `<p { Attr("class", c.Get())... }>`
- **THEN** generation fails at the marker, pointing to `Class`

### Requirement: Names built at run time are checked when rendering
The name of a reactive attribute SHALL be checked when it renders, so a name
built at run time is covered too. The render SHALL fail for a name that is
not a valid attribute name, that starts with `on` or `data-ts-`, or that is
`srcdoc`, `to`, `from`, `values` or `by` on any element, since the element is
not known there.

#### Scenario: Name from a variable
- **WHEN** a component renders `Attr(name, v.Get())` with `name` holding `srcdoc`
- **THEN** the render fails and the response has status 500

### Requirement: Floating-point products protected against fusion
The Go that evaluates a reactive expression on the server SHALL compute every
non-constant `float64` product with its own rounding, so the processor cannot
fuse it with an addition. Floating-point code outside reactive expressions
SHALL be left as written.

#### Scenario: Product before a subtraction
- **WHEN** `@Text(a*b - c)` is rendered with `a = 0.1`, `b = 10`, `c = 1` on a processor where Go may fuse multiply and add
- **THEN** the server writes `0`, the same text as the browser computes

### Requirement: Pages are templ components
`ui.Page(render)` SHALL take a function from the request to a
`templ.Component` and return an HTTP handler that creates the render context
for the request, renders the component into a buffer and responds with
`text/html; charset=utf-8` only when the render succeeded.

#### Scenario: Successful page
- **WHEN** a request reaches `ui.Page(func(r *http.Request) templ.Component { return Home() })`
- **THEN** the response has status 200 and the rendered HTML

### Requirement: Status from the render
A page SHALL have status 200, unless the rendered component was wrapped by
`ui.NotFound`, which SHALL give status 404 with the component's HTML, or the
render rendered `ui.Fail(status)`, which SHALL give that status with the
error page and none of the page's HTML.

#### Scenario: Not found
- **WHEN** a page renders `ui.NotFound(Missing())`
- **THEN** the response has status 404 and the HTML of `Missing`

#### Scenario: Fail
- **WHEN** a page renders `ui.Fail(403)`
- **THEN** the response has status 403 and none of the page's HTML

### Requirement: Failed render
When a component returns an error or panics, the response SHALL have status
500 and hold none of the page's HTML. The panic message and the error text
SHALL NOT be sent to the browser.

#### Scenario: Component returns an error
- **WHEN** a component's render returns an error after some HTML was written
- **THEN** the response has status 500 and none of that HTML

### Requirement: Binding attributes do not depend on the bound name
The information that announces a reactive attribute or a handler on an
element SHALL be carried so that the name of the bound attribute neither
changes how templ treats that information nor loses its letter case. The
bound attribute itself SHALL still be written under its own name and treated
by templ as that name.

#### Scenario: SVG attribute with capitals
- **WHEN** `<svg { Attr("viewBox", box.Get())... }>` is rendered and `box` changes
- **THEN** the browser updates the attribute `viewBox`, with its capital letter, and the drawing changes

#### Scenario: Reactive src sanitized by its own name
- **WHEN** `<img { Attr("src", u.Get())... }>` is rendered with `u` holding `javascript:alert(1)`
- **THEN** the server writes `src` through templ's URL sanitizing, the binding still works, and a later safe value is shown

#### Scenario: Two bindings on one element
- **WHEN** one element has a reactive `title`, a reactive `hidden` and a click handler
- **THEN** all three work independently

### Requirement: Every marker carries the render's token
Every render SHALL create one unpredictable token, and the framework's script
element SHALL announce it. Every marker the framework writes SHALL carry it:
reactive text start and end comments, effect comments, shard start and end
comments, binding attributes and the two-way binding attribute.

#### Scenario: One token per render
- **WHEN** the same page is rendered twice
- **THEN** the two responses announce different tokens, and every marker of each response carries that response's token

#### Scenario: Shard response names its token
- **WHEN** a shard is rendered again on request
- **THEN** the response names its token in a response header and every marker of the new content carries that token

### Requirement: The token is never logged
The token SHALL NOT appear in log records or in events the framework emits.

#### Scenario: Failed render logged
- **WHEN** a render fails and the framework logs the failure
- **THEN** the log record does not contain the token of that render

### Requirement: A regenerated package replaces its dependents
When a package is regenerated in a run, every cached package that imports it,
directly or not, SHALL be replaced, so no package is checked against the
generated code of an earlier step.

#### Scenario: Indirect dependent
- **WHEN** `app` imports `lib`, `lib` imports `widgets`, and a run regenerates `widgets` after `app` was checked once
- **THEN** `app` is checked again against the new `widgets`

### Requirement: Vendor directories are left alone
A directory named `vendor` SHALL NOT be walked, rewritten or cleaned of
generated files.

#### Scenario: Vendored template
- **WHEN** `vendor/example.com/x/` holds a `.templ` file and `x_templ.go`
- **THEN** the command neither generates nor deletes anything there

### Requirement: Packages that use cgo
A package that uses cgo SHALL be accepted: it is read and type-checked with
the rest of the module, not rejected.

#### Scenario: cgo package in the module
- **WHEN** a package of the module imports `"C"`
- **THEN** generation of the packages that import it succeeds

### Requirement: Failed packages and their dependents
When a package fails, the packages that import it SHALL NOT be checked, and
each of them SHALL be named once in the report.

#### Scenario: One failure, two dependents
- **WHEN** `widgets` has a type error and `app` and `blog` import it
- **THEN** the report holds the error of `widgets` once and names `app` and `blog` once each as not checked

### Requirement: Interrupted run
A run that receives an interrupt SHALL write nothing more and exit with an
error.

#### Scenario: Interrupt between packages
- **WHEN** the command is interrupted after the first of three packages was written
- **THEN** the other two are not written, and the exit status is not zero

### Requirement: Files are written atomically
Each generated file SHALL be written through a temporary file in its
directory and a rename, so a reader never sees a partly written file.

#### Scenario: Write fails midway
- **WHEN** writing a generated file fails before the rename
- **THEN** the previous file is unchanged and no partial file remains under the final name

### Requirement: Symbolic links
A directory given on the command line as a symbolic link SHALL be followed.
Symbolic links met inside a walk SHALL NOT be followed.

#### Scenario: Linked argument
- **WHEN** `templstack generate ./site` runs and `site` is a symbolic link to a directory with templates
- **THEN** that directory is generated

#### Scenario: Link inside the walk
- **WHEN** a directory inside the walk is a symbolic link to another directory with templates
- **THEN** the linked directory is not walked

### Requirement: Names are constants
The attribute name given to `Attr` or `Attrs` and the event name given to
`on.Event` SHALL be constants of type `string`; anything else SHALL be an
error at the name.

#### Scenario: Attribute name from a variable
- **WHEN** a template writes `Attr(name, v.Get())` with `name` a variable
- **THEN** generation fails at the name, saying it has to be a constant of type string

#### Scenario: Event name from a variable
- **WHEN** a template writes `on.Event(evt, func() {})` with `evt` a variable
- **THEN** generation fails at the name

### Requirement: Stale generated files
A generated file whose template is gone SHALL be removed. A file whose name
ends in `_templ.go` without the generator's header SHALL be kept, unless it is
empty, as a crash leaves one: an empty one without its template SHALL stop no
run and SHALL be removed.

#### Scenario: Template deleted
- **WHEN** `extra.templ` is deleted and the command runs
- **THEN** `extra_templ.go` is removed and a hand-written `keep_templ.go` stays

#### Scenario: Empty file without its template
- **WHEN** an empty `gone_templ.go` stands in the root, a package of components, the links package and a plain package that another imports, and the command runs
- **THEN** the run succeeds, writes what it wrote before and removes each of them (`cmd/templstack` `TestEmptyFilesStopNoRun`)

### Requirement: Exit codes of generate
`templstack generate` SHALL exit 2 for wrong usage, 1 for a missing directory or
any error, and 0 on success, also when it printed warnings.

#### Scenario: Usage
- **WHEN** `templstack generate -unknown` runs
- **THEN** the exit status is 2

#### Scenario: Missing directory
- **WHEN** `templstack generate testdata/none` runs
- **THEN** the exit status is 1

#### Scenario: Warnings only
- **WHEN** generation prints a warning and finds no error
- **THEN** the exit status is 0

### Requirement: Route files of each tree
`templstack generate` SHALL also write the route file of each route tree it
generates.

#### Scenario: Tree with app.templ
- **WHEN** the command runs on a directory holding `app.templ` and pages below it
- **THEN** `routes_templstack.go` is written beside `app.templ`

### Requirement: Template file names the Go tool ignores
A template whose file name starts with `.` or `_` SHALL be an error at
generation, since the Go tool ignores its generated file.

#### Scenario: Underscore template
- **WHEN** a directory holds `_page.templ`
- **THEN** generation fails at the file, saying the Go tool ignores generated files whose names start with `_` or `.`

### Requirement: The script element carries templ's nonce
When the render has a nonce (templ's), the framework's script element SHALL
carry it.

#### Scenario: Page rendered with a nonce
- **WHEN** a page is rendered with a templ nonce in its context
- **THEN** the script element has the same `nonce` attribute

### Requirement: The browser accepts canonical forms only
The browser SHALL accept from the server only canonical forms: integer and
float texts as the server writes them, struct field names by Go's identifier
rule, signal identities and shard instances in the server's forms, and page
patterns without `.` or `..` segments.

#### Scenario: Non-canonical integer
- **WHEN** the server's payload holds the integer text `+5` or `05`
- **THEN** the browser refuses the entry

#### Scenario: Dot segment in a pattern
- **WHEN** the page list holds `/a/../b`
- **THEN** the browser refuses the list

### Requirement: Protocol names pinned for both sides
The header and attribute names of the protocol SHALL be pinned for both sides
in one shared table, read by the tests of the browser and the server.

#### Scenario: Shared table
- **WHEN** a header name differs between browser and server
- **THEN** the shared-table tests of one side fail

### Requirement: Window and document handlers
`on.Window(h)` and `on.Document(h)` SHALL bind the handler `h`, a call of a
handler function of package `on` written inside the wrapper, to the window or
the document of the page, when the wrapper is spread directly on an element
or forwarded to a component.
`on.Window(on.Event(name, fn))` and `on.Document(on.Event(name, fn))` SHALL
bind a custom event by its name. A wrapper whose argument is not such a call
SHALL be an error that shows the form to write.

#### Scenario: Key on the window
- **WHEN** a template writes `<div { on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... }></div>` and the visitor presses `Escape` with the focus anywhere on the page
- **THEN** `last` holds `Escape`

#### Scenario: Document event
- **WHEN** a template writes `<p { on.Document(on.VisibilityChange(func() { hidden.Set(hidden.Get() + 1) }))... }></p>` and the page is hidden
- **THEN** the handler runs once

#### Scenario: Custom event on the window
- **WHEN** a template writes `{ on.Window(on.Event("app:refresh", func() { ... }))... }` and a script dispatches `app:refresh` on the window
- **THEN** the handler runs

#### Scenario: Wrapper around a variable
- **WHEN** a template writes `{ on.Window(h)... }` where `h` holds a handler
- **THEN** generation fails at the argument, showing `on.Window(on.KeyDown(func(e Event) { ... }))`

### Requirement: Window and document events stay at their target
A function of a window or document event SHALL be an error outside a wrapper,
with a message that shows the wrapper to write, and inside the wrapper of the
other target, naming the right one.

#### Scenario: Window event on an element
- **WHEN** a template writes `<p { on.PopState(func() { ... })... }></p>`
- **THEN** generation fails, showing `{ on.Window(on.PopState(func() { ... }))... }`

#### Scenario: Document event on the window
- **WHEN** a template writes `{ on.Window(on.VisibilityChange(func() { ... }))... }`
- **THEN** generation fails, naming `on.Document`

### Requirement: Element events inside a wrapper
An element event SHALL be allowed inside both wrappers unless it is known
not to reach the wrapper's target: `resize`, `blur`, `focus`, `load` and
`error` reach the window only, `selectionchange` the document only, and the
media events, `invalid`, `toggle`, `beforetoggle`, `cancel`, `close` and
`cuechange` neither.

#### Scenario: Resize on the document
- **WHEN** a template writes `{ on.Document(on.Resize(func() { ... }))... }`
- **THEN** generation fails, naming `on.Window`

#### Scenario: Element event that never reaches the window
- **WHEN** a template writes `{ on.Window(on.Play(func() { ... }))... }`
- **THEN** generation fails, saying `play` fires only on elements

#### Scenario: Bubbling element event
- **WHEN** a template writes `{ on.Document(on.Click(func() { ... }))... }`
- **THEN** generation succeeds and the handler runs for a click anywhere in the document

### Requirement: Events without a handler form
`beforeunload`, `DOMContentLoaded` and `readystatechange` SHALL have no
function in package `on` and SHALL be refused through `on.Event`, inside or
outside a wrapper, with a message that says why: a `beforeunload` handler
must act synchronously on the event object, and the other two fire while the
document loads, before handlers are bound, and never after navigation in
place.

#### Scenario: beforeunload
- **WHEN** a template writes `{ on.Window(on.Event("beforeunload", func() { ... }))... }`
- **THEN** generation fails, saying a `beforeunload` handler must act synchronously on the event

#### Scenario: DOMContentLoaded
- **WHEN** a template writes `{ on.Document(on.Event("DOMContentLoaded", func() { ... }))... }`
- **THEN** generation fails, saying the event fires before handlers are bound

### Requirement: Handler options
A handler function of package `on` SHALL take options after its function:
`on.Prevent`, `on.Stop`, `on.Once`, `on.Self`, `on.Capture`, `on.Passive`,
`on.Outside`, `on.NotEditable`, `on.Debounce(d)`, `on.Throttle(d)` and
`on.Keys(keys...)`, of type `on.Option`, each written in the call with
constant arguments; anything else SHALL be an error at generation. A
handler without options SHALL generate the same code as before.

#### Scenario: Shortcut
- **WHEN** a template writes `<input { on.KeyDown(func() { save.Call(text.Get()) }, on.Keys("ctrl", "s"), on.Prevent)... }/>`
- **THEN** generation succeeds and the marker's event field is `keydown/prevent,keys:ctrl+s`

#### Scenario: Option held in a variable
- **WHEN** a template writes `{{ o := on.Prevent }}` and `{ on.Click(func() { ... }, o)... }`
- **THEN** generation fails at `o`, saying an option is written in the handler's call as a constant option of package `on`

#### Scenario: Duration that is not a constant
- **WHEN** a template writes `on.Debounce(wait)` with `wait` a variable
- **THEN** generation fails, saying the duration has to be a constant

#### Scenario: Window shortcut that leaves typing alone
- **WHEN** a template writes `{ on.Window(on.KeyDown(func() { ... }, on.Keys("space"), on.Prevent, on.NotEditable))... }`
- **THEN** generation succeeds and the marker's event field is `keydown/prevent,keys:space,notEditable`

### Requirement: Handler option values are checked
The generator SHALL refuse a duration that is not a whole number of
milliseconds from 1 ms to one hour, a key outside the key table, a key
combination without exactly one key that is not a modifier or with a name
twice, and an option given twice.

#### Scenario: Unknown key
- **WHEN** a template writes `on.Keys("return")`
- **THEN** generation fails, listing the key names

#### Scenario: Fraction of a millisecond
- **WHEN** a template writes `on.Throttle(1500 * time.Microsecond)`
- **THEN** generation fails, saying a duration is a whole number of milliseconds

### Requirement: Handler option combinations
The generator SHALL refuse `on.Passive` with `on.Prevent`, `on.Debounce` with
`on.Throttle`, `on.Outside` with `on.Prevent`, `on.Stop`, `on.Self` or
`on.Capture`, `on.Self` and `on.Outside` inside `on.Window` or
`on.Document`, `on.Keys` on an event other than `keydown`, `keyup` and
`keypress`, each with a message that says why. With `on.Capture` or
`on.Outside` the wrappers SHALL accept element events that do not bubble,
which reach the window and the document in the capture phase.

#### Scenario: Outside on the window
- **WHEN** a template writes `{ on.Window(on.Click(func() { ... }, on.Outside))... }`
- **THEN** generation fails, saying a window handler has no element to be outside of

#### Scenario: Passive and prevent
- **WHEN** a template writes `on.Wheel(func() { ... }, on.Passive, on.Prevent)`
- **THEN** generation fails, saying a passive listener cannot prevent the default action

#### Scenario: Focus of descendants on the document
- **WHEN** a template writes `{ on.Document(on.Focus(func() { ... }, on.Capture))... }`
- **THEN** generation succeeds; without `on.Capture` it fails, naming `on.Window`

#### Scenario: Keys on a click
- **WHEN** a template writes `on.Click(func() { ... }, on.Keys("enter"))`
- **THEN** generation fails, saying keys filter keyboard events

### Requirement: Binding options
`Bind` SHALL take the options `Lazy` and `Debounce(d)` of type `BindOption`
of package `rx`, at most one of them. On a `<select>` and on a `<details>`
the generator SHALL refuse them. `ref.BindRef` SHALL take the same options
and fail the render for an invalid duration or two options.

Generation SHALL fail at the call of `Bind`, `BindAt` or `BindField`, as
`rx.NAME: ` and the server's words, for options written there that the server
refuses at every render: more than one (`a binding takes one option, Lazy or
Debounce`); any on a signal or a field known to be a bool (`a checkbox or
details element writes its signal at once; Lazy and Debounce apply to text and
number fields`); and a single `Debounce` of a constant below 1ms, above an hour
or of no whole number of milliseconds, or `BindOption{}` (`binding options
"..." are not lazy or debounce:MS`). A single variable or function result, and
a slice `opts...`, which the generated code passes on, SHALL be accepted: the
server judges them.

#### Scenario: Debounced search field
- **WHEN** a template writes `<input type="search" { Bind(q, Debounce(300*time.Millisecond))... }/>`
- **THEN** generation succeeds and the marker reads `[SIGNAL] debounce:300`

#### Scenario: Options on a select
- **WHEN** a template writes `<select { Bind(size, Lazy)... }>`
- **THEN** generation fails, saying a select writes its signal on each choice

#### Scenario: Options on a details
- **WHEN** a template writes `<details { Bind(more, Lazy)... }>`
- **THEN** generation fails, saying a details element writes its signal on each toggle

#### Scenario: Options the server would refuse
- **WHEN** a template writes `Bind(s, Lazy, Lazy)`, `BindField(f, field, Lazy, own)`, `BindAt(rows, 1, "Done", Lazy)`, `Bind(on, own)` with `on` a bool, `Bind(s, Debounce(2*time.Hour))` or `Bind(s, BindOption{})`
- **THEN** generation fails at the call with the server's words (`internal/templgen` `TestBindingOptionsRefused`)

#### Scenario: Options left to the server
- **WHEN** a template writes `Bind(s, own)`, `Bind(s, pick())`, `Bind(s, Debounce(wait))`, `Bind(s, all...)` or `BindField(f, field, own)`
- **THEN** generation succeeds, the slice passed on as `all...` (`TestBindingOptionsRefused`)

### Requirement: Triggers
Package `on` SHALL have seven triggers spread like handlers:
`on.Visible(func(), options...)`, `on.SizeChange(func(w, h int), options...)`,
`on.Interval(d, func())`, `on.Leave(func(), options...)`,
`on.Mount(func(), options...)`,
`on.Flash(func(on.FlashMessage), options...)` and
`on.Failure(func(on.RequestFailure), options...)`. A trigger SHALL
be spread directly on an element or forwarded to a component, and SHALL be
refused inside `on.Window` and `on.Document`.

#### Scenario: Visible
- **WHEN** a template writes `<div { on.Visible(func() { more.Call() }, on.Once)... }></div>`
- **THEN** generation succeeds and the marker reads `t visible/once`

#### Scenario: Leave
- **WHEN** a template writes `<form { on.Leave(func() { save.Call(draft.Get()) })... }>`
- **THEN** generation succeeds and the marker reads `t leave`

#### Scenario: Mount
- **WHEN** a template writes `<h2 { heading.Attr()... } { on.Mount(func() { heading.Focus() })... }>`
- **THEN** generation succeeds and the marker reads `t mount`

#### Scenario: Flash and failure
- **WHEN** a template writes `<ol { on.Flash(func(f on.FlashMessage) { last.Set(f.Text) })... } { on.Failure(func(f on.RequestFailure) { code.Set(f.Status) })... }>`
- **THEN** generation succeeds and the markers read `t flash` and `t failure`

#### Scenario: Trigger inside a wrapper
- **WHEN** a template writes `{ on.Window(on.Visible(func() { ... }))... }` or `{ on.Document(on.Mount(func() { ... }))... }`
- **THEN** generation fails, saying a trigger is spread on its element

#### Scenario: Flash inside the document wrapper
- **WHEN** a template writes `{ on.Document(on.Flash(func(f on.FlashMessage) { ... }))... }`
- **THEN** generation fails, saying `on.Flash` needs no wrapper and showing `{ on.Flash(...)... }` on the element

### Requirement: Trigger options and intervals are checked
The generator SHALL accept `on.Once` on `on.Visible`, `on.Debounce` and
`on.Throttle` on `on.SizeChange`, `on.BeforeFetch` on `on.Leave`, and no
option on `on.Interval`, `on.Mount`, `on.Flash` and `on.Failure`. The
interval SHALL be a constant whole number of milliseconds from 100 ms to one
hour. A leave, mount, flash or failure handler takes no event, so a function
with an `rx.Event` parameter, and with it `e.PreventDefault()`, SHALL fail
the type check.

#### Scenario: Interval too short
- **WHEN** a template writes `on.Interval(10*time.Millisecond, func() { ... })`
- **THEN** generation fails, giving the minimum of 100ms

#### Scenario: Option a trigger does not take
- **WHEN** a template writes `on.Visible(func() { ... }, on.Prevent)`
- **THEN** generation fails, naming the options `on.Visible` takes

#### Scenario: Option on a leave handler
- **WHEN** a template writes `on.Leave(func() { ... }, on.Debounce(time.Second))`
- **THEN** generation fails at the option, saying `on.Leave` takes the option `on.BeforeFetch` only

#### Scenario: Option on a mount handler
- **WHEN** a template writes `on.Mount(func() { ... }, on.Once)`
- **THEN** generation fails at the option, saying `on.Mount` takes no options and runs once when its element is first bound

#### Scenario: Event parameter on a leave handler
- **WHEN** a template writes `on.Leave(func(e rx.Event) { e.PreventDefault() })`
- **THEN** generation fails with the type error of the argument

#### Scenario: Event parameter on a mount handler
- **WHEN** a template writes `on.Mount(func(e rx.Event) { e.PreventDefault() })`
- **THEN** generation fails with the type error of the argument

#### Scenario: Option on a flash handler
- **WHEN** a template writes `on.Flash(func(f on.FlashMessage) { ... }, on.Once)`
- **THEN** generation fails at the option, saying `on.Flash` takes no options

#### Scenario: Event parameter on a failure handler
- **WHEN** a template writes `on.Failure(func(e rx.Event) { ... })`
- **THEN** generation fails with the type error of the argument

### Requirement: Ref checks at generation
The generator SHALL refuse two `Attr()` spreads of one ref in a template
(also in the two branches of an `if`, and also when one of them is forwarded
to a component), an `Attr()` of a ref that is neither spread directly on an
element nor forwarded to a component, and an `Attr()` inside a loop that does
not declare the ref.

#### Scenario: Two elements
- **WHEN** a template writes `<input { r.Attr()... }/>` and `<p { r.Attr()... }></p>` with one ref `r`
- **THEN** generation fails at the second, saying a ref names one element

#### Scenario: Ref declared outside a loop
- **WHEN** a template writes `{{ row := Ref(ctx) }}` and spreads `row.Attr()` inside `for _, it := range items`
- **THEN** generation fails at the spread, saying to declare the ref inside the loop

#### Scenario: Ref declared inside a loop
- **WHEN** the ref is declared inside the loop and the page is rendered with two items
- **THEN** each item's element has a ref of its own

### Requirement: Debug list component
`@debug.Signals()` of package `github.com/yspoof/templstack/rx/debug` SHALL
render `<pre class="templstack-debug" data-ts-debug="TOKEN signals"></pre>` when the
application runs in development mode (`TEMPLSTACK_DEV=1`) and SHALL render
nothing otherwise.

#### Scenario: Production
- **WHEN** a page with `@debug.Signals()` is rendered without `TEMPLSTACK_DEV=1`
- **THEN** its HTML holds no trace of the component

### Requirement: Leave guard attribute
`{ ConfirmLeave(condition, message)... }` spread directly on an element SHALL
render a binding marker that guards the page while the element's part of the
page is live and the condition, a `bool` that may read state, is true.
`message`, a `string` that reads no state, SHALL be rendered once with the
marker. The marker SHALL carry the render's token and the kind `g`, pinned
with the other kinds in the shared table; a marker without the token SHALL
guard nothing.

#### Scenario: Guarded form
- **WHEN** a template renders `<form { ConfirmLeave(dirty.Get(), "Discard?")... }>` with `dirty` false
- **THEN** the form carries a marker of kind `g` with the token and the message, and the page is not guarded until `dirty` becomes true

#### Scenario: Forged marker
- **WHEN** content placed as data carries a `g` marker without the page's token
- **THEN** the page is not guarded by it

### Requirement: Leave guard checked by the generator
The generator SHALL refuse `ConfirmLeave` anywhere but as a direct spread on
an element, a condition that is not a `bool`, and a message that reads state,
each with a message that names the rule.

#### Scenario: Message that reads state
- **WHEN** a template writes `{ ConfirmLeave(dirty.Get(), name.Get())... }` with `name` a signal
- **THEN** generation fails with `the message of ConfirmLeave is rendered once on the server; it cannot read state`

#### Scenario: Held in a variable
- **WHEN** a template assigns `ConfirmLeave(...)` to a variable and spreads it
- **THEN** generation fails with `ConfirmLeave can only be spread directly into an element, as <form { ConfirmLeave(...)... }>`

### Requirement: Handlers that prevent conditionally
A handler that calls `PreventDefault` on its `Event` SHALL be generated as
`ActiveHandlerRef`, whose marker adds the option `active` to the handler's
options; a handler that does not SHALL be generated as before. The
generator SHALL refuse `on.Prevent`, `on.Passive`, `on.Outside`,
`on.Debounce` and `on.Throttle` beside the call, each with a message that
says why; the server and the runtime SHALL refuse `active` with the same
options in a marker.

#### Scenario: Marker of a picker
- **WHEN** a template writes `<input { on.KeyDown(func(e Event) { if open.Get() { e.PreventDefault() } })... }/>`
- **THEN** the input's handler marker has the field `keydown/active`

#### Scenario: Prevent beside the call
- **WHEN** a template writes `on.KeyDown(func(e Event) { e.PreventDefault() }, on.Prevent)`
- **THEN** generation fails, saying `on.Prevent` prevents every event already

#### Scenario: Debounce beside the call
- **WHEN** a template writes `on.Input(func(e Event) { e.PreventDefault() }, on.Debounce(time.Second))`
- **THEN** generation fails, saying the delayed handler would run after the event was handled

### Requirement: Shared handler functions
A template component SHALL accept a shared function: a local variable set
to a function literal, as `{{ f := func() { ... } }}` or
`{{ var f = func() { ... } }}`, one name and one literal. Each handler of the
same component, also in a children block, MAY give it as its function or
call it in its body. The function SHALL run in the browser with the effects
its body has in Go, at each use.

#### Scenario: A button and Enter in a field
- **WHEN** a template declares `{{ choose := func() { chosen.Set(typed.Get()); typed.Set("") } }}`, writes `<input { Bind(typed)... } { on.KeyDown(choose, on.Keys("enter"), on.Prevent)... }/>` and `<button { on.Click(choose)... }>`, and the visitor types `a` and presses Enter, then types `b` and clicks the button
- **THEN** `chosen` holds `a` after Enter and `b` after the click, the field is empty after each, and the form around the field does not submit

#### Scenario: Called from a handler with its own logic
- **WHEN** a handler writes `func(e Event) { if e.Key() == "Enter" { e.PreventDefault(); choose() } }`
- **THEN** Enter runs `choose` and prevents the default action, and any other key does neither

#### Scenario: Parameters and a result
- **WHEN** a template declares `{{ add := func(n int) int { total.Set(total.Get() + n); return total.Get() } }}` and a handler runs `last.Set(add(5))` with `total` holding `1`
- **THEN** `total` and `last` hold `6`

#### Scenario: One shared function calling another
- **WHEN** `choose` calls `clear`, a shared function declared before it, and a button runs `choose`
- **THEN** the click has the effects of both, in Go's order

#### Scenario: Handler in a children block
- **WHEN** a template declares `{{ choose := func() { ... } }}` and writes `@Card() { <button { on.Click(choose)... }>ok</button> }`
- **THEN** generation succeeds and the button's generated entry defines `choose` and calls it

#### Scenario: Triggers and leave handlers
- **WHEN** a template writes `{ on.Visible(markSeen)... }` and `{ on.Leave(func() { markSeen() })... }` with `markSeen` a shared function
- **THEN** generation succeeds, the trigger's generated entry equals the entry of the literal of `markSeen` written in place, and the leave handler's entry defines `markSeen` and calls it

### Requirement: Shared functions in loops
A shared function declared inside a loop of a template SHALL be one
function per pass, holding the values of that pass. A handler in the same
pass SHALL run that pass's function.

#### Scenario: One function per row
- **WHEN** a template writes `for _, row := range rows { {{ pick := func() { chosen.Set(row.ID) } }} <button { on.Click(pick)... }>pick</button> }` with rows of IDs `1` and `2`
- **THEN** a click on the second button sets `chosen` to `2`

### Requirement: A shared function gets its value once
A handler SHALL refuse a function variable that is not set once to a
function literal of its component: a parameter, a call result, a package
variable, two names in one declaration, or a variable that is assigned
again, redeclared, assigned by a `range` or whose address is taken anywhere
in the component. The error SHALL stand at the handler's use and name the
variable; for an assignment it SHALL also give its position.

#### Scenario: Function passed to a component
- **WHEN** a component takes `fn func()` and writes `{ on.Click(fn)... }`
- **THEN** generation fails at `fn`, naming it and saying a handler shares only a function variable set once to a function literal of its component

#### Scenario: Assigned again
- **WHEN** a template declares `{{ choose := func() { ... } }}`, later writes `{{ choose = func() { ... } }}`, and a handler uses `choose`
- **THEN** generation fails at the handler's use of `choose`, naming the position of the assignment

#### Scenario: Redeclared
- **WHEN** a template declares `choose` and later writes `{{ choose, n := func() {}, 1 }}` in the same block
- **THEN** generation fails at the handler's use of `choose`, naming the position of the redeclaration

#### Scenario: Assigned by range
- **WHEN** a template writes `for _, choose = range fns { ... }` after declaring `choose`
- **THEN** generation fails at the handler's use of `choose`

#### Scenario: Assigned inside a closure
- **WHEN** a template writes `{{ swap := func() { choose = other } }}` after declaring `choose`
- **THEN** generation fails at the handler's use of `choose`

#### Scenario: Value from a call
- **WHEN** a template writes `{{ choose := makeChooser(chosen) }}` and `{ on.Click(choose)... }`
- **THEN** generation fails at `choose`, naming it

### Requirement: Shared functions only in handlers
A shared function SHALL be used only by a handler of package `on`, a trigger,
a leave handler or an `Effect` function. `Text`, `Attr`, `Derived`, `Class`,
`Style` or an `Effect`'s watched value that uses one SHALL fail generation,
saying only handlers may use it and pointing to package functions. Text
`{ f() }` that calls one whose body reads state SHALL be rendered once,
with a warning that says so.

#### Scenario: Shared function in reactive text
- **WHEN** a template declares `{{ label := func() string { return name.Get() } }}` and writes `<p>{ Text(label()) }</p>`
- **THEN** generation fails at `label`, saying only handlers may use it and pointing to package functions

#### Scenario: Shared function as a derived value
- **WHEN** a template writes `{{ d := Derived(ctx, label) }}` with `label` a shared function
- **THEN** generation fails at `label`, saying only handlers may use it

#### Scenario: Plain text calling a shared function
- **WHEN** a template writes `<p>{ label() }</p>` with `label` reading `name.Get()`
- **THEN** generation warns at the text that it reads state but is rendered once, naming `label`, and the server renders it once

#### Scenario: Plain text reading state itself
- **WHEN** a template writes `<p>{ name.Get() + label() }</p>`
- **THEN** generation fails at the text, as for any reactive text that cannot be translated

#### Scenario: Shared function in an effect function
- **WHEN** a template writes `Effect(count.Get(), func(n int) { report() })` with `report` a shared function that sets a signal
- **THEN** generation succeeds and the effect function's generated entry defines `report` and calls it

### Requirement: Captures of a shared function at the handler
The values a shared function captures SHALL be read where the handler is
written, as for a literal written in place. Generation SHALL fail when one
of the names the function reads names another variable there, with a
message naming the function and the variable. A local of the handler with
the same name SHALL NOT count.

#### Scenario: Name declared again before the handler
- **WHEN** `choose` reads the signal `chosen`, and an `if` block between the declaration of `choose` and a handler declares its own `chosen` before the handler uses `choose`
- **THEN** generation fails at the handler's use, naming `choose` and `chosen`

#### Scenario: Local of the handler with the same name
- **WHEN** a template writes `on.Click(func() { chosen := 1; _ = chosen; choose() })` with `choose` reading the signal `chosen`
- **THEN** generation succeeds and the handler's generated form passes the signal `chosen` as a capture

#### Scenario: Variable assigned in a loop
- **WHEN** a template declares `{{ n := 0 }}` and `{{ show := func() { last.Set(n) } }}`, then in `for i := range 3` writes `{{ n = i }}` and `<button { on.Click(show)... }>`
- **THEN** the generated form of each button passes the value `n` has at that button, `0`, `1` and `2`, as `on.Click(func() { last.Set(n) })` would

### Requirement: Shared functions keep generated output unchanged
Generation of a template whose handlers use no shared function SHALL
produce output byte-identical to the output before shared functions were
supported.

#### Scenario: Existing templates
- **WHEN** every example and every generator golden is generated again
- **THEN** each generated file is byte-identical to the one committed before

### Requirement: Framework event names through on.Event
`on.Event` with a name starting with `templstack:` in any case SHALL bind it
as before, with a warning: outside `on.Document`, that the runtime's events
fire on the document only and never reach it; for `templstack:flash` and
`templstack:error`, that the detail does not reach the handler, naming
`on.Flash` or `on.Failure`; for a name the runtime never dispatches, listing
its events. The output SHALL be the same as without the warning.

#### Scenario: Flash through on.Event
- **WHEN** a template writes `{ on.Document(on.Event("templstack:flash", func(e Event) { ... }))... }`
- **THEN** generation succeeds with a warning naming `on.Flash`, and the output equals that of the same template generated before this change

#### Scenario: Misspelled framework event
- **WHEN** a template writes `{ on.Document(on.Event("templstack:flsh", func() { ... }))... }`
- **THEN** generation succeeds with a warning that the runtime dispatches no `templstack:flsh`, listing `templstack:navigate`, `templstack:leave`, `templstack:shard`, `templstack:error` and `templstack:flash`

#### Scenario: Navigate through on.Event
- **WHEN** a template writes `{ on.Document(on.Event("templstack:navigate", func() { ... }))... }`
- **THEN** generation succeeds without a warning

#### Scenario: Framework event on an element
- **WHEN** a template writes `<div { on.Event("templstack:navigate", func() { ... })... }>` or the same inside `on.Window`
- **THEN** generation succeeds with a warning that the event fires on the document only, showing `on.Document(on.Event(...))`

### Requirement: ElementByID checks at generation
The generator SHALL accept `ElementByID(id)` only with a constant string id
of at least one character and no space, only as the receiver of a method
call written at once, `ElementByID("loadButton").Focus()`, and only in a
handler or an effect function, a shared handler function included. The id is
template text compiled into the page's JavaScript, never a visitor's value.
Each other use SHALL fail generation with its message.

#### Scenario: Id from a variable
- **WHEN** a handler calls `ElementByID(name).Focus()` with `name` a variable
- **THEN** generation fails with "the id of rx.ElementByID must be a constant string, as rx.ElementByID("loadButton")"

#### Scenario: Empty id or an id with a space
- **WHEN** a handler calls `ElementByID("").Focus()` or `ElementByID("load button").Focus()`
- **THEN** generation fails with `rx.ElementByID(""): an id has at least one character and no spaces`, the id quoted as written

#### Scenario: Result kept in a variable
- **WHEN** a handler writes `b := ElementByID("loadButton"); b.Focus()`
- **THEN** generation fails with "using rx.ElementByID except to call a method of its result, as rx.ElementByID("loadButton").Focus()"

#### Scenario: Outside a handler
- **WHEN** a template's Go code or a reactive value calls `ElementByID("loadButton").Focus()`
- **THEN** generation fails with "acting on an element outside a handler"

#### Scenario: Attr
- **WHEN** a template spreads `ElementByID("loadButton").Attr()`
- **THEN** generation fails with `an element found by its id has no Attr; write id="loadButton" on the element`

### Requirement: Attributes forwarded to a component
A handler of package `on` (wrapped or not), a trigger and a ref's `Attr()`
SHALL be accepted, besides a direct spread, as a direct argument of a
component call, and of a `Join` that is itself a direct argument of a
component call or a direct spread. Anywhere else they SHALL stay an error
that also names this place. The handler SHALL be translated at the caller,
with the caller's signals as captures, into the marker of a direct spread.

#### Scenario: Handler passed to a component
- **WHEN** a template writes `@Button(on.Click(func() { count.Set(count.Get() + 1) }), "Add")` and `Button` writes `<button class="btn" { attrs... }>`
- **THEN** generation succeeds, and the button's marker equals the marker of `<button { on.Click(func() { count.Set(count.Get() + 1) })... }>` written at the call

#### Scenario: Ref and trigger joined
- **WHEN** a template writes `@Dialog(Join(dlg.Attr(), on.Close(func() { open.Set(false) })))`
- **THEN** generation succeeds, and the dialog element carries the ref and the close handler

#### Scenario: Component of another package
- **WHEN** the component is declared in another package than its caller
- **THEN** generation succeeds and the page renders the caller's marker on the component's element

#### Scenario: Component passing the value on
- **WHEN** a component writes `@Inner(attrs)` with its own parameter `attrs`
- **THEN** generation succeeds and `Inner`'s element carries the caller's markers

#### Scenario: Handler kept in a variable
- **WHEN** a template writes `{{ h := on.Click(func() {}) }}` and `@Button(h)`
- **THEN** generation fails at the call of `on.Click`, saying a handler is a spread on an element or passed to a component as an argument

#### Scenario: Join outside a component call
- **WHEN** a template writes `{{ a := Join(on.Click(func() {})) }}`
- **THEN** generation fails at the call of `on.Click`

#### Scenario: Signal of another render
- **WHEN** a caller forwards a handler whose function captures a signal created by another render
- **THEN** the render fails as it does for a direct spread, and a caller and component of one page render pass

### Requirement: Forms that stay on their element
A form's attributes, `ConfirmLeave`, `Keep`, `Class` and `Style` SHALL stay
refused as arguments of a component call and of `Join`, with their existing
messages. `Bind`, `BindGroup`, `BindAt` and `BindField` SHALL be refused
there, saying their form depends on the element. A component SHALL take
forwarded attributes as a `templ.Attributer` parameter spread with
`{ attrs... }`; passing it on, `@Inner(attrs)`, needs no check.

#### Scenario: Binding passed to a component
- **WHEN** a template writes `@Field(Bind(name))` or `@Field(Join(BindGroup(name, "a")))`
- **THEN** generation fails at the binding, saying it cannot be passed to a component

#### Scenario: Class passed to a component
- **WHEN** a template writes `@Button(Class("btn", "busy", busy.Get()))`
- **THEN** generation fails with the existing message of `Class`

### Requirement: Joined attribute lists
`Join(parts ...templ.Attributer) templ.Attributer` of package `rx` SHALL
return the attributes of every part in order. A nil part SHALL add nothing.
Two element references among the parts SHALL fail the render, naming both.

#### Scenario: Order of the parts
- **WHEN** `Join(a, b)` is spread on an element
- **THEN** the attributes of `a` stand before those of `b`

#### Scenario: Nil part
- **WHEN** `Join(nil, on.Click(fn))` is rendered
- **THEN** the element carries the click marker alone

#### Scenario: Two references
- **WHEN** `Join(own.Attr(), attrs)` is rendered and `attrs` holds another ref's `Attr()`
- **THEN** the render fails, naming both refs

### Requirement: Warning for a ref beside a forwarded value
The generator SHALL warn on an element that spreads a ref's `Attr()` next to
a spread that is no marker call, saying a ref in that value would be dropped
and naming `{ Join(own.Attr(), attrs)... }`.

#### Scenario: Own ref beside attrs
- **WHEN** a component writes `<dialog { own.Attr()... } { attrs... }>`
- **THEN** generation succeeds with a warning at `own.Attr()` that names `Join`

#### Scenario: Joined or alone
- **WHEN** a component writes `<dialog { Join(own.Attr(), attrs)... }>`, or an element spreads only one of the two, or the ref beside a handler
- **THEN** generation succeeds without that warning

### Requirement: Forwarded markers on the component's element
A forwarded marker SHALL behave as the same marker spread directly on that
element. When the caller and the component handle one event on one element,
both handlers SHALL run, in the order their spreads stand on the element. A
ref whose methods the element lacks SHALL do nothing, logged once in
development mode, as for a direct spread. A component that never spreads its
parameter SHALL render, and the forwarded handler SHALL not exist in the page.

#### Scenario: Caller and component handle one event
- **WHEN** a component writes `<button { attrs... } { on.Click(fn)... }>` and the caller forwards `on.Click(g)`
- **THEN** a click runs `g`, then `fn`

#### Scenario: Parameter never spread
- **WHEN** a component ignores its `templ.Attributer` parameter
- **THEN** the page renders and has no marker of the forwarded handler

#### Scenario: Caller's ref opens the component's dialog
- **WHEN** a caller forwards `dlg.Attr()` and `on.Close(func() { open.Set(false) })` to a `Dialog` component and a handler of the caller calls `dlg.ShowModal()`
- **THEN** the component's dialog opens, and closing it sets `open` to false

### Requirement: Forwarded marker built at the spread
A forwarded handler or trigger SHALL encode its captures, and record them in
the page's signal table, only when its spread is rendered; the check of its
captures, a signal of another render among them, SHALL stay where the caller
writes it. A signal outside every shard that only markers never spread
capture SHALL not reach the page; a signal made inside a shard reaches it in
any case.

#### Scenario: Signals of a handler never spread
- **WHEN** a caller forwards `on.Click(func() { note.Set("read") })` to a component that writes `if show { <button { attrs... }> }`, no other marker captures `note`, and the page renders with `show` false
- **THEN** the page's signal table has no entry for `note`; with `show` true it has one

### Requirement: Leave option BeforeFetch
Package `on` SHALL have the option `on.BeforeFetch`, which makes a
navigation in place wait for that leave handler before it fetches the
destination. The marker of an `on.Leave` with it SHALL read
`t leave/beforeFetch`. The generator SHALL refuse it on any other trigger
and on every event handler, and SHALL refuse it written twice.

#### Scenario: Leave before the fetch
- **WHEN** a template writes `<form { on.Leave(func() { save.Call(draft.Get()) }, on.BeforeFetch)... }>`
- **THEN** generation succeeds and the marker reads `t leave/beforeFetch`

#### Scenario: On an event handler
- **WHEN** a template writes `on.Click(func() { ... }, on.BeforeFetch)`
- **THEN** generation fails at the option, saying `on.BeforeFetch` is an option of `on.Leave` only

#### Scenario: On another trigger
- **WHEN** a template writes `on.Mount(func() { ... }, on.BeforeFetch)`
- **THEN** generation fails at the option, saying `on.Mount` takes no options

#### Scenario: Twice
- **WHEN** a template writes `on.Leave(func() { ... }, on.BeforeFetch, on.BeforeFetch)`
- **THEN** generation fails, saying `on.BeforeFetch` is given twice

### Requirement: Warning for per-row state written after a wait
Generation SHALL warn, and not fail, when a handler sets a signal declared
inside a `for` of the template on a path after the handler waited for a
procedure call, a stream, `ui.CopyText` or a resource read. A wait in a
branch that returns, in another branch of the same `if` or `switch`, or in
a nested function literal SHALL not count, nor a `for` that is a block,
whose rows keep their state by key.

#### Scenario: Set after a call
- **WHEN** a row's handler declared in the loop runs `shown.Set(pick.Call(id))` with `shown` a `State` of the row
- **THEN** generation warns that the write may land on another row and names `BindAt` and a shard refresh

#### Scenario: Set after a resource read
- **WHEN** a row's handler runs `shown.Set(price.Get(ctx, id))` with `shown` a `State` of the row and `price` a resource
- **THEN** generation warns that the write may land on another row

#### Scenario: Row of a block
- **WHEN** the loop reads state, so the browser renders it, and a keyed row's handler runs `shown.Set(name.Call(id))`
- **THEN** there is no warning

#### Scenario: Set before the call
- **WHEN** the handler runs `shown.Set(id)` before `pick.Call(id)`
- **THEN** there is no warning

#### Scenario: Signal of the page
- **WHEN** the signal set after the call is declared outside the loop
- **THEN** there is no warning

#### Scenario: Wait in a branch that returns
- **WHEN** the handler runs `if id < 0 { pick.Call(id); return }; shown.Set("x")`
- **THEN** there is no warning

### Requirement: BindGroup owns the value and checked attributes
`templstack generate` SHALL refuse a `value` or `checked` attribute on an
element with `BindGroup`, which writes both, with an error naming the
attribute to remove.

#### Scenario: A value beside BindGroup
- **WHEN** a template writes `<input type="radio" value="m" { BindGroup(size, "m")... }/>`
- **THEN** generation fails with "the element takes its value from BindGroup: remove the value attribute"

#### Scenario: A checked beside BindGroup
- **WHEN** a template writes `<input type="radio" checked { BindGroup(size, "m")... }/>`
- **THEN** generation fails with "the element takes its checked from BindGroup: remove the checked attribute"

### Requirement: Warning for a read of live state
`templstack generate` SHALL warn once per state and line at a read of live
state the browser does not follow, in a component that is not a page, an
error page or a shard.

#### Scenario: Component argument
- **WHEN** a layout passes `pos.Get()` of a live state to a component
- **THEN** the generator warns at that read

#### Scenario: Followed read
- **WHEN** the live state is read in a reactive text, a binding, a block or passed as the signal
- **THEN** the generator does not warn

#### Scenario: Page
- **WHEN** a page reads its live state in Go
- **THEN** the generator does not warn

#### Scenario: A component of the same file takes it
- **WHEN** a layout passes its live state to a component of the same file that reads its parameter in Go
- **THEN** the generator warns at that read

### Requirement: -json belongs to -explain=all
`templstack generate -json`, alone or with `-explain` or with `-mark`, SHALL be
wrong usage: the usage line (`usage: templstack generate [-explain |
-explain=all [-json] | -mark] [directory...]`) on standard error, exit status 2,
nothing on standard output, and nothing generated, so a script that reads the
JSON never gets an empty answer with exit status 0.

#### Scenario: -json without -explain=all
- **WHEN** `templstack generate -json`, `generate -explain -json` or `generate -mark -json` runs over a route tree
- **THEN** the exit status is 2, standard output is empty, the usage line is printed, and no file is generated (`cmd/templstack` `TestJSONUsage`)

### Requirement: A linked app.templ is an error
An `app.templ` that is a symbolic link SHALL be an error naming it, with exit
status 1, for `generate`, `generate DIRECTORY`, `-explain` and `-mark`, since
the command reads no template through a link and its directory would otherwise
be the root of a route tree that gets no handler and no check of the universal
rule. The message SHALL be `app.templ is a symbolic link, and links are not
read: its route tree would get no handler`.

#### Scenario: A link to a template
- **WHEN** `app.templ` links to a template and `posts/index.templ` holds a page that breaks the universal rule
- **THEN** each of the four commands prints the message, standard output is empty and the exit status is 1 (`cmd/templstack` `TestLinkedRootFileRefused`)

### Requirement: Control characters are printed as text
`templstack generate`, `templstack daisyui` and the generation of `templstack
dev` SHALL write every control character of what they print from the tree (a
file's or directory's name, the reason after `//templstack:server`, a pattern
of `.gitignore`, a compiler's message) except the line feed and the tab as
`\u00XX`, and every byte that is not UTF-8 as `\xXX`; a name inside a message
SHALL have the line feed and the tab written so too. `-json` SHALL carry the
reason as it is, escaped by JSON.

#### Scenario: A reason with escape sequences
- **WHEN** a page is marked `//templstack:server ok \x1b[2J\x1b]0;owned\x07 gone \u009b1m\x7f` and `-explain` or `-explain=all` runs
- **THEN** standard output holds `SSR: //templstack:server ok \u001b[2J\u001b]0;owned\u0007 gone \u009b1m\u007f` and no control character (`cmd/templstack` `TestReasonControlCharactersAsText`)

#### Scenario: The reason in JSON
- **WHEN** `-explain=all -json` runs over the same page
- **THEN** the page's `reason` is the text as written and the output holds no control character (`cmd/templstack` `TestReasonControlCharactersAsText`)

#### Scenario: A file name
- **WHEN** a template is named `out\x1b[31m\nfake.templ:1:1: fine/x.templ` and another `bad\x1b[2J\xff.templ`
- **THEN** standard error holds `bad\u001b[2J\xff.templ:1:1: the name of a template may use letters, digits, '-', '_', '.' and '~': rename it` and `out\u001b[31m\u000afake.templ:1:1: fine/x.templ:4:7: undefined: missing`, and nothing else (`cmd/templstack` `TestNameControlCharactersAsText`)

#### Scenario: The characters kept
- **WHEN** text with U+FFFD, the line feed and the tab is printed
- **THEN** U+FFFD is kept, the line feed and the tab are kept where the caller keeps them, and `\x00 \x1b \x7f U+0085 U+009b` are written as `\u0000` and the like (`cmd/templstack` `TestVisible`)

### Requirement: Only a regular file is read at a generated file's name
The write phase and the generator SHALL read only a regular file, also through
a link, at the name of a generated file (`name_templ.go`,
`routes_templstack.go`). A named pipe or a device there SHALL NOT be read, since
the read might never end: the write phase SHALL replace it with the generated
file as it replaces a link, and the removal of stale files SHALL leave it.

#### Scenario: Write phase
- **WHEN** a named pipe stands at the name of a file to write and another at the name of a generated file to remove
- **THEN** the call returns within seconds, the first is replaced by a regular file with the new content, and the second is left a pipe (`cmd/templstack` `TestWritePhaseReadsNoPipe`)

#### Scenario: Generation over a pipe
- **WHEN** `templstack generate` runs over a tree where a named pipe stands at `posts/post_templ.go`
- **THEN** it ends with exit status 0 and the file is a regular file holding the generated function (`cmd/templstack` `TestGeneratedNameTakenByPipe`)

### Requirement: A marker's option is one item
An option of a handler marker or of a trigger marker SHALL be one item of the
marker's comma-separated list: an option whose text holds a comma
(`keys:a,notEditable` that `on.Keys` keeps when its names are no keys,
`prevent,stop`, `debounce:5,keys:a`) SHALL be an error of `HandlerOptionsText`
and of `TriggerField`, so the second item is never an option the checks skip. A
trigger's name SHALL name a trigger: a name that is no trigger's, or one that
carries its options (`visible/once`), SHALL be an error; so SHALL an option text
with a comma beside an empty item (`debounce:5,`, `beforeFetch,`, `,once`).

#### Scenario: Options with a comma
- **WHEN** `HandlerOptionsText("e", ...)` is given `keys:a,notEditable`, `keys:ctrl+s,notEditable`, `prevent,stop` or `debounce:5,keys:a`, and `TriggerField` is given `size` with `debounce:5,`, `leave` with `beforeFetch,`, `visible` with `,once`, or the name `visible/once`
- **THEN** each is an error (`internal/render` `TestOneOptionIsOneItem`)

### Requirement: Go package patterns name their directory
An argument of `templstack generate` that is `...` or ends in `/...` SHALL name
its directory, which stands for it and everything below it as a directory
alone does: `./...` and `...` SHALL be `.`, `dir/...` SHALL be `dir`, also with
`-explain`, `-explain=all` and `-mark`. `...` anywhere else in an argument SHALL
be wrong usage: exit status 2, a message that says what is accepted, nothing
generated. Arguments that overlap SHALL generate each package once.

#### Scenario: The whole module
- **WHEN** `templstack generate ./...` or `templstack generate ...` runs
- **THEN** it generates the same files, with the same messages and exit status, as `templstack generate .` and as no argument (`cmd/templstack` `TestGoPatternsAreTheirDirectory`, `TestGoPatternsWithFlags`)

#### Scenario: A directory and below
- **WHEN** `templstack generate internal/web/...` runs
- **THEN** it does what `templstack generate internal/web` does (`cmd/templstack` `TestGoPatternsAreTheirDirectory`)

#### Scenario: Overlapping arguments
- **WHEN** the arguments are `. a`, or `./... a/...`, and a template of `a` has an error
- **THEN** the error is reported once, as with `.` alone (`cmd/templstack` `TestOverlappingArgumentsGenerateOnce`)

#### Scenario: Another pattern
- **WHEN** an argument is `a...`, `a/.../b` or `.../a`
- **THEN** the exit status is 2, standard error names the argument, `dir/...` and the usage, and no file changes (`cmd/templstack` `TestOtherPatternsRefused`)

### Requirement: A component's signature change generates in one run
A component whose signature changes with its callers, in its own package and in
another, a parameter type renamed and a component removed with its call, SHALL
generate in one run from the templates, whatever the generated files on disk
still declare: every package is checked with the Go generated in memory, and a
package generated earlier in the run is what later ones import. A second run
SHALL change nothing. A call in hand-written Go that the change breaks SHALL
stay an error at its own line, and nothing is written for the package that
holds it.

#### Scenario: Signatures change with their callers
- **WHEN** a tree with a page that calls a component of its package and three of package `kit` has generated files on disk, then `kit`'s `Badge` takes a second parameter, `Tag`'s parameter type is renamed, `Gone` is removed with its call and the page's package's `Card` takes a second parameter, and `generate` runs twice
- **THEN** the first run succeeds with `kit/badge_templ.go` declaring `func Badge(label string, n int)`, and the second changes no file (`cmd/templstack` `TestSignatureChangeGeneratesInOneRun`)

#### Scenario: Hand-written Go broken by the change
- **WHEN** hand-written Go in the page's package calls `kit.Badge("c")` and `Badge` then takes a second parameter
- **THEN** `generate` exits 1 with `a/use.go:5:26: not enough arguments in call to kit.Badge` and the have and want lists, package `kit` is written and the page's package is not (`cmd/templstack` `TestSignatureChangeBreaksHandWrittenGo`)

### Requirement: An ARIA state written without a value is warned
An attribute whose name starts with `aria-`, in any letter case, written
`aria-NAME?={ ... }` SHALL be a warning at the position of its name, also
inside a conditional attribute: `aria-NAME?={ ... } writes aria-NAME with no
value, which assistive technology reads as false: write aria-NAME={
strconv.FormatBool(...) }`. One written bare SHALL be a warning at its name
too: `aria-NAME is written with no value, which assistive technology reads as
false: write aria-NAME="true"`. A `templ.Attributes` literal written in the
template, in a spread or as an argument of a component call, whose key is an
`aria-*` name and whose value is `true`, `false` or an expression that is a bool by its operator (`!`, a comparison, `&&` or `||`, also parenthesised) SHALL be a warning at the key: for `true`, `"aria-NAME":
true writes aria-NAME with no value, which assistive technology reads as
false: write "aria-NAME": "true"`; for `false`, `"aria-NAME": false writes no
aria-NAME, which assistive technology reads as unset: write "aria-NAME":
"false"`; for the expression `X`, `"aria-NAME": X writes aria-NAME with no
value when it holds and no aria-NAME when it does not, which assistive
technology reads as false: write "aria-NAME": strconv.FormatBool(X)`.
Generation SHALL still succeed. An `aria-*` attribute written with a value,
and a boolean HTML attribute written with `?=` or bare, SHALL NOT be warned.
A `templ.Attributes` the template does not build in place (a variable, a
function's result), a literal's value that is a string, a variable or a call,
a key that is not an `aria-*` constant and a computed key SHALL NOT be read. A string concatenation, a call and a variable as the value SHALL NOT warn, whatever their type, which is unknown before the Go is checked. The literal SHALL be read wherever it is written in the Go of the spread or the call: as the argument of a component, in a field of a struct, in an element of a slice, as the value of a key of another attributes literal, each key at its own position; a `map[string]any` converted to `templ.Attributes` SHALL NOT be read.
#### Scenario: Attributes written with ?=
- **WHEN** a template writes `<p aria-busy?={ true }>`, or `<p aria-current?={ true } aria-hidden?={ false }>`, or `<p ARIA-Disabled?={ true }>`, or `aria-expanded?={ true }` inside an `if` of the opening tag
- **THEN** generation succeeds with one warning per attribute at its name, as `page.templ:8:5: aria-busy?={ ... } writes aria-busy with no value, which assistive technology reads as false: write aria-busy={ strconv.FormatBool(...) }`, the second of two at its own column (`internal/templgen` `TestAriaStateWithoutValue`)

#### Scenario: A value, and a boolean attribute
- **WHEN** a template writes `aria-busy={ strconv.FormatBool(true) }`, `aria-current="page"`, `hidden?={ true }` and `disabled?={ false }`
- **THEN** generation gives no warning (`TestAriaStateWithoutValue`)

#### Scenario: In a page's view
- **WHEN** a page writes `<b aria-busy?={ results.Pending() }>` beside bindings of `aria-current` and `aria-busy` with a value
- **THEN** generation succeeds with the warning at the `?=` attribute alone, and the other attributes are bindings (`internal/templgen` `TestAriaStates`)

#### Scenario: Written bare
- **WHEN** a template writes `<p aria-hidden>`, `<p ARIA-Hidden>`, `<p aria-label="x" aria-busy>`, or `aria-expanded` bare inside an `if` of the opening tag
- **THEN** generation succeeds with one warning per attribute at its name, as `page.templ:8:5: aria-hidden is written with no value, which assistive technology reads as false: write aria-hidden="true"`, the second of two at its own column, and the case of the name as written (`internal/templgen` `TestAriaStateBare`)

#### Scenario: Another attribute bare
- **WHEN** a template writes `<p hidden data-x>`
- **THEN** generation gives no warning (`TestAriaStateBare`)

#### Scenario: A literal spread or passed to a component
- **WHEN** a template writes `<p { templ.Attributes{"aria-busy": true}... }>`, the same with `false`, with `busy == true` or `!busy`, with the key `"ARIA-Busy"`, as the second key of the literal, as the argument `@Card(templ.Attributes{"aria-busy": true})`, or inside an `if`
- **THEN** generation succeeds with one warning at the key, as `page.templ:8:24: "aria-busy": true writes aria-busy with no value, which assistive technology reads as false: write "aria-busy": "true"`, `"aria-busy": false writes no aria-busy, which assistive technology reads as unset: write "aria-busy": "false"` and `"aria-busy": busy == true writes aria-busy with no value when it holds and no aria-busy when it does not, which assistive technology reads as false: write "aria-busy": strconv.FormatBool(busy == true)` (`internal/templgen` `TestAriaStateLiteral`)

#### Scenario: A literal of other names and values
- **WHEN** a literal has the key `"data-busy"` with `true`, or `"aria-busy"` with the string `"true"`
- **THEN** generation gives no warning (`TestAriaStateLiteral`)

#### Scenario: Known limit: other ways to write a state without a value
- **WHEN** a template spreads a variable `attrs...` or a call `built()...`, or writes `templ.Attributes{"aria-busy": busy}` or `{"aria-busy": built()}` (a variable, a call), `{"aria-busy": "true"}`, `{"data-busy": true, "hidden": true}`, `{key: true}` (a computed key), `data-x hidden` bare, or `aria-label="x" aria-busy=""`
- **THEN** generation succeeds with no warning: the warnings read the template as written, before the types of its Go are known. This limit is pinned, not promised: a test fails the day a warning lifts it (`internal/templgen` `TestAriaStateKnownLimits`)

#### Scenario: The value is read by what is written
- **WHEN** a literal's `aria-busy` value is `a && b`, `a || b`, `(len(name) > 1)` or `!f()`
- **THEN** each warns at the key as a value that is a bool by its operator, the message naming the expression without its parentheses; `name + "x"`, `f()`, `g()` and a variable `a` do not (`internal/templgen` `TestAriaStateLiteralValues`)

#### Scenario: Where the literal is written
- **WHEN** the literal is the argument `@Card(templ.Attributes{...})`, a field `@Wrap(Props{Attrs: templ.Attributes{...}})`, the second element of `[]templ.Attributes{...}`, the value of a key of another attributes literal, or has two `aria-busy` keys at two levels
- **THEN** each key whose value is a bool by its operator warns at its own position, and a variable value does not (`TestAriaStateLiteralValues`)

#### Scenario: A map converted to attributes
- **WHEN** a template writes `@Card(templ.Attributes(map[string]any{"aria-busy": true}))`
- **THEN** generation gives no warning (`TestAriaStateLiteralValues`)

### Requirement: Clashing names of one registry are a generation error
Two declarations of the module whose constant names clash in one registry of
`ui` SHALL be a generation error at the later declaration, naming the earlier
one's kind and its place (file, line and column under the module root): `KIND
"NAME" has the name of the KIND at FILE:LINE:COL: REGISTRY names are unique
in a program, which panics at start otherwise; rename one`. Procedures, streams
and resources SHALL share one registry; shards, forms and events SHALL have one
each, so a shard with the name of a procedure is no clash. The generator SHALL
read package variables and the top-level statements of `func init` that call a
constructor of `ui` with a constant name, in the package it generates and in
the packages of its module that package imports, directly or not. A name
computed at run time SHALL stay with the panic at start, as SHALL a declaration
inside a function other than `init`, inside a function literal or inside a
nested statement of `init`, and a clash between packages that only a package
the generator does not generate imports together. A clash between two imported
packages SHALL be reported once for each generated package that imports both.

#### Scenario: One package
- **WHEN** a package declares `ui.NewProc1("room.offer", ...)` and later `ui.NewResource0("room.offer", ...)`
- **THEN** generation fails at the name of the resource with `resource "room.offer" has the name of the procedure at internal/templgen/testdata/registryclash/data.go:11:25: procedure, stream and resource names are unique in a program, which panics at start otherwise; rename one` (`internal/templgen` `TestRegistryClash`)

#### Scenario: Two packages
- **WHEN** a package and its imported package `kit` both declare the shard `room.cards`, one in `func init`, and the event `room:ping`
- **THEN** generation fails at each in `kit`, naming the declaration of the importing package: `shard "room.cards" has the name of the shard at ...` and `event "room:ping" has the name of the event at ...` (`TestRegistryClash`)

#### Scenario: Another registry, and a computed name
- **WHEN** the same package declares the shard `room.offer`, and a procedure whose name is a function's result
- **THEN** neither is an error (`TestRegistryClash`)

#### Scenario: Known limit: declarations the generator does not read
- **WHEN** a package declares one procedure name at its top level and again inside a function other than `init`, inside a function literal called in a declaration, and inside a nested statement of `init`
- **THEN** generation reports none of them; the program panics at start (`internal/templgen` `TestRegistryClashLimits`, `testdata/registryscope/fn`)

#### Scenario: Known limit: two packages only `main` joins
- **WHEN** two packages declare one name and only a package `main`, which has no templates, imports both
- **THEN** generating either reports nothing, nor does generating `main` (nothing of it is generated), whether one generator generates the two in turn or each has its own (`internal/templgen` `TestRegistryClashLimits`, `testdata/registryscope/{left,right,main}`)

#### Scenario: Two imported packages clash
- **WHEN** two packages declare the procedure name `scope.kit`, and two generated packages each import both
- **THEN** each generated package reports the clash once, at the later declaration (`k2.go:6:23`), naming the earlier (`k1/k1.go:6:23`): the two messages are the same, one for each importing package, which a build of both lists twice (`internal/templgen` `TestRegistryClashBetweenImports`)

### Requirement: A declaration from state that the browser does not follow is warned
A `{{ x := … }}` outside every block, in a page or a component, whose
expression reads state, directly (`count.Get()`, `res.Get(ctx)`,
`save.Pending()`), through a call (`twice(count.Get())`, `If(open.Get(), …)`)
or through another such local, and which a block or a reactive binding that
the browser renders again reads, SHALL be a generation warning at the name
declared: `x is declared from READ, which is state: where the browser renders
x again it keeps the first render's value and does not follow READ; read READ
where x is used, or declare x inside the block that uses it`, READ being the
first read of state in the declaration; a `Peek` is no read of state, its author
saying it is not to be followed. Generation SHALL still succeed. A
value read in a block counts only when the block builds in the browser: a
block that stops renders on the server alone, which warns of it, and holds
nothing stale. The warning SHALL NOT be made for a value that is read only in
markup rendered once, in a handler or in a block marked
`//templstack:static`; that is never read; that is a signal or a derived
value, which follow; whose only reads are the initial value of a signal, also
as the argument of a component of the module that only seeds a signal with
that parameter, directly or through components it passes it to, in the page's
package or in another package of the module, at any depth and across two
packages; or that is
declared inside the block that reads it, which renders it again, also in the
body of a component the block calls.
The warning SHALL be made whatever the order of the state read and of plain
identifiers in the expression (`count.Get() + k`, `k + count.Get()`,
`sum(count.Get(), k, 1)`, `(count.Get()) + k`, `-count.Get() + k`), once for
each declaration, at the declaration, however many places read it, naming the
state read at the head of a chain of values (`a := count.Get()`, `b := a + 1`,
`c := fmt.Sprint(b)`); a value of the chain that is only read to declare the
next SHALL NOT warn. A local given to a component of another module, to a
method component or to a component written by hand in Go, with no `.templ`
source, SHALL stop the block that calls it, which the generator cannot read:
only the warning of the stop is made for that block, none for the local. A
local given to a component with a variadic parameter SHALL warn as one given
to a component that shows it: the body of a variadic component is not read as
a seed. A local given to a component that passes it on to a second that shows
it SHALL warn, at depth two as at depth one, also when both are of another
package.

In a function whose markup the browser never renders the warning SHALL NOT be
made, and in a component, a layout or a `csr=false` page that other markup
places its text SHALL go on with `; nothing to do where every page that shows
it is marked csr=false (the browser renders nothing again there)`, as
"A value read once is not warned where the browser renders nothing" says.

#### Scenario: Values that stay as they were
- **WHEN** a page declares `n := count.Get()`, `label := If(open.Get(), …)`, `doubled := twice(count.Get())`, `b := a + 1` from `a := count.Get()`, `text := q.Get()`, `total := posts.Get(ctx)` and `busy := save.Pending()`, and reads them in an `if`, in a `for` and in a binding
- **THEN** generation succeeds with one warning at each name read there, as `app.templ:16:5: n is declared from count.Get(), which is state: where the browser renders n again it keeps the first render's value and does not follow count.Get(); read count.Get() where n is used, or declare n inside the block that uses it`, `a` having none, `b` naming `count.Get()` (`internal/templgen` `TestStaleDeclarations`, `testdata/staledecl/app.templ`)

#### Scenario: A peeked value
- **WHEN** a page declares `peeked := count.Peek()` and reads it in an `if` the browser renders again
- **THEN** no warning is made for it (`internal/templgen` `TestStaleDeclarations`, `testdata/staledecl/peek.templ`: `Peeked`, no line in `staledecl.golden`)

#### Scenario: A value given to a component in a block
- **WHEN** a block calls `@Total(given)`, `Total` showing its parameter
- **THEN** the warning is made for `given` (`TestStaleDeclarations`)

#### Scenario: A component's own declaration
- **WHEN** a component declares `n := count.Get()` from a signal it is given and reads `n` in an `if` of its own
- **THEN** it warns like a page, at its declaration (`TestStaleDeclarations`, `Part`)

#### Scenario: Read where nothing renders again
- **WHEN** values declared from state are read only in markup rendered once, given to a component there, kept by `//templstack:static`, read in a handler, never used, or only the initial value of a signal
- **THEN** generation gives no warning (`TestStaleDeclarations`, `quiet.templ`)

#### Scenario: State itself, and a value declared in the block
- **WHEN** a local is `count` itself, a `Derived(...)` value, a slice that holds signals, or is declared inside the block that reads it
- **THEN** no warning is made (`TestStaleDeclarations`, `quiet.templ`)

#### Scenario: A value declared in a block follows
- **WHEN** a block over a signal declares values from it, directly or in the body of a component it calls, and the signal changes, reaches 0 and changes again
- **THEN** the browser's markup equals the server's after each step (coherence cases `BlockLocals` and `BlockLocalsCalled`, `TestBlocksCoherence`)

#### Scenario: A component that only seeds a signal
- **WHEN** a block calls a component of the module, of its package or another, that only seeds a signal with the parameter, directly or through another component, with a value declared from state
- **THEN** no warning is made for it; the one that also shows the parameter warns (`TestStaleDeclarations`, `seeds.templ`, `kit`)

#### Scenario: A component that declares from the state it is given
- **WHEN** a block calls `@Badge(count)`, `Badge` declaring `n := count.Get()` in its own body
- **THEN** no warning is made: the block renders that body again (`TestStaleDeclarations`, `seeds.templ`)

#### Scenario: A block that stops
- **WHEN** a value declared from state is read in a block that writes a `<script>` element, or renders a component value made outside it
- **THEN** only the warning that the block is rendered once on the server is made, none for the value (`TestStaleDeclarations`, `stopped.templ`, `values.templ`)

#### Scenario: The argument of a read the browser follows
- **WHEN** a page declares `p := Viewer.Get(ctx, id)` and the browser follows a read of a resource with `p`
- **THEN** the warning `p is declared from Viewer.Get(ctx, id), which is state: …` is made at the declaration (`internal/templgen` `TestComponentReads`)

#### Scenario: Plain values around the read
- **WHEN** a page declares `first := count.Get() + k`, `last := k + count.Get()`, `args := sum(count.Get(), k, 1)`, `paren := (count.Get()) + k` and `unary := -count.Get() + k` with `k := 2`, and reads each in a block
- **THEN** each of the five warns once, at its declaration, naming `count.Get()` (`internal/templgen` `TestStaleDeclarations`, `testdata/staledecl/order.templ` and `staledecl.golden`)

#### Scenario: One warning for many reads
- **WHEN** `n := count.Get()` is read in two blocks and a binding
- **THEN** one warning is made, at the declaration `page.templ:17:5`, not where `n` is read (`internal/templgen` `TestStaleDeclarationReads`, `testdata/staleuses`)

#### Scenario: A chain of values
- **WHEN** `a := count.Get()`, `b := a + 1` and `c := fmt.Sprint(b)` are declared, and only `c` is read in a block
- **THEN** one warning is made, for `c`, naming `count.Get()`; if `a` and `b` are read in a block and `c` is not, `a` and `b` warn and `c` does not (`TestStaleDeclarationReads`)

#### Scenario: A component of another module or a method
- **WHEN** blocks call `widgets.Seed(far)` of another module, a method component of a type of that module and a method component of a type of the page's module, each with a value declared from state, and another block calls `Seed(own)` of the module, which seeds a signal with its parameter
- **THEN** the three blocks stop, each with the warning that it is rendered once on the server and none for the value; `Seed(own)` builds and warns of nothing; a value read in a block that builds still warns (`internal/templgen` `TestStaleDeclarationsUnreadableCallees`, `testdata/staledeclmod`)

#### Scenario: A seed relayed inside another package
- **WHEN** a block gives a value declared from state to a component of another package of the module that passes it on to a component of its own package that only seeds a signal with it, to one three components away from the seed, and to one that passes it on to a component of a third package that seeds
- **THEN** no warning is made for any of the three values (`internal/templgen` `TestStaleDeclarationsNestedInOtherPackage`, `testdata/staledeclnested`: `Nested`, `Deep`, `Across`)

#### Scenario: A relay that shows the value
- **WHEN** a block gives a value declared from state to a component of another package that passes it on to a component that shows it
- **THEN** the warning is made for the value, at its declaration (`TestStaleDeclarationsNestedInOtherPackage`: `Shown`, `nested.templ:60:5`, and no other warning)

#### Scenario: A package the loader checked for the source
- **WHEN** the source of an imported package is checked again and its syntax calls a function of its own package
- **THEN** the package that check made has the directory of the imported one, `Source` of it gives what `Source` gave for the imported one, and after the package is provided again it has no directory (`internal/gosrc` `TestSourceOwnPackage`)

#### Scenario: A variadic parameter, a component in Go and a relay
- **WHEN** blocks give a value declared from state to `kit.Tags(names ...int)`, to `hand.Hand`, written by hand in Go in a package of the module with no `.templ` source, and to `kit.Relay`, which passes it on to `kit.Show`, which shows it
- **THEN** the first and the third warn at the declaration, and the block of `hand.Hand` stops, rendered once on the server, with that warning alone and none for the value (`internal/templgen` `TestStaleDeclarationsCallees`, `testdata/staledeclcallees/callees.golden`)

#### Scenario: A page's warning and a component's
- **WHEN** a page with the runtime, and a component of its package that no markup places, each declare `n := count.Get()` and read it in a block
- **THEN** the page's warning at `app.templ:16:5` ends with `inside the block that uses it`, and the component's at `app.templ:45:5` goes on with `; nothing to do where every page that shows it is marked csr=false (the browser renders nothing again there)` (`internal/templgen` `TestStaleDeclarations`, `testdata/staledecl/staledecl.golden`)

#### Scenario: A declaration where the browser renders nothing
- **WHEN** a `csr=false` page, or an unexported component that only such pages place, declares `failed := form.Error("")` and reads it in an `if`
- **THEN** no warning is made for `failed` (`internal/templgen` `TestReadOnceOnPages`, `TestReadOnceInComponents`)

### Requirement: OptionValue is a name of the dot import
`OptionValue` of package `rx` SHALL be exported and SHALL join the names the
dot import brings into a file, so a package that imports `rx` with a dot and
declares its own `OptionValue` fails generation as it does for any other name
of `rx`.

#### Scenario: Name collision on OptionValue
- **WHEN** a package that imports `. "github.com/yspoof/templstack/rx"` declares `func OptionValue() {}`
- **THEN** generation fails naming the declaration, `already declared through dot-import of package rx` (`internal/templgen` `TestErrors` case `collisionnames`; `rx` `TestExportedNames`)

### Requirement: A value read once is not warned where the browser renders nothing
The browser renders nothing of a `csr=false` page again. Generation SHALL NOT
make the three warnings of a value read once (a form's state given to a
component, capability `forms`; a resource read given to a component, capability
`resources`; a declaration from state that the browser does not follow) in the
functions of a package whose markup the browser never renders: a page marked
`csr=false`, and an unexported function that is no page, layout or error page
and that such a page places, directly or through others of these, where every
use of that page or function in the package is a call in one of these functions
(a component placing itself, or a cycle of components, included when a
`csr=false` page places it). The calls of the generated route handler, which
renders a page as itself, are no uses; a hand-written file of the same name is
Go as any other. A component that no `csr=false` page of the package places, in
a cycle of components that place only each other too, one used as a value, a
method component and what it places, a shard's function, what a shard's literal
calls, a component that a layout or an error page also places, a layout, an
error page and every exported function that is no page SHALL keep the warnings.
A generic component is one function whatever its type arguments. Only the uses
in the package are seen: a `csr=false` page that another package places, or
mounts with `ui.Page`, on a page with the runtime is not detected, and gets
none of them.

Where one of the three warnings is made in a component, a layout or a
`csr=false` page that other markup places, its text SHALL end with `; nothing
to do where every page that shows it is marked csr=false (WHY)`, WHY being
`no form is submitted in place there` for a form's state and `the browser
renders nothing again there` for the two others. In a page not marked
`csr=false` and in an error page the text SHALL have no such clause.

#### Scenario: A csr=false page
- **WHEN** a page marked `csr=false`, placed by no other markup, gives `form.Error("")` and `posts.Get(ctx, 1)` to a component and reads in an `if` a value declared from `form.Error("")`
- **THEN** generation gives no warning; the same page without the mark gets the three, without the clause (`internal/templgen` `TestReadOnceOnPages`)

#### Scenario: A csr=false page that another page places
- **WHEN** a page with the runtime places that `csr=false` page, or the same markup is a layout
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceOnPages`)

#### Scenario: An error page
- **WHEN** the same markup is in an error page, or in an unexported error page that only a `csr=false` page places
- **THEN** the three warnings are made without the clause (`TestReadOnceOnPages`, `TestReadOnceInComponents`)

#### Scenario: An unexported component of a csr=false page
- **WHEN** the markup is an unexported component that a `csr=false` page places, directly, through another unexported component, with the component also placing itself, or in a cycle with another
- **THEN** generation gives no warning (`TestReadOnceInComponents`)

#### Scenario: A component that may be shown with the runtime
- **WHEN** the unexported component is also placed by a page with the runtime or by an exported component, is placed nowhere, is also used as a value, or the component is exported
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceInComponents`)

#### Scenario: Components that only place each other
- **WHEN** no page places the unexported component that holds the markup, and it places only itself, or it and another place only each other, beside a `csr=false` page
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceInComponents`)

#### Scenario: A method component
- **WHEN** the markup is a method component, or an unexported component that a `csr=false` page places and a method component places too
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A generic component
- **WHEN** a `csr=false` page places a generic unexported component with an `int` and with a `string`, or with an `int` while a page with the runtime places it with a `string`
- **THEN** the first gets no warning and the second the three, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A shard's component
- **WHEN** an unexported component that a `csr=false` page places is also the function of a `ui.NewShard0`, or is called in the function literal given to one
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A component shared with a layout or an error page
- **WHEN** an unexported component that a `csr=false` page places is also placed by a layout or by an error page
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceSharedComponents`)

#### Scenario: A hand-written file named as the routes file
- **WHEN** a package that is no root of a route tree holds a hand-written `routes_templstack.go`, without the generator's header, with a function that calls an unexported component that a `csr=false` page places
- **THEN** the generator reads the file as any Go file: the three warnings are made, each ending with its clause (`TestReadOnceHandWrittenRouteFile`)

#### Scenario: The route handler
- **WHEN** a route tree has an unexported `csr=false` page, which the generated route handler calls, placing an unexported component that gives `form.Error("Name")` to another
- **THEN** `templstack generate` prints nothing; without the mark it prints the warning (`cmd/templstack` `TestNoReadOnceWarningWithoutRuntime`)

### Requirement: Dependencies are type-checked once per process
When the generator has type-checked, for what it exports, a package of the
standard library or of the module cache, it SHALL NOT check that package
again in a later load of the same process that has the same build context
(operating system, architecture, compiler, install suffix, build, tool and
release tags, cgo, the Go tree and its version) and whose resolution of the
package's imports gives the same packages. The process keeps one result for a
package and build context: a load whose resolution gives other packages
checks it anew and MAY replace that result. A package of the main module or of
any other directory outside the Go tree's sources and the module cache, one
given through an overlay, and one of whose files an include filter leaves one
out SHALL be checked anew by each load, and so SHALL every package that imports
such a one. A package that failed to check SHALL NOT be kept. A package one of
whose files could not be read SHALL NOT be kept for later loads. An import that
failed SHALL be tried once in a load, however many packages import it. With a
Go tree that has no `VERSION` file nothing is reused. A process that has kept a
package, such as a long-running `templstack dev`, does not see a file of it
edited in place inside the module cache or the Go tree until it ends, while it
does see a dependency upgraded to another version, which has another directory.
What the generator writes SHALL be the same with and without the reuse.

#### Scenario: A second load of the same dependencies
- **WHEN** one load imports packages of the standard library and of the module cache, and a later one, of another directory, imports only packages the first one checked
- **THEN** the later load checks none of them again, and in each result every package has one copy of each type, with positions in its source files

#### Scenario: A package of the main module changes on disk
- **WHEN** a package of the main module is changed on disk between two loads that import it
- **THEN** the second load checks it again and sees the change

#### Scenario: Files provided for a package of the main module
- **WHEN** one load is given other files for an imported package of the main module
- **THEN** that load sees those files, and a load without them sees the files on disk

#### Scenario: A standard library package changed for one load
- **WHEN** an include filter leaves out a file of `errors`, or files are provided for it, in one load that imports `errors` and `io`
- **THEN** that load sees the change and checks `io`, which imports `errors`, again, and other loads see the unchanged `errors`, whether they ran before it or run after it

#### Scenario: Another build context
- **WHEN** a load for Windows follows, on another system, a load for that system that imports `path/filepath`
- **THEN** `filepath.Separator` is the Windows one in the second load

#### Scenario: A dependency that does not check
- **WHEN** the files provided for `errors` do not type-check, and a package imports `io`, which imports `errors`
- **THEN** each load given those files reports the error, and a later load without them succeeds

#### Scenario: A file that cannot be read for a moment
- **WHEN** a file of a standard library package cannot be read during a first load, as a link that leads nowhere or for lack of permission, and can be read again for a second and a third load
- **THEN** the second load checks the package again and sees the file's declarations, and the third reuses it

#### Scenario: An import that fails in one load
- **WHEN** files provided for `errors` do not type-check, and one load imports `bufio`, several of whose dependencies import `errors`
- **THEN** the load reports the error without looking up any import's directory a second time, and the same loader's next load, with the ordinary files, succeeds

#### Scenario: Loads at the same time
- **WHEN** several loads that need the same dependencies run at once
- **THEN** each dependency is checked once

### Requirement: A marker's arguments are written in its call
A marker of package `rx` or `on` (also inside `on.Window`) and a declaration
with `Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage`,
`Memory`, `Broadcast` or `Leader`, anywhere in a `.templ` file, its Go functions included, and a
`State` or `LiveState` in a template's body, at any depth, SHALL have its
arguments written in the call: the generator reads them by their place. One
fed there by the results of one call, as `Derived(pair(ctx))` or
`State(pair(ctx))`, SHALL be an error of generation at its place: `NAME takes
its arguments written in the call, where templstack generate reads them: not
from one call that returns them all, as EXPR`. The generator SHALL NOT fail on
it. The calls of a `.go` file, a `State` or `LiveState` in a Go function of a
`.templ` file, and `If` SHALL be no error.

#### Scenario: A marker fed by one call
- **WHEN** a template, a page or not, writes `Derived`, `Attr`, `Attrs`, `Effect`, `Class`, `Style`, `ConfirmLeave`, `Keep`, `Bind`, `BindGroup`, `BindAt`, `BindField`, `on.Click`, `on.Interval`, `on.Visible`, `on.Window(on.KeyDown(...))`, `Query`, `QueryFlag`, `Snapshot`, `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast` or `Leader` with the results of one call, also inside a block
- **THEN** generation fails with `NAME takes its arguments written in the call` (`internal/templgen` `TestArgumentsFromOneCall`)

#### Scenario: State fed by one call
- **WHEN** a template writes `State(pair(ctx))` or `LiveState(pair(ctx))`, in its body or inside a block
- **THEN** generation fails at the call (`internal/templgen` `TestArgumentsFromOneCall`, `TestBlockResultsAsArguments`, `TestSeedOfQueryFromOneCall`)

#### Scenario: If fed by one call
- **WHEN** a block writes `If(chosen())`
- **THEN** generation succeeds (`TestArgumentsFromOneCall`: `If`)

#### Scenario: Outside a template's body
- **WHEN** a Go function of a `.templ` file, or of a `.go` file, holds `State`, `LiveState` or a marker or declaration fed by one call
- **THEN** generation fails only for a marker or a declaration of URL state, a snapshot or a storage signal in the `.templ` file (`internal/templgen` `TestArgumentsFromOneCall`)

### Requirement: What the generator does with a mark it reads
The generator SHALL take a line comment as `//templstack:page` or
`//templstack:server` when the word stands directly after the colon and ends at
white space: a template so marked is a page, and a page marked
`//templstack:server`, with or without a reason, has no view in the generated
code, which is public. A longer word SHALL be no mark. A comment that misspells
a mark is judged by the rule of its spelling (capability `routing`, "A mark
that would mark nothing is an error").

#### Scenario: A page mark
- **WHEN** a template is marked `//templstack:page`, also with a space or a tab and `root` after it, or `//templstack:pagex`
- **THEN** the first ones are pages, whose read of live state is not warned of, and the last is not (`internal/templgen` `TestPageDirectiveSpelling`)

#### Scenario: A server mark
- **WHEN** a page is marked `//templstack:server`, also with a tab and a reason, or has the mark above its package clause, or is marked `//templstack:serverx`
- **THEN** only the last gets a view in the generated code (`internal/templgen` `TestServerDirectiveSpelling`)

### Requirement: A page in no route tree is warned of
`templstack generate` SHALL warn of a `//templstack:page` template in a
directory that has no `app.templ` in it or above it within its module, since
no generated `Handler` serves it. The exit status SHALL NOT change for it.

One warning SHALL be given for each topmost directory with such a page among
those the run walks, none for the directories below it in its module, and
sibling directories one each, in the order of their paths, before the problems
of generating the packages. A module SHALL be told by itself: an `app.templ`
above its `go.mod` does not count, and its directories are not covered by a
warning of the module around it.

The warning SHALL be at the name of the first page of the directory's
templates, by file name and then by place in the file, and SHALL need no
package that compiles. The message SHALL be `warning: page PAGE is in no route
tree: no app.templ in DIRECTORY or above it in its module, so no generated
Handler serves it; in the directory whose URL is /, add app.templ with the
root layout (//templstack:layout), or rename the template of the page of / to
app.templ; a page the program mounts itself with ui.Page needs no
//templstack:page: remove the mark`.

There SHALL be no warning for a directory without templates or without a
marked template, a mention of the mark in prose or in a string not counting,
nor for a marked method, which is no page. A page marked only in a `.go` file
SHALL NOT be checked. A template that does not parse SHALL be left to its
package's error.

An `app.templ` that is a symbolic link, also to a target that does not exist,
SHALL count as `app.templ` here: its directory gets the error of "A linked
app.templ is an error", not this warning.

#### Scenario: A tree without app.templ
- **WHEN** `index.templ` and `posts/index.templ` hold pages, `main.go` calls `Handler()` and no `app.templ` exists, and `generate`, `generate ./...`, `generate -explain` or `generate -mark` runs
- **THEN** one warning at `index.templ:4:7` names `Home` and the directory `.`, then the compile error `undefined: Handler` follows, and the exit status is 1 (`cmd/templstack` `TestPagesWithoutRootFile`)

#### Scenario: What the warning says to do
- **WHEN** that tree gets `app.templ` with the root layout, and then `index.templ` is renamed to `app.templ`
- **THEN** each generation succeeds without output and the route handler holds the pages of `/` and `posts` (`cmd/templstack` `TestPagesWithoutRootFile`)

#### Scenario: A run that succeeds
- **WHEN** `web/about`, `web/posts` and `web/posts/old` hold pages, no `app.templ` exists, and `generate`, `generate web`, `generate web/about` or `generate web/posts/old` runs
- **THEN** the exit status is 0 and the files are written; the first two warn once of `web/about` and once of `web/posts`, in this order, and the others once of the directory given (`cmd/templstack` `TestPagesWithoutRootFileElsewhere`)

#### Scenario: An inner module
- **WHEN** a directory with a `go.mod` lies below a directory with a page or below one with `app.templ`, and both are given to the run
- **THEN** its pages get a warning of their own, once for its topmost directory with a page (`cmd/templstack` `TestOrphansOfAnInnerModule`)

#### Scenario: A page mounted with ui.Page
- **WHEN** `main.go` serves `Home` with `ui.Page` and no `app.templ` exists
- **THEN** with the mark `generate` warns and exits 0, and without it `generate` prints nothing (`cmd/templstack` `TestMountedPageNeedsNoMark`)

#### Scenario: Nothing to warn of
- **WHEN** `generate` runs on a package of components that names the mark in comments and in a string, on a directory without templates, or on a tree with `app.templ`, also a subdirectory of it given alone
- **THEN** it prints nothing and exits 0 (`cmd/templstack` `TestNoWarningOfRootFile`)

#### Scenario: A marked method
- **WHEN** a method component carries `//templstack:page`, and then a marked function follows it
- **THEN** the first run prints nothing and the second warns at the function (`cmd/templstack` `TestMarkedMethodIsNoPage`)

#### Scenario: A template that does not parse
- **WHEN** a marked template does not parse and no `app.templ` exists
- **THEN** `generate` prints its error alone and exits 1 (`cmd/templstack` `TestOrphanThatDoesNotParse`)

#### Scenario: A link to nothing named app.templ
- **WHEN** `app.templ` links to a target that does not exist, `posts/index.templ` holds a page, and `generate` or `generate posts` runs
- **THEN** the error of the linked `app.templ` is the only line and the exit status is 1 (`cmd/templstack` `TestDanglingRootFileRefusedAlone`)

### Requirement: A linked app.templ is refused before anything is written

A directory whose `app.templ` is a symbolic link, to a file or to nothing,
SHALL count as the root of a route tree for every part of the generator, and
`templstack generate` SHALL refuse it before generation: the package of that
directory, and a route tree around it, SHALL NOT be written, and the link's
error SHALL be the only one printed for them, with exit status 1.
`templstack daisyui` SHALL refuse a root whose `app.templ` is a symbolic link
with that error, before any download.

#### Scenario: A linked root inside a tree
- **WHEN** a regular `app.templ` is the root and `admin/app.templ` is a symbolic link, live or dangling, beside `admin/index.templ`, with a template only below it, with a Go file, or with nothing else, in a fresh clone or one that holds generated files, also when `generate . admin` names the directory twice
- **THEN** `generate` prints the link's error as its only line, exits 1 and writes no file (`cmd/templstack` `TestLinkedRootFileInsideATree`)

#### Scenario: One test of a root
- **WHEN** a directory's `app.templ` is a symbolic link
- **THEN** every part of the generator takes the directory for a root (`internal/templgen` `TestLinkedRootFileIsARoot`)

#### Scenario: The daisyUI command
- **WHEN** `templstack daisyui` is given a root whose `app.templ` is a symbolic link, live or dangling
- **THEN** it prints the link's error and writes nothing (`cmd/templstack` `TestDaisyuiLinkedRootFile`)
