## MODIFIED Requirements

### Requirement: Handles of storage signals
`rx.NewMemory(key, initial)`, `rx.NewLocal(key, initial)` and
`rx.NewSession(key, initial)` SHALL return a `rx.Stored[T]`, declared once at
package level, whose `Use(ctx)` SHALL be the direct declaration of that kind,
key and initial value: `Memory(ctx, key, initial)`, `LocalStorage(ctx, key,
initial)` or `SessionStorage(ctx, key, initial)`. `Use` SHALL return the same
signal, with the same binding in its entry, as the direct call, and a render
that declares the key through a handle and a direct call SHALL be one signal
when they agree and SHALL panic as two direct calls that disagree. A
constructor SHALL check the key rule, the type and the size of its initial
value when the package starts, with the messages of the direct call under its
own name; a `Stored` no constructor made SHALL panic at `Use`.

#### Scenario: Use is the direct call
- **WHEN** a render declares the signal through `Use`, and another through the direct call of the same kind, key and initial
- **THEN** both entries are the same, and one render that declares both has one signal (`rx` `TestStoredUseIsTheDirectCall`)

#### Scenario: A handle and a direct call that disagree
- **WHEN** one render declares `NewMemory("playing", "").Use(ctx)` and `Memory(ctx, "playing", "x")`, in either order
- **THEN** the render panics with `Memory: key "playing" declared in this render with another type or initial value`, and likewise for `LocalStorage` and `SessionStorage` (`TestStoredUseIsTheDirectCall`)

#### Scenario: A constructor breaks the rules
- **WHEN** a package declares `rx.NewMemory("templstack:x", 0)`, `rx.NewLocal("", 0)`, `rx.NewSession("k", int64(1))`, `rx.NewLocal("m", map[string]int{})` or `rx.NewMemory("big", ` a text of 65536 bytes `)`
- **THEN** the package panics when it starts, with the message of the direct call under the name `NewMemory`, `NewLocal` or `NewSession` (`rx` `TestStoredConstructorChecks`)

#### Scenario: A zero handle
- **WHEN** a render calls `Use` on a `rx.Stored` no constructor made
- **THEN** the render panics at the key rule (`rx` `TestStoredZeroValue`)

#### Scenario: Every shape of a key
- **WHEN** `NewMemory`, `NewLocal` and `NewSession` get a key of 65 bytes, with a space, a slash, an accent or a newline, with a digit, a colon or a dot first, or starting with `templstack` in any case
- **THEN** each constructor panics at start with its own name and the key rule; keys of 64 bytes, `aZ09._:-`, `my-templstack` and `templ` do not (`rx` `TestStoredConstructorKeyShapes`)

#### Scenario: Use twice in one render
- **WHEN** one render calls `Use` twice for one handle
- **THEN** it declares two signals of one key without a panic, their entries differ in the id alone, and a direct declaration of the key with another initial value still panics (`rx` `TestStoredUseTwice`)

### Requirement: Handles in the generator
The generator SHALL read the declaration of a handle that a template uses
with `Use`, of the page's own package or of another package of the module, and
a page's view SHALL declare it with the `b.stored` entry the direct call writes
for that kind, key, type and initial value, so that whatever reads the direct
call's signal (a `Derived`, a block, a handler, a component's argument)
reads the handle's. The initial value SHALL be a constant or a literal built
of constants, written from the declaring package's own source; any other
(a call, a variable) SHALL be a generation error at the use. A handle read
otherwise than by `Use` SHALL stop the page as any package variable does. `Use` inside a block SHALL stop the page as a declaration there does.

#### Scenario: A handle and the direct call write one declaration
- **WHEN** one page declares `kit.Playing.Use(ctx)` and another `Memory(ctx, "playing", "")`, `kit.Playing` being `rx.NewMemory("playing", "")`
- **THEN** their views write the same `b.stored` line, byte for byte, and the pages that use a handle of another package, of their own package, a literal initial (`[]string{"new", Silence}`) or a handle in a component all have views (`internal/templgen` `TestSharedStateViews`, `testdata/sharedstate/views.js.golden`)

