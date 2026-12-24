## ADDED Requirements

### Requirement: No template sets stored state while it renders
`templstack generate` SHALL refuse each call of `Set` of a signal of stored
state (`LocalStorage`, `SessionStorage`, `Memory`, a handle's `Use`) that runs
while a template renders: the server has no store, so the render would panic.
What runs while a template renders, and how the signal is followed, SHALL be as
for URL state (requirement "No template sets URL state while it renders"):
every template and every Go function of a package that holds templates,
through a function or a component that sets the parameter it is given, and
into the other packages of the run (requirement "A run follows a signal
parameter into the other packages it generates"). Conditions SHALL NOT be
weighed: a `Set` in a branch that is never taken is refused.

The error SHALL stand where that of URL state would and read `NAME writes stored
state, WHICHPLACE, while the template renders: the server has no store, so the
render fails (a panic); set it in an event handler or an Effect, which run in
the browser, or set a State instead`, WHICH being `the key "KEY"`, or `a key not
known at generation` for a computed key or a handle whose declaration the
generator does not read, and `NAME`, `PLACE` and the endings for a call in a
literal that the render calls and for a call of a Go function that sets its
parameter being those of that requirement. It SHALL stand in place of the error
of a shard's argument when the signal is one too.

A call in a handler, in an `Effect`'s function or in a function literal that no
render calls, one that handlers share included, SHALL NOT be refused, nor a
`Set` that a Go function makes of its parameter when only such a literal gives
it stored state. A `State` and a `Snapshot` SHALL still be set while rendering.

The signal SHALL NOT be followed where that of URL state is not, nor out of what
a function returns (`made(ctx).Set(true)`): there the server panics
(`storage-signals`, "The server does not write storage").

#### Scenario: Each kind of stored state
- **WHEN** a page marked `//templstack:server` sets, while it renders, a `LocalStorage` signal keyed by a constant, a `SessionStorage` signal in an `if` block, a `Memory` signal through an alias and without a local, a signal of a computed key, the signals of three handles' `Use`, one of them a handle whose declaration the generator does not read, and one in a literal that the render calls, and a universal page sets a `Memory` signal
- **THEN** generation fails at each call, as `page.templ:17:5: l.Set writes stored state, the key "theme", while the template renders: …` and `page.templ:25:5: sent.Set writes stored state, a key not known at generation, while the template renders: …`, the call in the literal ending with ` (it runs from reset() at page.templ:31:5)` (`internal/templgen` `TestErrors` case `storedset`: `Kinds`, `Tool`)

#### Scenario: A Go function's own Set
- **WHEN** a Go function of the package declares a `Memory` signal and sets it
- **THEN** generation fails with `handles.go:35:2: open.Set writes stored state, the key "opened", while the template renders: …` (`TestErrors` case `storedset`: `opened`)

#### Scenario: Given to what sets it
- **WHEN** a template gives a stored signal to the Go functions `clear`, which sets it, and `through`, which gives it to `clear`, and to a component that gives it on to one that sets it, sets one held in a struct's field, and gives one to a shard that sets its argument
- **THEN** the two calls are refused, ending with ` (it sets s at handles.go:25:35)`, the other `Set` calls are refused where they are written, `s.Set` of the component naming where the key is declared, and the shard's `n.Set` with the error of stored state, not that of an argument (`TestErrors` case `storedset`: `Given`, `inner`, `Results`)

#### Scenario: A condition that never holds
- **WHEN** a component sets its parameter in an `if` on a second parameter, and its one call gives it a `Memory` signal and `false`
- **THEN** generation fails with `page.templ:108:6: o.Set writes stored state, the key "unweighed" (declared at page.templ:102:10), while the template renders: …` (`TestErrors` case `storedset`: `Unweighed`)

#### Scenario: Into another package
- **WHEN** a page of `app` gives `kit.Tell`, which sets its parameter, a `LocalStorage` signal, a `SessionStorage` signal or what a stored handle's `Use` returns, or a `Memory` signal of a computed key, gives a `Memory` signal to the Go function `kit.Reset`, or gives one to `kit.Tell` through a component or a function of its own package
- **THEN** generation fails at the call that passes the signal to another package or to the function of its own, as `app/app.templ:15:3: kit.Tell(l) writes stored state` and `app/app.templ:16:13: both(m) writes stored state`, and through the component at its `kit.Tell(o)` (`cmd/templstack` `TestSetStoredStateAbroad`)

#### Scenario: From a Go function that returns no component
- **WHEN** a Go function of `app` that returns `[]templ.Component` gives a `LocalStorage` signal to `lib.Sections`, which gives it on to a setter, and one that returns an `int` sets a stored handle's signal
- **THEN** generation fails with `app/rows.go:11:95: lib.Sections(l) writes stored state` and `app/rows.go:11:40: stored.Use(ctx).Set writes stored state`; a `Set` that a Go function makes of its parameter, given a `Memory` signal by a returned literal alone, is not refused (`cmd/templstack` `TestSetInAGoFunction`)

#### Scenario: Handlers, an Effect, a State and a Snapshot
- **WHEN** a template sets stored signals in `on.Click` handlers, one through a literal held in a local, and in an `Effect`'s function, sets a `State` and a `Snapshot` while it renders, and calls a Go function that only returns a literal that sets a stored signal
- **THEN** none of these calls is refused (`TestErrors` case `storedset`: `Allowed`, `later`; `cmd/templstack` `TestSetStoredStateAbroad`, case `a handler and an Effect`)

#### Scenario: A signal a function returns
- **WHEN** a template calls `made(ctx).Set(true)`, `made` returning a `Memory` signal
- **THEN** generation succeeds, and the server panics when it renders (`cmd/templstack` `TestSetStoredStateAbroad`, case `what a function returns`; `rx` `TestMemoryDeclarations`, case `set on the server`)

### Requirement: No template sets an optimistic value while it renders
`templstack generate` SHALL refuse each call of `SetOptimistic`, of any signal,
that runs while a template renders, as "No template sets URL state while it
renders" says what runs: only the browser shows an optimistic value, so the
render would panic. The error SHALL stand where the call is written, whatever
the callers of its component or function give, a parameter of an exported
component included, and read `NAME sets an optimistic value while the template
renders: only the browser shows one, so the render fails (a panic); call it in
an event handler's or an Effect's own function`, with the ending for a call in a
literal that the render calls. When the signal is URL state, the error of URL
state SHALL stand instead, and when it is an argument of a shard, that of the
argument. A handler, an `Effect`'s function and a function literal that no
render calls SHALL NOT be refused.

#### Scenario: Any signal
- **WHEN** a template calls `SetOptimistic` while it renders on a `State`, a `Snapshot`, a `Memory` signal, a parameter of its exported component, in a literal that the render calls, and through a Go function `guess`, which calls it on its parameter
- **THEN** generation fails at each call where it is written, as `page.templ:75:5: s.SetOptimistic sets an optimistic value while the template renders: …` and `handles.go:45:32: s.SetOptimistic sets an optimistic value while the template renders: …`, and nothing is said at the call of `guess`, which is given a `State` (`internal/templgen` `TestErrors` case `storedset`: `Guesses`, `guess`)

#### Scenario: A component of another package
- **WHEN** `kit.Tell` calls `SetOptimistic` on its parameter and `app` gives it a `State`
- **THEN** generation fails with the error at `kit/kit.templ:6:5` alone (`cmd/templstack` `TestSetStoredStateAbroad`, case `an optimistic value`)

#### Scenario: URL state and a shard's argument
- **WHEN** a template calls `SetOptimistic` on a `QueryFlag`, and a shard calls it on its argument
- **THEN** the first is refused with the error of URL state and the second with that of the shard's argument (`TestErrors` case `urlstateset`: `page.templ:40`, `shard.templ:28`)

#### Scenario: In a handler
- **WHEN** a template calls `SetOptimistic` in an `on.Click` handler, or in a literal held in a local that two handlers call
- **THEN** nothing is refused (`TestErrors` case `storedset`: `Allowed`, `later`; `cmd/templstack` `TestSetStoredStateAbroad`, case `an optimistic value of a literal that handlers share`)

## MODIFIED Requirements

### Requirement: No template sets URL state while it renders
`templstack generate` SHALL refuse each call of `Set` or `SetOptimistic` of a
signal of URL state (`Query`, `QueryFlag`, a handle's `Use`) that a template
runs while it renders, whatever the template is: a universal page, a page
marked `//templstack:server`, a layout, an error page, a shard or a component.
The address does not follow such a write, so a document load would show the
value written and a navigation in place to the same address the address's
value. A call runs while the template renders when it stands in the template's
own code (a statement, a block, a loop, the children of a component) or in a
function literal that the render calls, written in the call or held in a local
variable. Every Go function of a package that holds templates SHALL be judged
as such code, whatever it returns and whether or not a template calls it; a
function literal that nothing followed calls, one that the function returns
included, SHALL NOT be, as it may be a handler. A call in a function literal the browser runs (a handler, an
`Effect`'s function) SHALL NOT be refused, nor, by this requirement, a `Set` of a signal
that is not URL state (requirements "No template sets stored state while it
renders" and "No template sets an optimistic value while it renders"). The signal SHALL be followed through the variables of the package's
templates, aliases included, and through the parameters of the
components and the shards of the package it is given to, at any depth, through
a Go function of the package that sets the parameter it is given to, itself or
through another, a component included, whatever the function returns, and
through a field of a struct held in a variable, when the
same function gives the field the signal in the struct's literal or by an
assignment. A `Set` SHALL be refused where it is written, by every value its
signal may be given in the package, whatever condition decides at run time that
it runs. The signal SHALL also be followed into the components and the Go
functions of other packages that a run generates (requirement "A run follows a signal parameter into the other packages it
generates").

The error SHALL stand at the call and read `NAME writes URL state, the key
"KEY"PLACE, while the template renders: the address would not follow, and a
navigation in place to it would show another page than a load of it; LOCAL, or
redirect to the corrected address: @ui.Redirect(to) in a page marked
//templstack:server, a layout, an error page or a shard, cx.Redirect(to) in a
resource`, LOCAL being `clamp into a local, as {{ n := min(p.Get(), last) }},
and render from n` for a signal of a number and `compute a local from its value
and render from that` for any other, NAME being the method as written (`p.Set`,
`QueryFlag(ctx, "alone").Set`) and PLACE ` (declared at FILE:LINE:COL)` when
the key is declared outside the template or function of the call, else nothing. The error
for a call in a literal that the render calls SHALL end with ` (it runs from
USE at FILE:LINE:COL)`, USE being the call that runs it. The error for a Go
function that sets its parameter SHALL stand at the call, NAME
being the call as written, and hold ` (it sets PARAM at FILE:LINE:COL)` at its
end, the first in the order of the source, the same on every run. The `FILE` of
a `Set` named so is the file's name when the file is in the directory of the
package of the call, else its path from its module's root. Each function
SHALL be read once, however many calls lead to it.

The signal SHALL NOT be followed into a component or a Go function of a package
without templates, or of another module that the run has not generated when the
call is read, into a method called through an interface, through a struct
changed through a pointer, a struct passed on to another function, a method value (`f := p.Set`), a function
literal given to a helper, which may keep it as a handler, or a shard whose
declaration the generator cannot read: a `Set` made there is not refused, and
the server panics.

#### Scenario: A Go function that returns no component
- **WHEN** a Go function of `app` that returns `[]templ.Component` declares URL state with `QueryFlag`, `Query` or a handle's `Use` and gives it to `lib.Sections`, which gives it on to the setter `kit.Tell`, or to a function of its own package that does, and a Go function that returns an `int` gives a `QueryFlag` to `kit.Reset`, which sets it
- **THEN** generation fails at each such call, as `app/rows.go:11:85: lib.Sections(q) writes URL state` and `app/rows.go:11:39: kit.Reset(QueryFlag(ctx, "q")) writes URL state`; a `State` given so, and a function that only returns a literal calling `kit.Reset` with a `QueryFlag`, are not refused and warn of nothing (`cmd/templstack` `TestSetInAGoFunction`)

#### Scenario: Every kind of template
- **WHEN** a page marked `//templstack:server` sets `p`, `Query(ctx, "page", 1)`, in a statement, in an `if` block and in the children of a layout call, and a key declared in a `for` body there; a universal page sets the `QueryFlag` `open`, sets `QueryFlag(ctx, "alone")` without a local, and calls `SetOptimistic` on an alias of `open`; and an error page and a layout, both marked `//templstack:server`, each set the signal of a shared handle's `Use`
- **THEN** generation fails with the message above once at each of these calls, as `page.templ:17:3: p.Set writes URL state, the key "page", while the template renders: …` and `page.templ:40:5: alias.SetOptimistic writes URL state, the key "open", while the template renders: …` (`internal/templgen` `TestErrors` case `urlstateset`, `testdata/errors/urlstateset/errors`)

#### Scenario: A literal the render calls
- **WHEN** a template declares `{{ reset := func() { p.Set(1) } }}` and calls `{{ reset() }}`, calls `{{ func() { p.Set(3) }() }}` in place, and gives a literal `later` that sets `p` to `on.Click` alone
- **THEN** the first two are refused, their errors ending with `(it runs from reset() at page.templ:56:5)` and `(it runs from (func() literal)() at page.templ:57:5)`, and `later` is not (`TestErrors` case `urlstateset`: `Runs`)

#### Scenario: A component's parameter, two templates away
- **WHEN** a page gives `Query(ctx, "given", 1)` in an `if` block to `Middle`, which passes it to `Inner`, which calls `n.Set(1)` in a statement
- **THEN** generation fails with `page.templ:75:5: n.Set writes URL state, the key "given" (declared at page.templ:64:10), while the template renders: …` (`TestErrors` case `urlstateset`: `Given`)

#### Scenario: A Go function that sets its parameter
- **WHEN** a page gives `Query(ctx, "called", 1)` to the Go functions `clampPage(p, last)`, which sets it through a local, and `clamped(last, p)`, which gives it to `clampPage`, and the components written in Go `GoPager(p)` and `writer(p)` set their parameter in the function and in the `templ.ComponentFunc` they return; it also gives a `State` to `clampPage` and the key to `reads`, which only reads it
- **THEN** the two calls are refused in the template, ending with ` (it sets p at handles.go:LINE:COL)`, the two components at their `Set` in the Go file, and the calls with a `State` and of `reads` are not (`TestErrors` case `urlstateset`: `Calls`)

#### Scenario: Functions that call one another many times over
- **WHEN** a template calls a chain of 24 functions that each call the next twice, with a key and without one, gives the key to `first`, which reaches a `Set` through two more functions, the last given it twice, to one of a pair of functions that call each other, and to a generic function, and also calls a function that returns a handler setting it and the method `Set` of a struct's field that is no signal
- **THEN** generation ends within two seconds, refuses `first(p)`, `even(p, 4)` and both calls of the generic function, with the same words on 20 more runs, and nothing else (`internal/templgen` `TestRenderSetReadsAFunctionOnce`, `TestErrors` case `urlstatesetdeep`)

#### Scenario: A struct's field
- **WHEN** a template holds a key in a field of a local struct, given by name, by position or by an assignment, and calls `named.Page.Set(1)`, and another component that is given the struct sets the same field
- **THEN** each `Set` in the first template is refused, one of a field that holds a `State` is not, nor the one in the other component (`TestErrors` case `urlstateset`: `Fields`, `taken`)

#### Scenario: A shard's argument
- **WHEN** a page gives `Query(ctx, "shard", 1)` to a shard of the package whose component calls `page.Set(1)` in a statement, and another component that no signal is given to does the same with its parameter
- **THEN** generation fails with `shard.templ:16:5: page.Set writes URL state, the key "shard" (declared at shard.templ:10:10), while the template renders: …`, and the other component is not reported (`TestErrors` case `urlstateset`, `testdata/errors/urlstateset/shard.templ`)

#### Scenario: Handlers, an Effect and a State
- **WHEN** a template sets URL state in `on.Click` handlers, one in the children of a layout call, one with `SetOptimistic`, and in an `Effect`'s function, and sets a `State` while it renders, also through a component's parameter
- **THEN** none of these calls is reported (`TestErrors` case `urlstateset`: `Allowed`, `plainly`)

### Requirement: The generator warns of an exported component that sets its parameter
`templstack generate` SHALL warn at each `Set` or `SetOptimistic` that runs
while a component renders and whose signal may be a parameter of an exported
component, or of an exported Go function that returns a `templ.Component`, of a
package other than `main`, unless the call is refused, or other packages of the
run call that component and each of those calls is checked: a caller that is not
known may give URL state, stored state or an argument of a shard, and that
render panics. A
call is checked when each signal it gives to a parameter that is set is followed
to where a function of package `rx` makes it, one that declares neither
URL state nor stored state (`LocalStorage`, `SessionStorage`, `Memory`, a
handle's `Use`), through variables, the fields of a struct made where it is read and the
parameters of the calling package's components and Go functions, or to a
parameter of an exported component or of a shard's component, whose own calls
are judged. Through an exported Go function that returns no component it is
checked only when that function has calls and they are checked too. These SHALL
NOT count as checked: an element; a variable of a loop; what a helper or a
function value returns; a field of a struct that is a parameter or a receiver,
or that is also given a value other than a struct literal; a call of a setter,
or of a component or function that gives its parameter to one, that is also
used as a value (not one only written in parentheses), whose calls through the
value are not seen; URL state or stored state given in a function literal that
nothing followed calls; and a call read before the run generated its callee's package. Where one `Set` is reached through several
exported components, there SHALL be one warning at it, left out only when the
calls of each are so checked, naming the first of them whose calls are not. A call of a
component or a Go function of another package that sets its parameter, given
such a parameter, warns as a `Set` does, at the call.
The signal is followed as an error's is, so the warning stands where the `Set`
is written, also in an unexported component the exported one gives its
parameter to. The warning SHALL read `NAME runs while the template renders, on a
parameter of COMPONENT, which other packages may call: a caller that gives URL
state, stored state or an argument of a shard fails the render (a panic); ` with the two ways
out of the error and `, or unexport the component if only this package uses it; not
said when other packages generated in the same run call it and each of their
calls is checked`.
A component that no exported one gives its parameter to SHALL
NOT warn. A run SHALL print these warnings once every package is generated, a
caller being possibly in any of them, and SHALL print none of them when a
package failed, which may hold a caller. It SHALL warn only of the packages it
was given, and count only the calls in them. A package generated alone has no caller in another package: its
exported components warn. A call of a method
through an interface, one in a package without templates, one of another
module's package that the run does not generate and a struct changed through a
pointer are not seen: they do not by themselves keep a warning, and the
render's panic is what is left.

#### Scenario: A kit's pager
- **WHEN** a package with no URL state exports `Pager(p Signal[int], last int)`, which calls `p.Set(last)` in a statement and `p.Set(1)` in a handler, `GoPager`, the same written in Go, and `Outer`, which gives its parameter to the unexported `inner` and to the Go function `closeIt`, both of which set it
- **THEN** generation succeeds with one warning at each of these four render-time calls and none at the handler's; an unexported component that sets a `State` it is given has none, nor has an exported component of a package `main` (`internal/templgen` `TestRenderSetWarnings`, `testdata/renderset`)

#### Scenario: A package generated alone
- **WHEN** a run generates only `models`, whose exported `Dialogs(open Signal[bool])` calls `open.Set` while it renders
- **THEN** generation succeeds with the one warning at `models/models.templ:12:5`, naming `Dialogs` (`cmd/templstack` `TestSetCallersUnknown`, `testdata/setcallers`)

#### Scenario: A component that no other package calls
- **WHEN** a run generates `models` and `unused`, in either order, also with `app`, `machines` and `passes`, `unused` exporting `Alone`, which sets its parameter and that no package calls, and `Wrap`, which gives its parameter to `models.Dialogs` and that only its own package calls
- **THEN** generation succeeds with a warning at `unused/unused.templ:10:5`, naming `Alone`, and one at `unused/unused.templ:16:3`, reading `models.Dialogs(open) runs while the template renders, on a parameter of Wrap, …` and ending with the place of the `Set`, ` (it sets open at cmd/templstack/testdata/setcallers/models/models.templ:12:5)`, and none at the `Set` of `Dialogs`, which `Wrap` calls (`cmd/templstack` `TestSetCallersUnknown`)

#### Scenario: Calls that are checked
- **WHEN** a run generates `app` and `kit`, `app` giving `kit.Tell` a `State` (case `a State`), a `State` through a variable (`a State through a variable`), a `Snapshot` (`a Snapshot`) or a field of a struct that the template makes (`a field of a struct made here`), and giving the method `kit.Theme{}.Tell` a `State`
- **THEN** generation succeeds with no warning (`cmd/templstack` `TestSetJudgedCalls`)

#### Scenario: A call that cannot be followed
- **WHEN** the page of that run gives `kit.Tell` a field of a struct it was passed (`a field of a struct passed on`), an element of a slice (`an element`), the variable of a loop (`a variable of a loop`), what a helper returns (`what a helper returns`, `one of two results`), what a function literal called there returns (`what a function value returns`), or a `State` in one call and an element in another (`one followed and one not`)
- **THEN** generation succeeds with the warning at `kit/kit.templ:6:5`, of `Tell`, alone (`cmd/templstack` `TestSetJudgedCalls`)

#### Scenario: A signal passed on to the call
- **WHEN** the signal reaches `kit.Tell` through an unexported component or an unexported Go function that returns components, given a `State` (cases `through a component`, `through a function`) or an element (`not followed through a component`, `not followed through a function`), or through such a function that nothing calls (`a function nobody calls`)
- **THEN** the two with a `State` warn of nothing and the other three warn of `Tell` at `kit/kit.templ:6:5` (`cmd/templstack` `TestSetJudgedCalls`)

#### Scenario: Packages of several modules
- **WHEN** a run is given `kit` and packages of other modules that call `kit.Tell`, one in the directory `another`, read before `kit`, one in `later`, read after it, giving it a `State` or a `QueryFlag`
- **THEN** a `State` given in `another` leaves the warnings at `Tell` and at the method `Theme.Tell` of `kit`, and in `later` the method's alone; a `QueryFlag` in `another` leaves both warnings and the run succeeds, and in `later` it fails with `later/app.templ:14:3: kit.Tell(q) writes URL state`; with the `QueryFlag` in `another` and a `State` in `later` both warnings stand (`cmd/templstack` `TestSetCallersTwoModules`)

#### Scenario: URL state given where nothing is judged
- **WHEN** a function literal held in a map of the package, which nothing followed calls, gives `lib.Sections`, which gives it on to `kit.Tell`, a signal of `Query`, `QueryFlag` or a handle's `Use`, of `LocalStorage`, `SessionStorage`, `Memory` or a stored handle's `Use`, or a `State` or a `Snapshot`
- **THEN** generation succeeds, with the warning at `Tell` for each of the three of URL state and the four of stored state and none for the `State` and the `Snapshot` (`cmd/templstack` `TestSetURLStateNotJudged`)

#### Scenario: A setter held as a value
- **WHEN** beside a checked call, `kit.Tell` is held in a local or a package variable or given as an argument, or an unexported component or a Go function that gives its parameter to `kit.Tell` is held in a local, and the value is called with URL state, or `kit` itself holds `Tell` in an exported variable that `app` calls
- **THEN** generation succeeds with the warning at `Tell`; a component only called in parentheses is not held, and nothing is warned of `Tell` (`cmd/templstack` `TestSetHeldAsAValue`)

#### Scenario: A field of a struct given another value
- **WHEN** `kit.Tell` is given a field of a struct that is also assigned another struct, before or after its literal, one of two results, or the variable of a loop, a field of a struct parameter, also one assigned a literal, or the variable of a loop over signals
- **THEN** generation succeeds with the warning at `Tell`; a struct assigned a second literal warns of nothing (`cmd/templstack` `TestSetFieldOfAReassignedStruct`)

#### Scenario: Calls of a package the run was not given
- **WHEN** only `lib`, a package of the module, calls `kit.Tell`, with a `State`, and a run is given `kit` and `app`, which imports `lib`, or `lib` too
- **THEN** the first run warns at `Tell` and the second does not (`cmd/templstack` `TestSetCallersAsideDoNotCount`)

#### Scenario: An exported component that passes its parameter on
- **WHEN** the exported `lib.Wrap` gives its parameter to `kit.Tell`, and `app` calls `Wrap` with an element of a slice, or with a `State`
- **THEN** with the element the one warning stands at `lib/lib.templ:9:3`, `kit.Tell(p) runs while the template renders, …`, and none at `Tell`, and with the `State` there is none (`cmd/templstack` `TestSetExportedPasserKeepsItsWarning`)

#### Scenario: One Set reached through several exported components
- **WHEN** the exported `One` and `Two` of a package give their parameter to an unexported component that sets it, and `app` calls neither, `One` alone with a `State`, both with a `State` in `One` and an element in `Two`, both with a `State`, or both with a `QueryFlag`
- **THEN** the first three runs each give one warning, at the `Set` (`several/several.templ:14:5`), naming `One` when neither is called and `Two` in the other two; the fourth gives none; and the fifth fails at each of the two calls, `app/app.templ:14:3` and `app/app.templ:15:3` (`cmd/templstack` `TestSetThroughSeveralComponents`)

#### Scenario: A run with a failed package
- **WHEN** a run generates a package whose exported component sets its parameter and another that fails
- **THEN** the run fails with the error alone and prints no warning (`cmd/templstack` `TestSetCallersFailedRun`)

### Requirement: A shard does not set its arguments while it renders
A signal that a shard received as an argument, whatever its kind, SHALL NOT be
set while the shard renders: a request for the shard alone cannot change the
page's signal, so the shard would show one value and the page another, and the
page shown would depend on how it was reached. `templstack generate` SHALL
refuse a `Set` or `SetOptimistic` of a shard's own signal parameter that runs
while it renders, followed as URL state is, into other packages too
(requirement "A run follows a signal parameter into the other packages it
generates"), with `NAME sets an argument of the
shard SHARD while the shard renders: a request for the shard alone cannot change
the page's signal, and the two would show different values; LOCAL, or set the
signal in an event handler, or in the page before it places the shard`; when the
signal may be URL state too, the error of URL state stands alone, and for a
`Set` of a signal that may be stored state, that of stored state (requirement
"No template sets stored state while it renders"). A
`NewShard0` to `NewShard3` of a component of another package, one that is
followed, that sets a signal parameter while it renders, an instance of a generic component
included, SHALL be refused at the component,
`NAME` and `SHARD` both being the component as written, with
` (it sets PARAM at FILE:LINE:COL)` at the end. On the server
`Set` and `SetOptimistic` of such a signal SHALL panic with `rx.Signal.METHOD: an
argument of the shard "NAME", set while the shard renders: ` and the same text,
while the shard's content renders: placed in a page, and in a shard request,
which rebuilds the signal and is the only render of a shard placed with `Defer`
or `Lazy`. A `State` the shard declares SHALL still be set, and so SHALL the
page's signal outside the shard's content.

#### Scenario: The generator refuses it
- **WHEN** a shard whose arguments no key is given to sets them in statements, with `SetOptimistic`, through a Go function and through a component of the package, a second shard made of a function literal sets its argument, and the first also sets its own `State` and, in a handler, its arguments
- **THEN** each of the former is refused at its call and none of the latter (`internal/templgen` `TestErrors` case `urlstateset`, `testdata/errors/urlstateset/shard.templ`: `Counter`, `inside`; `handles.go`: `inline`)

#### Scenario: The server panics, in a page and in the shard's request
- **WHEN** a shard sets its argument in its function, in its render, or through a shard inside it, the argument being URL state or a `State`, and the shard is placed, placed with `Defer` or `Lazy`, and requested
- **THEN** the page that places it answers 500, the page that defers it 200 with the fallback, and the request 500, the log naming the shard (`ui` `TestShardSetsItsArgument`; `rx` `TestShardArgumentSetWhileRenderingPanics`)

#### Scenario: The page after a shard's panic
- **WHEN** a component around the shard recovers that panic and then sets the signal, a `State` of the page
- **THEN** the signal holds the value written (`ui` `TestShardArgumentReleasedAfterAPanic`)

#### Scenario: A shard that clamps into a local
- **WHEN** a page at `?p=99` places a shard that renders `min(p.Get(), 9)`, and the shard is requested with the value 99
- **THEN** both show the same content, and so for `?p=3` (`ui` `TestShardReadsItsURLState`)

#### Scenario: A shard of an instance of a generic component
- **WHEN** `ui.NewShard1` makes a shard of `gen.Dialogs[int]`, of another package, and one of `own[int]`, of its own, each component setting its argument while it renders
- **THEN** generation fails at `app/app.templ:9:39`, `gen.Dialogs[int] sets an argument of the shard …`, and at the `Set` of `own`, `app/app.templ:13:5` (`cmd/templstack` `TestSetShardOfAnInstance`)

#### Scenario: A component of another package
- **WHEN** the component `Results` of a shard gives its argument to `models.Dialogs`, which sets it while it renders, and `ui.NewShard1` makes a shard of `models.Dialogs` itself
- **THEN** generation fails at `refused/refused.templ:31:3` with `models.Dialogs(open) sets an argument of the shard Results while the shard renders: …` and at `refused/shards.go:10:47` with `models.Dialogs sets an argument of the shard models.Dialogs while the shard renders: …`, both ending with ` (it sets open at cmd/templstack/testdata/setcallers/models/models.templ:12:5)` (`cmd/templstack` `TestSetCallersRefused`, `testdata/setcallers/refused`)
