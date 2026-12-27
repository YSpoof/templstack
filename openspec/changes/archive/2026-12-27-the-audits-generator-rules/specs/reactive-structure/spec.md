## MODIFIED Requirements

### Requirement: Component values
A value of type `templ.Component` that is a call of a template of the module
made as a value, `templ.NopComponent`, or a parameter or a local of the
template that holds one of these, SHALL build as a function of the builder:
passed to a component, declared with `{{ v := icon(s) }}` and rendered with
`@v`. The arguments of a call made as a value SHALL be evaluated where the
value is made, as Go evaluates them, and its render SHALL happen where the
value is rendered, without children. A component value of another package
SHALL build too. Otherwise the block SHALL stop: a component value from
outside the block or the view (`passes c, a templ.Component from outside
the block or the view: make the component value inside it`), one written in
Go (`calls goIcon, a component written in Go`), and one rendered with children (`calls ic with
children`).

A call rendered with `@` whose callee is no declared function, of the page's
package or of another (a function variable, a conversion to a component type
such as `templ.ComponentFunc(f)`, a function in a struct's field), SHALL stop
the block or view as `passes a templ.Component`: the generator cannot see into
such a value. It SHALL NOT fail the generator.

#### Scenario: Made, passed, declared and rendered
- **WHEN** a block makes `{{ m := mark(s) }}`, passes it and `mark("lit")` to a component that renders its value twice, and renders `@m`, `@templ.NopComponent` and `@holder(kit.Badge(s), "kit")`
- **THEN** the browser renders what the server renders

#### Scenario: A value from outside
- **WHEN** a block renders `@c`, `c` a parameter of the template around it of type `templ.Component`
- **THEN** the block stops with `passes c, a templ.Component from outside the block or the view: make the component value inside it`

#### Scenario: A component written in Go
- **WHEN** a block passes `goIcon()`, a function that returns a `templ.Component`
- **THEN** the block stops with `calls goIcon, a component written in Go`

#### Scenario: A value with children
- **WHEN** a block renders `@ic { <b>c</b> }`, `ic` a component value
- **THEN** the block stops with `calls ic with children`

#### Scenario: Children written by hand
- **WHEN** a block writes `{{ kids := templ.GetChildren(ctx) }}` or `@templ.GetChildren(ctx)`
- **THEN** the block stops with `calls templ.GetChildren: write { children... } where the children go`

#### Scenario: The template's own children
- **WHEN** a block or a page writes `{ children... }` of the template around it
- **THEN** the block stops with `renders { children... }`

#### Scenario: A call of no declared function
- **WHEN** a block writes `@made()` or `@kit.Made()` of a function variable, `@wrap("x")`, `@kit.Wrap("x")` or `@templ.ComponentFunc(nil)`, or `@kit.Box.Make()` of a function in a field
- **THEN** each stops the block with `passes a templ.Component` and its place, `@kit.GoComp()` of a Go function stops with `calls kit.GoComp, a component written in Go`, and `@kit.Plain()` of a template builds (`internal/templgen` `TestBlockCallOfAValue`)

### Requirement: Opt-out
The Go comment line `//templstack:static`, alone or with a reason after a space
or a tab, before a structure among its siblings with only white space and
other comments between them, SHALL keep that structure rendered once on the
server, with nothing added to its markup and no warning. Before a structure
that reads no state, outside every block, generation SHALL warn
`templstack:static stands before a block that reads no state: the mark only
keeps this markup out of the blocks that render this component`; before what
is no structure, it SHALL warn that the mark should be removed.

A block that would render a marked structure, at any depth or through a
component it calls, a component value or children, SHALL stop, also when the
marked structure reads no state, with `holds a block marked
//templstack:static, which only the server renders: the whole block stays on
the server`, of the class `static`: the browser would render the marked markup
with it, and its code is public. A block beside it SHALL be built. A page's
view renders a marked structure outside its blocks in place, its code holding
the page's markup (capability `page-views`); a marked structure inside a block
of a view stops that block, and the view with it.

A comment before an `if`, a `for` or a `switch` that reads as the mark but for
white space after the slashes or around the colon, for being a block comment,
or for punctuation right after `static`, SHALL be an error of generation, with
or without a reason: the structure would be a block. A longer word, as
`//templstack:staticx` or `//templstack:static-list`, SHALL stay a comment.
The spelling of marks elsewhere is that of every mark (capability `routing`,
"A mark that would mark nothing is an error").

#### Scenario: Opted out
- **WHEN** a page writes `//templstack:static` before `if count.Get() > 3 { ... }`
- **THEN** generation gives no warning and the server's markup has no block comments

#### Scenario: Opt-out without state
- **WHEN** a page writes `//templstack:static` before `if ready { ... }` with `ready` a plain bool
- **THEN** generation warns `templstack:static stands before a block that reads no state: the mark only keeps this markup out of the blocks that render this component`

#### Scenario: Alone or with a reason
- **WHEN** `//templstack:static`, also followed by a space or a tab and a reason, or by other Go or HTML comments, stands before a block over state
- **THEN** the block is not built and there is no warning, while `//templstack:staticx`, `//templstack:static-list`, `// templstack:staticx` and `// a templstack:static block` leave it built (`internal/templgen` `TestStaticMarkSpellings`, `TestStaticMarkAcrossComments`)

#### Scenario: A mark before no structure
- **WHEN** the mark and a comment stand before a paragraph
- **THEN** generation warns at the mark that it stands before no `if`, `for` or `switch` (`TestStaticMarkAcrossComments`)

#### Scenario: A misspelled mark
- **WHEN** `//templstack: static`, `// templstack:static`, `//templstack :static`, `/* templstack:static */`, `//templstack:static: it is a secret` or `//templstack:static,` stands before an `if`, also one inside another block
- **THEN** generation fails at the comment, saying that it has white space after the colon, that it reads as a static mark or that the mark has no white space after its word (`TestStaticMarkSpellings`)

#### Scenario: A marked block inside a block
- **WHEN** a marked structure stands in a branch, a case, a row or an element of a block over state, or in a component, component value or children the block calls or holds
- **THEN** the outer block is not built, the marked markup is in no script, and a warning says that its body holds a marked block (`TestStaticMarkNested`, `TestStaticMarkAcrossComments`)

#### Scenario: Beside a block
- **WHEN** a block holds a marked structure and another block stands after it
- **THEN** the second is built (`TestStaticMarkBeside`)

#### Scenario: In a page's view
- **WHEN** a page has a marked `switch` outside its blocks, in its template, a component it calls, a component value or children
- **THEN** the view renders it in place, with no block of its own and no warning (`TestStaticMarkInView`)

#### Scenario: In a block of a view
- **WHEN** a marked block stands inside a block of a page, or of a component it calls
- **THEN** the page has no view, its verdict being the stop of class `static` (`TestStaticMarkInBlockOfView`)

### Requirement: Forms fingerprints checked at start-up
Each generated package that is not a command SHALL register, in
`forms_templstack.go`, the fingerprint of the browser forms of its
components that build, by qualified name, through `RegisterForms`. A file
that copied the form of a component of another package SHALL register, with
`RegisterUses`, the fingerprint it copied, and the program SHALL panic at
start-up, when the component's fingerprint is another or none, with
`ui/gen: RegisterUses: the blocks and views of FILE were generated against
PKGPATH.Component as it was then, and PKGPATH.Component has changed or is not
generated: generate both packages in one run (templstack generate ./...)`,
FILE being the file of the caller. The fingerprint SHALL change with the
markup of a component the file copied, and SHALL NOT change with that of a
component no block or view copied, or with the body of a component that has no
form.

The file SHALL start with templ's header. A hand-written file of that name,
without the header, where the generator writes one SHALL be refused, not
overwritten; elsewhere it SHALL stay, and a generated one SHALL be removed.
An empty file there, and one whose header line ends in CR LF, as a checkout
may leave it, SHALL count as generated: where the generator writes one it
SHALL be written over, not refused, and a stale one with CR LF SHALL be
removed.
The file was named `templstack_forms_templ.go` before, a name templ's own
command deletes as the output of a missing template: a run SHALL remove a
file of the old name that starts with templ's header and has no template, in
every package it walks, and SHALL read neither it nor a generated
`forms_templstack.go` in its type checks, so one run moves an application to
the new name.

#### Scenario: A component whose markup changed
- **WHEN** `kit.Badge`'s markup changes and `kit` alone is generated again
- **THEN** the fingerprint of `kit.Badge` differs from the one `page`'s file registered, and the start-up check refuses it

#### Scenario: A component copied by a stopped block, or with no form
- **WHEN** the markup of `kit.PersonName`, copied by a stopped block, or the body of `kit.Greet`, which has no form, changes and `kit` alone is generated again
- **THEN** no fingerprint `page` registered is refused

#### Scenario: Everything generated again
- **WHEN** both packages are generated again in one run
- **THEN** every fingerprint passes

#### Scenario: The start-up check
- **WHEN** `RegisterUses` registers a form whose fingerprint differs from the one `RegisterForms` registered, or whose component registered none
- **THEN** it panics with `ui/gen: RegisterUses: ... generate both packages in one run (templstack generate ./...)`; a form as copied, and a change of another component, pass

#### Scenario: An application generated with the old name
- **WHEN** each package with forms holds `templstack_forms_templ.go` with templ's header, one of them naming code the program no longer has, a package without templates holds one too, another holds a hand-written file of that name, and `templstack generate` runs once
- **THEN** it succeeds, every generated old file is gone, `forms_templstack.go` stands in each package with forms, the hand-written file is unchanged, the tree builds, and a second run changes no byte (`cmd/templstack` `TestOldFormsFileRemoved`)

#### Scenario: A hand-written forms_templstack.go
- **WHEN** a package with forms holds a hand-written `forms_templstack.go`, another package without templates holds one, and a third holds a generated one
- **THEN** the run refuses the first at `forms_templstack.go:1:1: the generator writes forms_templstack.go here, ...`, keeps the second and removes the third (`cmd/templstack` `TestFormsFileName`)

#### Scenario: A file checked out with CR LF, or left empty
- **WHEN** the generated files of a tree, `forms_templstack.go` of a package among them, have their line breaks turned into CR LF, or are emptied, and the tree is generated again
- **THEN** no file is refused as hand-written and each is written as before (`internal/templgen` `TestOwnFilesWithCRLFOrEmpty`)

## ADDED Requirements

### Requirement: A range that assigns earlier variables stops a block
A range loop that assigns variables declared before it, `for i, x = range xs`
or `for i = range n`, with a key or a value other than `_`, SHALL stop the
block or view, with `has a for loop the browser cannot run: its range assigns
variables declared before the loop, with =: declare the loop's own, with :=`:
the browser's loop declares its own variables, so the earlier ones would keep
their first values. A range that declares its variables, and one that assigns
only blanks, SHALL build.

#### Scenario: Assigning ranges and declaring ranges
- **WHEN** a block writes `for i, x = range xs`, `for _, x = range xs`, `for i = range xs` or `for i = range 3` with `i` and `x` declared before, then `for i, x := range xs` and `for _, _ = range xs`
- **THEN** the first four stop the block with that message and the last two build without a warning (`internal/templgen` `TestBlockRangeAssigns`)

### Requirement: templ.KV with the results of one call stops a block
A class item `templ.KV(f())` of a block or view, whose two arguments one call
supplies, SHALL stop it with the stop of a class item it does not take, and the
generator SHALL NOT fail. A marker, `State` or `LiveState` so called is an
error of generation (capability `templ-integration`, "A marker's arguments are
written in its call").

#### Scenario: templ.KV fed by one call
- **WHEN** a block writes `class={ templ.KV(pair()) }`
- **THEN** the block stops with `writes class item templ.KV(pair()) of type templ.KeyValue[string, bool]` (`internal/templgen` `TestBlockResultsAsArguments`)

### Requirement: A block takes a binding's option only from rx.Lazy and rx.Debounce
In a block or view, the option of `Bind`, `BindAt` or `BindField` SHALL be
written for the browser only when it is `rx.Lazy` itself or a call of
`rx.Debounce` with a constant, under any name `rx` is imported by, in
parentheses or not. Any other expression SHALL stop it with `uses a binding
option the browser cannot write`, of the class `marker`: a function or a
variable that returns or holds an option, also one named `Lazy`, a slice
`opts...`, and `rx.Debounce` of a value that is no constant. The generator
reads the expression, not the value, which the server takes at render. Options
that the server refuses at every render are errors of generation before that
(capability `templ-integration`, "Binding options").

#### Scenario: Options that build
- **WHEN** a block writes `Bind(s)`, `Bind(s, rx.Lazy)`, `Bind(s, rx.Debounce(300*time.Millisecond))` or `BindField(f, "Name", rx.Debounce(time.Second))`
- **THEN** it builds, the options of its bindings being `""`, `lazy`, `debounce:300` and `debounce:1000` (`internal/templgen` `TestBlockBindOptions`)

#### Scenario: Forms of rx.Lazy and rx.Debounce
- **WHEN** a block writes them through a renamed or a dot import of `rx`, in parentheses, or with a constant of its package, of another package, or a typed constant expression
- **THEN** it builds with the same text (`internal/templgen` `TestBlockBindOptionForms`)

#### Scenario: Options that stop
- **WHEN** a block writes `Bind(s, pick(5))`, `Bind(s, Lazy)` with `var Lazy = rx.Debounce(...)`, `BindField(f, "Name", pick(5))`, `Bind(s, kit.Lazy)` or `Bind(s, kit.Wait(300*time.Millisecond))`
- **THEN** each stops the block with `uses a binding option the browser cannot write` and its place (`internal/templgen` `TestBlockBindOptions`, `TestBlockBindOptionForms`)

### Requirement: A declared shadow root stops a block or view
An element `template`, in any case, that has the attribute `shadowrootmode`, in
any case, or may have it, SHALL stop the block or view that holds it, with a
stop of the class `shadowRoot`: a browser attaches a declared shadow root only
while it parses a document, and what a block renders is not parsed so. It may
have the attribute through a conditional or an expression attribute, and
through a spread of `Attr`, `Attrs` or a `templ.Attributes` literal that names
it, of a `Join` of such, or of a parameter or a local, whose names are unknown
there. So SHALL constant HTML of `templ.Raw`, also a constant part of a
concatenation, that holds the tag of such a `template`, its attributes read as
an HTML tokenizer reads them. Any other `<template>` SHALL build. HTML that
`templ.Raw` computes is not seen: the browser leaves its `template` inert.

#### Scenario: A template that has or may have it
- **WHEN** a block or a page's view holds `<template shadowrootmode="open">`, also without a value or in upper case, with `shadowrootmode` as a bool, expression or conditional attribute, or spreading it through `Attr`, `Attrs`, a literal, a parameter or a `Join` of one
- **THEN** it stops with `writes a <template> that has, or through a spread may have, shadowrootmode`, of the class `shadowRoot` (`internal/templgen` `TestDeclaredShadowRootStops`)

#### Scenario: Any other template
- **WHEN** a block or a view holds a plain `<template>`, one with other attributes or `shadowroot="open"`, or one spreading other names or a handler
- **THEN** it builds (`TestDeclaredShadowRootStops`)

#### Scenario: Constant raw HTML
- **WHEN** a block or a view renders `templ.Raw` of a constant that holds `<template shadowrootmode=open>`, also in upper case, unfinished, the second template or joined to a value
- **THEN** it stops with the class `shadowRoot`, while a constant with the word in another element, in an attribute's value or in a longer name builds (`TestDeclaredShadowRootStops`)

### Requirement: A computed attribute name stops a block
An attribute whose name an expression computes, `{ name }="x"`, `{ name }`,
`{ name }={ v }` or `{ name }?={ on }`, SHALL stop the block or view, with
`computes an attribute name`: the browser would write the name as it stands in
the template, braces included.

#### Scenario: Computed names in a block
- **WHEN** a block over state holds an element with one of the four forms
- **THEN** the block stops with `computes an attribute name` and its place (`internal/templgen` `TestBlockComputedAttributeNames`)

### Requirement: A constant row key is read as the document reads it
The character references of a row's constant key, of `data-templstack-key` or
`id`, SHALL be decoded in the key the block gives the row, as the browser reads
the attribute: `id="a&amp;b"` is the key `a&b`. A key written raw would differ
from its element's, and the block would not take the server's rows over.

#### Scenario: A key with a reference
- **WHEN** a row of a block has `id="a&amp;b"`, `data-templstack-key="a&#38;b"`, `data-templstack-key="a&copy=b"` or a plain key
- **THEN** the block names the row `a&b`, `a&b`, `a&copy=b` and the plain key (`internal/templgen` `TestBlockConstantRowKeyDecoded`)
