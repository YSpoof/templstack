# Spec Delta

## ADDED Requirements

### Requirement: A shard is a handle of a component's form
A component that reads a shard (`ui.NewShard0` to `ui.NewShard3`) declared as a
package variable of its own package, unexported or not, SHALL take it as a
hidden parameter of its browser form, as it takes a procedure or a resource,
and `Refresh` in a handler, `Pending()` and `Failed()` SHALL be read from it. A
shard passed to a component as an argument (`busy(results)`, a parameter of type
`ui.Shard1[...]`) SHALL be a handle the callee reads in turn. A block or a view
SHALL pass a shard of its own package by the name its declaration gives
(`var results = ui.NewShard1("pkg.results", Results)`, or `rows = ui.NewShard1(...)`
assigned once in a `func init`), not by its variable: the file's `init`, which
registers a view, may run before the `init` that assigns a shard whose component
refers to it. On the wire a shard SHALL be its name, and the browser SHALL reach
every instance of the shard on the page by it, the islands a view placed
included. A component of another package that reads
its own package's unexported shard SHALL be passed it by the registry its
package's forms file fills (`RegisterHandles`), which holds the shard's name for
the same reason. A block or a view that holds a shard whose declaration the generator
cannot read (one made by a function) SHALL stop with `holds the shard X, whose
declaration the generator cannot read: declare it in its package as var X =
ui.NewShardN("name", Component, options), or assign it so once in a func init`.

#### Scenario: Handles in a block
- **WHEN** a block reads `panelShard.Pending()` and `Failed()`, calls `panelShard.Refresh()` and `laterShard.Refresh()` in a handler, passes `panelShard` to `shardBusy` and calls `shardSpinner`, which reads it as a hidden handle
- **THEN** the block builds and its markup and signals equal the server's (`internal/coherence/blocks` `TestBlocksCoherence`, cases `ShardHandles`)

#### Scenario: A block inside a view
- **WHEN** the page `Blocked` has a block that reads `results.Failed()`
- **THEN** the page has a view with no stop (`internal/templgen` `TestShardHandles`)

#### Scenario: A shard made by a function
- **WHEN** a page reads `wrapped.Failed()`, `wrapped` being `makeShard()`
- **THEN** its view stops with the message above, at the place of the read (`internal/templgen` `TestShardHandles`)

### Requirement: Function values as component arguments
A block or a view SHALL accept, as the argument of a component's parameter of a
function type (`link func(page int) string`), a function of the module named by
itself, a function literal, or a function parameter of the component around the
call passed on (`transpile.FuncValue` translates it). The caller SHALL pass the
translated function applied to its captures, and the component's form SHALL call
its parameter as a local, in a loop too. A capture of a literal SHALL be a value
of the browser's own render (the page's values and state): a function value
SHALL never cross the wire, so one that a block would capture (a block of the
callee reading the parameter), a view's parameter or handle would carry, or a
marker's expression would hold SHALL stop the block or the view with `capturing
link of type func(page int) string is not supported in a reactive expression; a
function reaches the browser only where the browser renders the template
(docs/pageviews.md): elsewhere pass its result, as link(p), computed where the
server renders`. A call that stops this way in a component of another package
SHALL name it (`calls kit.Toggled, whose body has an expression the browser
cannot run: ...`).

#### Scenario: A function in a block and in a view
- **WHEN** a block passes `pageLink`, a literal over a local and a literal over the URL state to `Pager`, and a literal that `Framed` passes on to `Pager`, which calls it in a loop
- **THEN** the block builds, the browser's markup equals the server's with and without the URL state, and the view of the page that does the same has no stop (`internal/coherence/blocks` `TestBlocksCoherence`, cases `FuncArgs`; `internal/coherence/pages` `TestPagesCoherence`, pages `/funcargs` and `/funcargs?page=4`; `internal/templgen` `TestFuncArgs`)

#### Scenario: A function a block would capture
- **WHEN** a page calls `kit.Toggled(pageLink)`, whose block reads `link(1)` under a state
- **THEN** the page's view stops with the message above, naming `kit.Toggled` and the place in the callee (`internal/templgen` `TestFuncArgs`)

### Requirement: A component reads another package's exported handle
A component that reads an exported procedure, stream, form, resource or shard of
another package (`kit.Rename`, `kit.Feed`) SHALL take it as a hidden parameter
of its form, as a handle of its own package. Every caller, a block or a view of
any package, SHALL pass it by its variable through an import of that package of
the generated code's own (`templstackh0`, written only where the code names it;
a file that does not import the package imports it): an exported variable is
visible everywhere and set by its package's `init` before the caller's. The
package of the component SHALL list such a handle, by its qualified name, in the
registry its forms file fills (`RegisterHandles`), shards among them. A caller
behind a middleware that guards code of the callee's package SHALL stay refused
as for any handle.

#### Scenario: A view of another package, and of the component's own
- **WHEN** `Home` calls `page.Renamer` and `page.Watcher`, which read `kit.Rename` and `kit.Feed`, and `page.Local`, in a file of `page` that does not import `kit`, calls `Renamer`
- **THEN** the view of `Home` is registered with `templstackh0.Rename, templstackh0.Feed` and that of `Local` with `templstackh0.Rename`, each with an import of `kit` of the generated file's own, and every package's generated Go type-checks (`internal/templgen` `TestForeignHandles`)

#### Scenario: Rendered in the browser
- **WHEN** the case page `/foreignhandles` renders on the server and its view in the browser
- **THEN** each page region, with the state identities, equals the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/foreignhandles`)

