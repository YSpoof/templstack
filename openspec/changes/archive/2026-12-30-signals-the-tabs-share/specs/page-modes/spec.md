# Spec Delta

## MODIFIED Requirements

### Requirement: A csr=false page has no view and runs nothing that needs the runtime
The page check SHALL give a `csr=false` page no view and the verdict stop
`csr=false: the page loads no runtime`. The generator SHALL report, as an
error at its call, each construct of the page and of the components it calls,
each followed once, that only the runtime makes work: `State`, `LiveState`,
`Derived`, `LocalStorage`, `SessionStorage`, `Memory`, `Broadcast`, `Leader`,
`Snapshot`, `Effect`, `Keep`,
`Ref`, `ConfirmLeave`, `Bind`, `BindGroup`, `BindAt` and `BindField` of
package `rx`, any function of package `on`, a shard placed with `Defer` or
`Lazy`, and a shard declared with `ui.Live`, `ui.Every` or `ui.Debounce` placed
with `Component`, as `csr=false page: X needs the browser runtime, which this
page does not load`, X naming the construct (`on.Click`, `later.Defer`, `the
shard live, with Live, Every or Debounce,`). A component of the page's package
SHALL be reported at its own file and line. A component of another package of
the module that has such a construct, or calls a component that has one, in
that package or in a third, SHALL be reported at the call in the page as
`csr=false page: calls PKG.NAME, which uses X (at FILE:L:C): it needs the
browser runtime, which this page does not load`, the place relative to the
module's root. A component called by two `csr=false` pages SHALL be reported
once. The generator SHALL refuse what it cannot look into, as an error at the
call, since a handler there would never run: a shard whose declaration it
cannot read (built by a call, its options spread), as `csr=false page: the
options of the shard S cannot be read here: declare it as var S =
ui.NewShardN(NAME, fn, options…) so a page without the runtime can be
checked`; a call of a Go function that returns a component (`templ.Component`, or any
type that implements it: `templ.ComponentFunc`, a pointer to a named type with a
`Render` method), `templ.Attributes`, `templ.Attributer` or a type of package
`rx`, as
`csr=false page: F is written in Go and returns T, which a page without the
runtime cannot check: write it in the template, or remove csr=false`, also
when a component of another package calls it, as `calls PKG.NAME, which calls
F, which is written in Go and returns T (at FILE:L:C): a page without the
runtime cannot check it: write it in the template, or remove csr=false`.
Resources, `Query` read by `Get`, forms, `ui.Head`, `templ.Raw`, a shard placed
with `Component` and no words, a component of another package that needs
nothing, and a Go function that returns a plain value SHALL be no error, and
layouts SHALL not be checked.

#### Scenario: Constructs of the runtime
- **WHEN** a `csr=false` page declares `State`, writes `on.Click(...)` and `Keep()`, and places `later.Defer(nil)` and `live.Component()`, `live` declared with `ui.Every`
- **THEN** generation fails at each call with `csr=false page: State needs the browser runtime, which this page does not load`, and the same for `on.Click`, `Keep`, `later.Defer` and `the shard live, with Live, Every or Debounce,`

#### Scenario: A component of the page's package
- **WHEN** two `csr=false` pages call a component that declares `LocalStorage` and writes `Bind(v)`
- **THEN** each of the two calls is reported once, at the component's file and line

#### Scenario: What works without it
- **WHEN** a `csr=false` page reads `Query` with `Get`, reads a resource, calls `ui.Head` and places `later.Component()`
- **THEN** no error is reported for them, and `-explain` says `SSR, csr=false: no runtime`

#### Scenario: A component of another package
- **WHEN** a `csr=false` page calls `kit.Counter` (a handler of its own), `kit.Card` (which calls `Counter` of its package after plain markup), `kit.Mounted` (which calls `deep.Deep` of a third package, with `on.Mount`), `kit.Framed` (which calls `Badge`, written in Go and returning a `templ.Component`) and `kit.Plain` (plain markup and a component of a third package that needs nothing), in a run of the three packages and in a run of the page's alone
- **THEN** each of the first four calls is an error at its line, `csr=false page: calls kit.Counter, which uses State (at …/kit/kit.templ:18:10): it needs the browser runtime, which this page does not load` and its likes naming the construct and its place, and `kit.Plain` is no error

#### Scenario: A Go function that returns a component
- **WHEN** a `csr=false` page calls `kit.Badge()`, a function written in Go that returns a `templ.Component`, and `@templ.Raw("<i>raw</i>")`
- **THEN** generation fails at `kit.Badge` with `csr=false page: kit.Badge is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false`, and `templ.Raw` is no error

#### Scenario: A Go function that returns a concrete component
- **WHEN** a `csr=false` page calls a Go function that returns `templ.Component`, one that returns `templ.ComponentFunc`, one that returns a pointer to a named type with a `Render` method, and a template by name
- **THEN** the first three are each an error at their call, `csr=false page: iface is written in Go and returns templ.Component, which a page without the runtime cannot check: write it in the template, or remove csr=false`, and its likes naming `templ.ComponentFunc` and `*nojsgocalls.Card`, at 7:3, 14:3 and 21:3, and the template called by name is no error (`internal/templgen` `TestNoRuntimeGoCallsConcrete`)

#### Scenario: What a Go function returns
- **WHEN** a `csr=false` page calls Go functions that return `rx.Signal[int]`, `templ.Attributer` (also made by a function value), `templ.Attributes` and `templ.Component`, one that returns a string, and places a shard built by a function call and one declared with spread options
- **THEN** each of those but the string is an error at its call with the message above naming the function and the type, each shard with `csr=false page: the options of the shard built cannot be read here: declare it as var built = ui.NewShardN(NAME, fn, options…) so a page without the runtime can be checked`, and the string function is no error

#### Scenario: Broadcast and Leader
- **WHEN** a `csr=false` page declares `Broadcast`, and another `Leader`
- **THEN** generation fails at each with `csr=false page: Broadcast needs the browser runtime, which this page does not load`, and the same for `Leader` (`internal/templgen` `TestNoRuntimeRefused`, `testdata/gapsnojs/refused/broadcast.templ`, `leader.templ`)