#### Scenario: An initial value the view cannot write
- **WHEN** a handle is `rx.NewMemory("k", strings.ToUpper("x"))` or `rx.NewLocal("k", base)` for a variable `base`
- **THEN** generation reports at each use `the initial value of the handle at PLACE is not a constant or a literal built of constants, which a page's view writes as the server renders it: declare the handle with one, such as "", 0, false or []string{}, and set the value in an event handler or an Effect` (`TestErrors/storedinitial`)

#### Scenario: The handle read otherwise
- **WHEN** a page reads `kit.Playing` as a value, or a handle of its own package in an expression
- **THEN** the page has no view, its stop naming the selector or the unexported field (`TestSharedStateViews`, pages `Bare` and `BareOwn`)

#### Scenario: Inside a block
- **WHEN** a page uses `kit.Playing.Use(ctx)` inside an `if` over state
- **THEN** the page has no view, its stop naming `Memory` and saying to declare it at page level (`TestSharedStateViews`, page `Late`)

#### Scenario: Shapes of a declaration
- **WHEN** pages use handles declared as `var NAME = rx.NewMemory(KEY, INITIAL)`, as the one assignment of a variable declared without a value among the top-level statements of a `func init`, as the result of a function call, as a copy of another handle, assigned inside an `if` of `init`, declared with a value and assigned again, passed by address, left at its zero value, the field of a package variable, the first of two handles one call makes, or declared inside a template
- **THEN** the first two have views and every other page has none, its stop saying the generator cannot read the handle's declaration, or for a handle declared in a template naming `NewMemory` (`internal/templgen` `TestStoredHandleReads`)

#### Scenario: Use twice in one template
- **WHEN** a template calls `Use` twice for one handle
- **THEN** its view writes two `b.stored` declarations of the key, byte for byte what two direct calls write (`internal/templgen` `TestStoredUsedTwice`)

#### Scenario: A handle of another module
- **WHEN** a page uses a handle declared in another module, as the rule asks
- **THEN** the page has no view, its stop saying the generator cannot read the declaration (`internal/templgen` `TestStoredHandleOtherModule`)

### Requirement: Handles and direct calls of one key agree across the module
A handle and a direct call of its kind and key whose type or initial value
disagree, in any page of the module, SHALL be a generation error at the
declaration that disagrees with the first of the key (a handle's, once one is
seen), naming that one's place. Two direct calls of one key that
disagree SHALL NOT be a generation error: the render that declares both
refuses them.

#### Scenario: A direct call that disagrees with a handle
- **WHEN** a page declares `Memory(ctx, "playing", "b")` and `SessionStorage(ctx, "size", "0")` for handles `NewMemory("playing", "a")` and `NewSession("size", 0)`, and another declares `Memory(ctx, "playing", "a")`
- **THEN** generation reports `Memory key "playing" declared here with another type or initial value than at PLACE; every declaration of a key must agree, in every page of the module`, and the same for `SessionStorage` and `"size"`, and nothing for the declaration that agrees (`TestErrors/storeddisagree`)

#### Scenario: Two direct calls that disagree
- **WHEN** two pages declare `LocalStorage(ctx, "theme", "light")` and `LocalStorage(ctx, "theme", "dark")`
- **THEN** generation reports nothing for them (`TestErrors/storeddisagree`)

#### Scenario: Equal values spelled differently
- **WHEN** declarations of one key give struct literals of equal values, positional against keyed, or with zero fields written or left out
- **THEN** they agree and generation reports nothing (`internal/templgen` `TestStoredAgreementComparesValues`)

#### Scenario: Across route trees
- **WHEN** the layout of one route tree and a page of another use one handle, generated one after the other by one run
- **THEN** neither is an error and the page has a view declaring the key (`internal/templgen` `TestStoredHandleAcrossRouteTrees`)

#### Scenario: A disagreeing direct call in a third tree
- **WHEN** a page of a third tree declares the handle's key directly with another initial value
- **THEN** generation reports the later declaration, naming the earlier, whichever tree is generated first (`internal/templgen` `TestStoredHandleDisagreesAcrossRouteTrees`)