#### Scenario: A guarded callee
- **WHEN** a page of `public` calls `reader.Busy`, whose package is behind the middleware of `admin`
- **THEN** its view stops with `calls reader.Busy, whose expressions are behind the middleware of ...admin, which is not the code group of the page's view` (`internal/templgen` `TestForeignHandles`)

### Requirement: A struct of components written at a call builds
A component's parameter of a struct type that holds components among its fields
SHALL take a struct literal written at the call of a block or a view
(`@Modal(ModalOptions{Title: "t", Actions: Buttons(), Footer: templ.NopComponent})`),
every component field given, in any order, a component call or
`templ.NopComponent`, the value fields translated as the translator makes a
struct; a value field left out SHALL be filled with its zero (`transpile.ZeroValue`:
`0n`, `""`, `({X: 0n, Tags: []})` for a struct, a map refused). The callee SHALL
render a component field (`@o.Actions`), pass it or the whole struct on, and read
its value fields. Such a struct SHALL never cross the wire: it SHALL be rendered
only where it was built. A block or a view SHALL stop at a call that leaves a
component field out (`builds kit.ModalOptions without Actions, a component it
holds: give every component field at the call`), at a struct built in a variable
and passed (the translator's refusal of the composite literal with the field
`ModalOptions.Actions of type templ.Component`) and at a callee that compares a
part with `nil` (`calls kit.Checked, whose body has an expression the browser
cannot run: capturing o.Actions of type templ.Component is not supported in a
reactive expression; read a field of it, or pass a value, a signal, a form, a
procedure, a shard or an element reference`). A struct holding components passed
other than as a literal at the call, one with an embedded or unexported field,
and one with a value field of a type the browser cannot hold SHALL stop with
`passes opts, a struct holding components, which the browser builds only at the
call: write the struct literal in the call, as kit.ModalOptions{...}`, `passes a
T, a struct holding components with an embedded or unexported field: give the
component a struct of exported fields` and `builds T, whose field F has a type
the browser cannot hold: give the component a struct of values and components`.
A `templ.Component` in a field of any other struct SHALL stop as before.

#### Scenario: Options built at the calls
- **WHEN** a page and a block build `kit.ModalOptions` at their calls of `kit.Modal`, with component calls and `templ.NopComponent`, which `Modal` renders as `@o.Actions`, passes to `frame` and passes on whole to `footer`
- **THEN** the page's view and the block build, and the browser's markup equals the server's (`internal/templgen` `TestStructComponents`; `internal/coherence/blocks` `TestBlocksCoherence`, cases `StructComponents`; `internal/coherence/pages` `TestPagesCoherence`, page `/structs`)

#### Scenario: The stops
- **WHEN** a page leaves `Actions` out, builds the options in a variable, or calls `kit.Checked`, which compares `o.Actions` with `nil`
- **THEN** each page's view stops with its message above (`internal/templgen` `TestStructComponents`)

#### Scenario: The zero of a value type
- **WHEN** `ZeroValue` is asked for `int`, `string`, a struct of an `int` and a `[]string`, and a map
- **THEN** it returns `0n`, `""` and `({X: 0n, Tags: []})`, and refuses the map (`internal/transpile` `TestZeroValue`)

## MODIFIED Requirements

### Requirement: Generic components
A call of a generic component of the module, in the package or in another,
SHALL have one verdict whether its type arguments are inferred or written,
and SHALL build when the component's body builds, with one form for every
type argument: JavaScript has no types. A parameter or a local whose type
holds a type parameter SHALL only be passed on, as it is, to a component's
argument; any other use of it, the text of a value, its translation or its
descriptor, SHALL stop every call at the body (`reads v of type T, which
holds a type parameter: a generic component may only pass such values on to a
component`), for a component of another package with the call's text as
written (`calls kit.Boxed[int], whose body reads ...`). A `ui.Form[T]` SHALL
be the exception: a generic component SHALL read `Error`, `Pending` and
`Failed` of it and spread `Attrs` and `ErrorFor`, since what the builder writes
for them depends on the form's name and errors, not on `T`, so one form serves
every `T`. `Values` of such a form yields a `T` and SHALL stop as any other use,
and a spread of `Field` SHALL stop with `spreads f.Field(name) of ui.Form[T], a
form whose type holds a type parameter: the input's kind depends on the field's
type, which a generic component does not know; spread the field in a component
of the form's own type`.

#### Scenario: Calls that build
- **WHEN** a block calls `@tag("a", 1)`, `@tag[string]("b", "x")`, `@kit.Tag("c", 1)`, `@kit.Tag[string]("d", "x")` and a component that passes its value on
- **THEN** the block is built, with no warning, and its browser render equals the server's for `Generics`

#### Scenario: A body that reads the value
- **WHEN** a block calls `@boxed(1)`, `@boxed[int](1)`, `@kit.Boxed(1)` or `@kit.Boxed[int](1)`, whose body writes `fmt.Sprint(v)`
- **THEN** each call stops with the type parameter's text and the place of the body, the calls of another package naming `kit.Boxed` or `kit.Boxed[int]`

#### Scenario: A field helper over two form types
- **WHEN** `OptionsField[T]` reads `f.Error`, `f.ErrorFor`, `f.Pending` and `f.Failed` and a page uses it with forms of two types, one after a failed submission of each
- **THEN** the page has a view and each page region equals the server's (`internal/templgen` `TestGenericForms`; `internal/coherence/pages` `TestPagesCoherence`, page `/genericforms` and its two failed submissions)

#### Scenario: Field and Values
- **WHEN** `InputField[T]` spreads `f.Field(name)` and `ValuesField[T]` reads `f.Values(initial)`
- **THEN** each page's view stops with the message above, `Values` with `reads f of type ui.Form[T], which holds a type parameter: ...` (`internal/templgen` `TestGenericForms`)
