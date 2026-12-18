## MODIFIED Requirements

### Requirement: An ARIA state written without a value is warned
An attribute whose name starts with `aria-`, in any letter case, written
`aria-NAME?={ ... }` SHALL be a warning at the position of its name, also
inside a conditional attribute: `aria-NAME?={ ... } writes aria-NAME with no
value, which assistive technology reads as false: write aria-NAME={
strconv.FormatBool(...) }`. Generation SHALL still succeed. The warning SHALL
read only that form: an attribute written bare and a `templ.Attributes`
spread SHALL NOT be warned. An `aria-*`
attribute written with a value, and a boolean HTML attribute written with
`?=`, SHALL NOT be warned.

#### Scenario: Attributes written with ?=
- **WHEN** a template writes `<p aria-busy?={ true }>`, or `<p aria-current?={ true } aria-hidden?={ false }>`, or `<p ARIA-Disabled?={ true }>`, or `aria-expanded?={ true }` inside an `if` of the opening tag
- **THEN** generation succeeds with one warning per attribute at its name, as `page.templ:8:5: aria-busy?={ ... } writes aria-busy with no value, which assistive technology reads as false: write aria-busy={ strconv.FormatBool(...) }`, the second of two at its own column (`internal/templgen` `TestAriaStateWithoutValue`)

#### Scenario: A value, and a boolean attribute
- **WHEN** a template writes `aria-busy={ strconv.FormatBool(true) }`, `aria-current="page"`, `hidden?={ true }` and `disabled?={ false }`
- **THEN** generation gives no warning (`TestAriaStateWithoutValue`)

#### Scenario: In a page's view
- **WHEN** a page writes `<b aria-busy?={ results.Pending() }>` beside bindings of `aria-current` and `aria-busy` with a value
- **THEN** generation succeeds with the warning at the `?=` attribute alone, and the other attributes are bindings (`internal/templgen` `TestAriaStates`)

#### Scenario: Known limit: other ways to write a state without a value
- **WHEN** a template writes `aria-hidden` bare (also `ARIA-Hidden`, and beside `aria-label="x"`), or spreads `templ.Attributes{"aria-busy": true}...` or a variable of such attributes, also inside a condition
- **THEN** generation succeeds with no warning: the warning reads the constant name of a `?=` attribute and nothing else. This limit is pinned, not promised: a test fails the day a warning lifts it (`internal/templgen` `TestAriaStateKnownLimits`)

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
