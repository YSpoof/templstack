# Spec Delta

## MODIFIED Requirements

### Requirement: Keys of URL state
A key SHALL be a constant string of an ASCII letter followed by ASCII
letters, digits, `-`, `_` and `.`, at most 32 bytes, by the same rule in the
generator, the render and the browser, pinned in one shared table. One render
SHALL declare a key at most once, counting `Query` and `QueryFlag` together;
a second declaration SHALL fail the render with a message that names the
key and the way to share it, one handle (requirement "A layout and its pages
share a key through one handle"), whose every `Use` in a render is the key's
one declaration.

`templstack generate` SHALL refuse a template that evaluates two declarations
of one constant key of one kind, each exactly once and unconditionally, with
`NAME declares the key "k" a second time in this render (first by NAME at
LINE:COLUMN), where the server panics: declare it once and pass the signal, or
share it through one handle: var H = rx.CTOR at package level, and H.Use(ctx) in
each template`, at the second declaration, `CTOR` being the constructor of the
handle of the second declaration's kind (requirement "A layout and its pages
share a key through one handle"). Two uses of one handle are one declaration and
are not refused against each other. `Query` and `QueryFlag` are one kind and `Snapshot` is
another, so a `Query` and a `Snapshot` of one key are not refused; a storage
signal (`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader`)
never is, its declarations
of a key being one signal. A declaration is evaluated by the template where it
is declared (`{{ a := Query(ctx, "k", 1) }}`) or written where it is used
(`@shown(Query(ctx, "k", 1))`), in Go's order of evaluation, and by a template
of the same package it renders there, `@filter()`, which `NAME` then names as
`@filter (its Query)`: also one of another file of the package, a generic one,
one that renders the first again and one whose argument is the declaration. A
template nothing renders is refused too. A declaration in the two branches
of an `if` or `switch` is not refused, as one runs. The check does not follow
a declaration the render may not evaluate (in a branch beside one outside it,
in a loop, in the children of a component, in a function literal, on the right
of `&&` or `||`, in a callee that declares conditionally), a component value
rendered twice, a template given as an argument or a method template: the
server alone refuses such a key when both declarations run.

The scan of a template SHALL stop where it ends the render unconditionally,
written at its top level: `@ui.Fail`, `@ui.Redirect`, `@ui.Moved`, or a template
of the package that does; a second declaration after it is not refused.
`@ui.NotFound`, which renders on, and an end inside an `if` do not stop it.

#### Scenario: Reserved form
- **WHEN** a template declares `Query(ctx, "_form", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Key declared twice
- **WHEN** a layout and its page both declare `Query(ctx, "q", "")`
- **THEN** the render fails with a message naming `q`

#### Scenario: A flag and a value on one key
- **WHEN** a page declares `Query(ctx, "add", "")` and `QueryFlag(ctx, "add")`
- **THEN** the render fails with a message naming `add`

#### Scenario: Declared twice in one template
- **WHEN** a template declares `{{ a := Query(ctx, "k", 1) }}` and `{{ b := Query(ctx, "k", 1) }}`, another writes `@shown(Query(ctx, "i", 1))` twice, and another declares `a` and then writes `@shown(Query(ctx, "m", 1))` of the same key
- **THEN** generation fails at the second declaration of each: `page.templ:13:10: Query declares the key "k" a second time in this render (first by Query at 12:10), where the server panics: declare it once and pass the signal, or share it through one handle: var H = rx.NewQueryState(KEY, INITIAL) at package level, and H.Use(ctx) in each template`, and likewise `21:9` (first at `20:9`) and `28:9` (first at `26:10`), nothing rendering these templates (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `Declared`, `Inline`, `Mixed`)

#### Scenario: A flag and a value on one key, a snapshot twice
- **WHEN** a template declares `Query(ctx, "f", false)` and `QueryFlag(ctx, "f")`, and another declares `Snapshot(ctx, "d", 1)` and writes `Snapshot(ctx, "d", 1)` where it is used
- **THEN** generation fails at the second of each: `page.templ:34:10: QueryFlag declares the key "f" a second time in this render (first by Query at 33:10)` and `page.templ:43:9: Snapshot declares the key "d" a second time in this render (first by Snapshot at 41:10)`, each with the way out (`internal/templgen` `TestKeyDeclaredTwice`: `Kinds`, `Snapshots`)

#### Scenario: Through a template it renders
- **WHEN** a template renders `@filter()` twice, a template declares `Query(ctx, "tag", "")` and then renders `@filter()`, a template renders `@outer()`, which renders `@filter()`, and then `@filter()`, where `filter` declares `Query(ctx, "tag", "")`
- **THEN** generation fails at the second call of each, `page.templ:49:3: @filter (its Query) declares the key "tag" a second time in this render (first by @filter (its Query) at 48:3)`, `56:3` (first by `Query` at `54:10`) and `62:3` (first by `@outer (its Query)` at `61:3`) (`internal/templgen` `TestKeyDeclaredTwice`: `Called`, `CalledAfter`, `Deep`)

#### Scenario: A template of another file, a generic one, an argument, a cycle
- **WHEN** a template renders `@far()`, declared in another file of the package, twice, a template renders the generic `@gen[int](1)` and `@gen(2)`, a template gives `Query(ctx, "arg", 1)` as the argument of `@withKey(...)`, which declares the same key, and templates `ping` and `pong` render each other unconditionally, `pong` declaring `Query(ctx, "pong", 1)`
- **THEN** generation fails with `page.templ:124:3: @far (its Query) ...` (first at `123:3`), `138:3: @gen (its Query) ...` (first at `137:3`), `144:3: @withKey (its Query) ...` (first by `Query` at `144:11`) and `217:3: @ping (its Query) ...` (first by `Query` at `216:9`) (`internal/templgen` `TestKeyDeclaredTwice`: `Far`, `Generic`, `Argument`, `Cycle`)

#### Scenario: Declarations that are not refused
- **WHEN** a template declares `Query(ctx, "x", 1)` and `Query(ctx, "y", 1)`, `Query(ctx, "s", 1)` and `Snapshot(ctx, "s", 1)`, `LocalStorage(ctx, "l", 1)` twice, and one key in each branch of an `if`/`else` and of a `switch`
- **THEN** generation reports no error for any of them (`internal/templgen` `TestKeyDeclaredTwice`, `testdata/keytwice/page.templ`: `DifferentKeys`, `KindsApart`, `Stored`, `Branches`)

#### Scenario: The render ends between two declarations
- **WHEN** a template declares `Query(ctx, "early", 1)`, writes `@ui.Redirect("/")` and declares it again, the same with `@ui.Fail(404)` and with `@ui.Moved("/")`, and with `@guard()`, a template that writes `@ui.Redirect("/login")`
- **THEN** generation reports no error for any of them (`internal/templgen` `TestKeyDeclaredTwice`: `Early`, `EarlyFail`, `EarlyMoved`, `EarlyCallee`)

#### Scenario: A render that goes on
- **WHEN** a template declares `Query(ctx, "nf", 1)`, writes `@ui.NotFound(nil)` and declares it again, and another declares `Query(ctx, "maybeEnd", 1)`, writes `@ui.Redirect("/")` inside an `if on` and declares it again
- **THEN** generation fails at the second declaration of each, `page.templ:297:9` (first at `295:9`) and `307:9` (first at `303:9`) (`internal/templgen` `TestKeyDeclaredTwice`: `NotFoundGoesOn`, `EarlyIf`)

### Requirement: The generator warns of an exported component that sets its parameter
`templstack generate` SHALL warn at each `Set` or `SetOptimistic` that runs
while a component renders and whose signal may be a parameter of an exported
component, or of an exported Go function that returns a `templ.Component`, of a
package other than `main`, unless the call is refused, or other packages of the
run call that component and each of those calls is checked: a caller that is not
known may give URL state, stored state, a leader signal or an argument of a
shard, and that render panics. A
call is checked when each signal it gives to a parameter that is set is followed
to where a function of package `rx` makes it, one that declares neither
URL state nor stored state (`LocalStorage`, `SessionStorage`, `Memory`,
`Broadcast`, `Leader`, a handle's `Use`), through variables, the fields of a struct made where it is read and the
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
state, stored state, a leader signal or an argument of a shard fails the render
(a panic); ` with the two ways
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
- **WHEN** a function literal held in a map of the package, which nothing followed calls, gives `lib.Sections`, which gives it on to `kit.Tell`, a signal of `Query`, `QueryFlag` or a handle's `Use`, of `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader` or a stored handle's `Use`, or a `State` or a `Snapshot`
- **THEN** generation succeeds, with the warning at `Tell` for each of the three of URL state and the six of stored state and none for the `State` and the `Snapshot` (`cmd/templstack` `TestSetURLStateNotJudged`)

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

### Requirement: No template sets stored state while it renders
`templstack generate` SHALL refuse each call of `Set` of a signal of stored
state (`LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, a handle's
`Use`) that runs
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

A leader signal (`Leader`) is stored state that no code may set: each `Set` of
one, in a handler too, SHALL be refused with the words of `storage-signals`, "A
leader signal is read-only", which stand in place of the error above.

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

#### Scenario: A broadcast and a leader signal given to another package
- **WHEN** a page of `app` gives `kit.Tell`, which sets its parameter, a `Broadcast` or a `Leader` signal, a `Leader` signal through a component of its own, or a Go function of `app` that returns `[]templ.Component` gives either to `lib.Sections`
- **THEN** generation fails at the call, as `kit.Tell(b) writes stored state` and `kit.Tell(l) writes a leader signal` (`cmd/templstack` `TestSetStoredStateAbroad`, cases `Broadcast`, `Leader`, `Leader through a component`; `TestSetInAGoFunction`, cases `a broadcast signal`, `a leader signal`)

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
state SHALL stand instead, when it is a leader signal, that of the leader
(`storage-signals`, "A leader signal is read-only"), and when it is an argument
of a shard, that of the argument. A handler, an `Effect`'s function and a function literal that no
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
