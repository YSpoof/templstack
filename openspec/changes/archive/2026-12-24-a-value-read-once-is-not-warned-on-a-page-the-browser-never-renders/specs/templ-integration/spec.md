## ADDED Requirements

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
- **WHEN** a hand-written `routes_templstack.go` has a function that calls an unexported component that a `csr=false` page places
- **THEN** the three warnings are made, each ending with its clause (`TestReadOnceHandWrittenRouteFile`)

#### Scenario: The route handler
- **WHEN** a route tree has an unexported `csr=false` page, which the generated route handler calls, placing an unexported component that gives `form.Error("Name")` to another
- **THEN** `templstack generate` prints nothing; without the mark it prints the warning (`cmd/templstack` `TestNoReadOnceWarningWithoutRuntime`)

## MODIFIED Requirements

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
