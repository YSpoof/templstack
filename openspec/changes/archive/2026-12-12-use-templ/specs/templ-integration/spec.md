# Spec Delta

## Purpose

Lets reactive expressions be written in templ files as ordinary Go marker
calls, generates the Go for those files in one command, and reports every
error at its place in the `.templ` file.

## ADDED Requirements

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
An event SHALL be bound in exactly one way, a direct spread on the element
of a function of package `github.com/yspoof/templstack/on`, imported by name:
`{ on.Click(fn)... }`. `fn` SHALL be a function literal of type `func()` or
`func(Event)`, run in the browser each time the event fires on the element.
It SHALL never run on the server and SHALL still be type-checked when the
application is built. It MAY call a procedure, also one declared in another
package.

#### Scenario: Click handler
- **WHEN** `<button { on.Click(func() { count.Set(count.Get() + 1) })... }>` is clicked twice with `count` holding `0`
- **THEN** `count` holds `2` and the handler never ran during the server render

#### Scenario: Handler taking the event
- **WHEN** `<input { on.KeyDown(func(e Event) { last.Set(e.Key()) })... }/>` receives the key `Enter`
- **THEN** `last` holds `Enter`

#### Scenario: Procedure of another package
- **WHEN** a handler calls `store.Save.Call(name.Get())` where `Save` is a procedure declared in package `store`
- **THEN** the handler calls that procedure in the browser

### Requirement: One function per standard event
Package `on` SHALL have one function per standard element event, generated
from one list that follows the HTML standard's global event handlers
(including `command`). Events that fire only on the window or the document
SHALL have no function.

#### Scenario: Misspelled event
- **WHEN** a template writes `{ on.Clik(func() { ... })... }`
- **THEN** the Go compiler and the editor report `on.Clik` as undefined

#### Scenario: Window-only event
- **WHEN** a template looks for `on.PopState`
- **THEN** no such function exists, since `popstate` fires only on the window

### Requirement: Custom events
`on.Event(name, fn)` SHALL bind a custom event. A name holding `-`, `:`, `.`
or an upper-case letter SHALL be bound as written. An unknown all-lower-case
name SHALL be bound as written with a warning. A name within two edits of a
standard event SHALL be an error with the suggestion. A standard name in any
case SHALL be an error naming the function to use, and a window or document
event SHALL be refused.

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
- **THEN** generation fails at the name, saying `popstate` fires only on the window

### Requirement: Valid event names
An event name given to `on.Event` SHALL be a string constant of visible ASCII
characters, without space and without `"`, `'`, `` ` ``, `<`, `>`, `/`, `=`
and `&`.

#### Scenario: Invalid name
- **WHEN** a template writes `{ on.Event("my event.x", func() { ... })... }`
- **THEN** generation fails, saying an event name holds visible ASCII characters only

### Requirement: One handler form
A function of `on` outside a direct spread on an element SHALL be an error at
generation, and a dot import of `on` SHALL be refused. `rx.On`, `Do`,
`OnEvent`, `OnClick`, `OnInput`, `OnChange` and the attribute form with a
wrapper (`onclick={ ... }`) SHALL NOT exist. The generated form `OnRef`
SHALL stay for Go helpers.

#### Scenario: Handler outside a spread
- **WHEN** a template writes `{{ h := on.Click(func() {}) }}`
- **THEN** generation fails at the call, saying a handler is a spread on an element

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
byte-for-byte equal to what templ's own `templ generate` writes for it, at
the pinned templ version.

#### Scenario: Plain templ file
- **WHEN** a `.templ` file without markers is generated by `templstack generate` and by `templ generate`
- **THEN** the two `_templ.go` files are identical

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
`.templ` file of the same name stands beside it and it does not start with
the generator's header. Such a file SHALL be neither rewritten nor deleted.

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
`ui.NotFound`, which SHALL give status 404 with the component's HTML.

#### Scenario: Not found
- **WHEN** a page renders `ui.NotFound(Missing())`
- **THEN** the response has status 404 and the HTML of `Missing`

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
ends in `_templ.go` without the generator's header SHALL be kept.

#### Scenario: Template deleted
- **WHEN** `extra.templ` is deleted and the command runs
- **THEN** `extra_templ.go` is removed and a hand-written `keep_templ.go` stays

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
