# storage-signals Specification

## Purpose

Lets a page keep state in the browser's localStorage or sessionStorage as
signals of package rx: the server renders the initial value, the browser
shows and writes the stored one, and the value reaches the server only as an
ordinary argument of a shard or a procedure.

## Requirements

### Requirement: Declaring storage signals
`LocalStorage(ctx, key, initial)` and `SessionStorage(ctx, key, initial)`
SHALL return a signal of the render, of any type that travels, used like a
signal of `State`, whose value lives in the browser's `localStorage` or
`sessionStorage` under `key`. The server SHALL render `initial` and SHALL
NOT receive the stored value with the page request.

#### Scenario: Favourites
- **WHEN** a component declares `{{ favs := LocalStorage(ctx, "te2:favorites", []string{}) }}` and renders a marker reading it
- **THEN** the page's HTML shows the state of `[]string{}`, and the browser shows the stored value once bound

#### Scenario: Type that cannot travel
- **WHEN** a render declares `LocalStorage(ctx, "k", map[string]int{})`
- **THEN** the render fails with a message naming the function and the key

### Requirement: Keys of storage signals
A key SHALL be a string of an ASCII letter followed by ASCII letters,
digits, `.`, `_`, `-` and `:`, at most 64 bytes, whose lowercase form does
not start with `templstack`, by the same rule in the generator, the render
and the browser, pinned in one shared table. A constant key SHALL be checked
at generation. The key SHALL be used in storage exactly as written.

#### Scenario: Non-constant key
- **WHEN** a template declares `LocalStorage(ctx, prefix+"favs", 0)`
- **THEN** generation succeeds and the key is checked at render

#### Scenario: Reserved prefix
- **WHEN** a template declares `SessionStorage(ctx, "TemplStack.x", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Declared in a shard component
- **WHEN** a shard component declares `LocalStorage(ctx, "cart", []string{})`
- **THEN** generation succeeds

### Requirement: One signal per key
Every declaration of one storage area and key in a page SHALL be one signal
in the browser: a change through any of them SHALL show in all. Within one
render the declarations SHALL agree on type and initial value, or the render
SHALL fail naming the key; across renders (a shard answer) a declaration
that disagrees SHALL be reported once and SHALL work in memory from its
initial value.

#### Scenario: Hearts of one listing
- **WHEN** 100 cards each declare `LocalStorage(ctx, "te2:favorites", []string{})` and one heart adds an id
- **THEN** every heart reading that id shows it

#### Scenario: Disagreeing declarations
- **WHEN** one render declares `LocalStorage(ctx, "n", 0)` and `LocalStorage(ctx, "n", 1)`
- **THEN** the render fails with a message naming `n`

#### Scenario: Shard answer that re-declares a key
- **WHEN** a shard rendered again declares its storage signal with the same key and initial
- **THEN** its bindings read the page's signal, and the shard asks once

#### Scenario: Shard answer with another initial
- **WHEN** a shard rendered again declares `LocalStorage(ctx, "draft:"+id, body)` after `body` changed
- **THEN** it is reported once, its copy shows the new initial in memory, the page's signal and storage keep their value, and the shard asks once

### Requirement: Storage format
A value SHALL be written as the JSON text of its wire encoding: a slice of
strings as a plain array, a string and a bool as plain JSON, an `int` and a
`float64` as a string, a struct as an object of exactly its fields. Text that
is missing, not JSON, not of the type, or longer than 65536 characters SHALL
read as `initial` and the key SHALL stay untouched until the next write.

#### Scenario: Data written before templstack
- **WHEN** `localStorage` holds `["a","b"]` under `te2:favorites`
- **THEN** the signal of type `[]string` holds `a` and `b`

#### Scenario: Malformed text
- **WHEN** the key holds `{bad` and the signal is then set to `["x"]`
- **THEN** the page shows `initial` until the write, and the key holds `["x"]` after it

### Requirement: Read when the page is bound
The browser SHALL read every storage signal when the first binding that
reads it is bound, before deferred or lazy shards load. Every
binding that reads one SHALL write on its first run, text, attributes,
classes and styles alike, save a value that none of the options of a
`select` holds: that SHALL NOT be written into the `select` as the page starts,
so an option the browser restored or the visitor chose stays, while the
binding's `value` attribute is written (`browser-runtime`, "Form field bindings
start from the signal"). After each page is bound the runtime SHALL
set `data-templstack-stored` on `<html>`.

#### Scenario: No flash after bind
- **WHEN** the stored value differs from `initial` and the page is bound
- **THEN** every binding reading the signal already shows the stored value, and `<html>` carries `data-templstack-stored`

#### Scenario: Deferred shard
- **WHEN** a shard placed with `Defer` takes the signal as an argument
- **THEN** its first request carries the stored value

#### Scenario: A stored value no option holds
- **WHEN** a select's `value` is bound one way to a storage signal whose stored value `z` none of its options holds, and the page is bound
- **THEN** the select keeps the option the server's page shows and its `value` attribute holds `z` (`browser` `boundSelect.test.mjs`, "as the page starts, a select bound one way whose options hold none of the value is left alone"; `browser/e2e` `TestBoundSelectKeepsItsSignalInTheBrowser`, cases `oneWayStored`, `oneWayStoredMarked`)

### Requirement: Writes to storage
A change of the signal SHALL be written to its storage: a value whose
encoding equals `initial`'s SHALL remove the key, text longer than 65536
characters SHALL NOT be written and SHALL be reported once, an unchanged
value SHALL write nothing. Only the signal's value SHALL be written, never
an optimistic value shown in its place.

#### Scenario: Back to initial
- **WHEN** a handler runs `favs.Set([]string{})` with initial `[]string{}`
- **THEN** the key is removed from storage

#### Scenario: Optimistic value
- **WHEN** a handler shows an optimistic value of the signal
- **THEN** storage keeps the signal's value

### Requirement: Changes from other tabs and the back-forward cache
A `storage` event of the same area and key SHALL set the signal from its new
value without writing it back; a removed key or a cleared area SHALL set
`initial`. A page shown again from the back-forward cache SHALL read every
key again.

#### Scenario: Second tab
- **WHEN** two tabs show a heart of id `7` and one adds it
- **THEN** the other tab's heart shows it, and that tab writes nothing

#### Scenario: Cleared storage
- **WHEN** another tab clears `localStorage`
- **THEN** every local storage signal of the page holds its initial value

### Requirement: Storage that is unavailable
When the browser blocks a storage area or refuses a write, it SHALL be
reported once per area and the refused keys SHALL be kept in memory per
window: a navigation in place keeps them, a document load shows what storage
holds (`initial` where it is blocked). A `storage` event for such a key, or
a cleared area, SHALL drop it from memory.

#### Scenario: Blocked storage
- **WHEN** reading `localStorage` throws and a heart is toggled, then the visitor follows a link in place
- **THEN** the heart shows the toggled state on both pages

#### Scenario: Full storage
- **WHEN** a write throws a quota error
- **THEN** the value stays in the signal and in memory, and one error is reported

### Requirement: Storage signals as shard arguments
A shard that takes a storage signal as an argument SHALL be placed with
`Defer` or `Lazy`; `Component` SHALL fail the render with a message that
names the fix. A storage signal SHALL NOT be sent back with a shard request
as the shard's scoped state, and a value a request carries for one as scoped
state SHALL NOT be taken; as an argument it is sent under the argument's own
identity.

#### Scenario: Placed with Component
- **WHEN** a page renders `grid.Component(favs)` with a `LocalStorage` signal
- **THEN** the render fails with a message saying to place the shard with `Defer` or `Lazy`

#### Scenario: Shard update
- **WHEN** a shard's content declares the storage signal and its answer arrives
- **THEN** no further request is queued for it

#### Scenario: Forged request
- **WHEN** a shard request carries a value for a storage signal declared in the shard
- **THEN** the render uses `initial`

### Requirement: Storage signals declared inside a shard
A storage signal declared inside a shard SHALL NOT be passed as an argument
to a shard placed there: the render SHALL fail with a message that says to
declare it outside every shard and pass it in, since in the enclosing
shard's render again `Defer` renders like `Component`.

#### Scenario: Passed on from a shard
- **WHEN** a shard's content declares `LocalStorage(ctx, "favs", []string{})` and renders `grid.Defer(favs, nil)`
- **THEN** the render fails with a message saying to declare it outside every shard

### Requirement: The server does not write storage
Setting a storage signal on the server, during a render, SHALL fail the
render with a message that says the server cannot write the browser's
storage. `templstack generate` SHALL refuse such a `Set` where it can follow it
(`url-state`, "No template sets stored state while it renders"); the panic
remains for the rest.

#### Scenario: Set in a template
- **WHEN** a template runs `{{ favs.Set([]string{"x"}) }}` on a `LocalStorage` signal
- **THEN** the render fails with a message saying to set it in an event handler or an Effect

#### Scenario: Refused at generation
- **WHEN** `templstack generate` reads a template that sets a `LocalStorage` signal while it renders
- **THEN** generation fails at the call, naming the key (`internal/templgen` `TestErrors` case `storedset`)

### Requirement: The stored mark on every page
The runtime SHALL set `data-templstack-stored` on `<html>` once a page is
bound, on every page, also one without storage signals; a navigation in place
SHALL remove it and set it again in the same task as the swap.

#### Scenario: Navigation in place
- **WHEN** a visitor follows a link in place to a page with hearts
- **THEN** no frame shows a heart without the mark on `<html>`

### Requirement: Keys computed at render
A key that is not a constant SHALL be evaluated at render, and one that
breaks the key rule SHALL fail the render with a message naming the function
and the key. A computed key SHALL be one signal with every other declaration
of its area and key in the page, constant or computed, under the same
agreement on type and initial value.

#### Scenario: Marker per item
- **WHEN** two components render `SessionStorage(ctx, "lead:sent:"+id, false)` with the same `id`
- **THEN** both show and change one signal in the browser

#### Scenario: Computed key that breaks the rule
- **WHEN** a render declares `LocalStorage(ctx, "lead:sent:"+id, false)` with `id` 60 bytes long
- **THEN** the render fails with a message naming `LocalStorage` and the key

#### Scenario: Computed key equal to a constant one
- **WHEN** a render declares `LocalStorage(ctx, "n", 0)` and `LocalStorage(ctx, "n"+suffix, "")` with `suffix` empty
- **THEN** the render fails with a message naming `n`

### Requirement: Numbers written by other scripts
When reading storage, a bare JSON number SHALL be accepted where an `int` or an
`*int` is declared if it is a safe integer, and where a `float64` or a
`*float64` is declared if it is finite, at any depth of slices and structs; any
other number there SHALL read as `initial`. Writes SHALL keep the wire's
strings, in which NaN is the text `"NaN"`, read as NaN; every other type SHALL
stay strict, and values that travel between server and browser SHALL NOT
change.

#### Scenario: Integer written by another script
- **WHEN** the key of an `int` signal with initial `0` holds `1` and a handler then sets `0`
- **THEN** the signal holds `1` until the handler runs, and the key is removed after it

#### Scenario: Fraction for an int
- **WHEN** the key of an `int` signal holds `1.5` or `9007199254740993`
- **THEN** the signal holds `initial`

#### Scenario: Nested numbers
- **WHEN** the key of a `[]int` signal holds `[1,2]`, or a struct's `float64` field holds `1.5`
- **THEN** the signal holds those numbers

#### Scenario: Number for a string
- **WHEN** the key of a `string` signal holds `1`
- **THEN** the signal holds `initial`

#### Scenario: Numbers for pointers
- **WHEN** the key of an `*int` signal holds `5`, or a struct's `*int` and `*float64` fields hold `5` and `0.5`
- **THEN** the signal holds those numbers, and an `*int` key holding `5.5` reads `initial` (`browser/test/storageState.test.mjs`: `numbers read for int (safe integers) and float64 (finite) at any depth; everything else stays strict`)

#### Scenario: The text of NaN
- **WHEN** the key of a `float64` signal holds the text `"NaN"`
- **THEN** the signal holds NaN (the same test)

### Requirement: Declaring memory signals
`rx.Memory(ctx, key, initial)` SHALL return a `Signal[T]` with the key rule,
the types and the agreement of `LocalStorage` and `SessionStorage`, whose
entries carry the binding `["m", KEY]`, and with none of their length limit.
Its keys SHALL be its own: a `Memory` key and a storage key of the same name
SHALL be two signals. The server SHALL render `initial`, and `Set` during a
render SHALL panic as for the storage kinds. Declarations of one key in one
render SHALL agree on type and on the encoded initial value, compared by
value (a struct by its fields, a slice by its elements, a nil slice with an
empty one), or the render SHALL panic; a type outside the reactive
vocabulary (`int64`, `uint`, a pointer) and a key that breaks the key rule
SHALL panic at the declaration.

#### Scenario: Declarations that disagree
- **WHEN** one render declares `Memory(ctx, "n", 1)` and `Memory(ctx, "n", 2)`
- **THEN** the render panics with `Memory: key "n" declared in this render with another type or initial value`

#### Scenario: Declarations that agree by value
- **WHEN** one render declares `Memory(ctx, "k", v)` twice with equal struct values, or with a nil slice and an empty one in a field
- **THEN** both render; another field, another element, or `1` and `1.0` panic as disagreeing declarations (`rx` `TestMemoryDeclarationsAgree`)

#### Scenario: A type outside the vocabulary
- **WHEN** a render declares `Memory(ctx, "k", int64(1))`, `uint(1)` or `&track{}`
- **THEN** the render panics with `Memory: key "k": type T is not a value of the reactive vocabulary` (`TestMemoryDeclarationsAgree`)

#### Scenario: An empty key
- **WHEN** a render declares `Memory(ctx, "", 1)`
- **THEN** the render panics, naming the key rule (`TestMemoryDeclarationsAgree`)

#### Scenario: Another kind of the same key
- **WHEN** one render declares `Memory(ctx, "playing", "")` and `SessionStorage(ctx, "playing", 0)`
- **THEN** both render, as two signals

#### Scenario: Set on the server
- **WHEN** a render calls `Set` on a `Memory` signal
- **THEN** the render panics, naming the key

### Requirement: Memory in the generator
The generator SHALL accept `Memory` wherever it accepts the storage kinds: a
page's view declares it with `b.stored("m", KEY, TYPE, INITIAL)`. Declared
inside a block it SHALL stop the page, and a page marked csr=false SHALL
refuse it, also in a component the page calls and with the handler that sets
it. A constant key, however written (a literal, a named constant, a constant
expression), SHALL be checked by the key rule at generation; a key computed at
render (`"lead:"+id`, a variable) SHALL be accepted and checked at render.

#### Scenario: Inside a block
- **WHEN** a page declares `Memory` inside an `if` over state
- **THEN** the page has no view, its stop naming `Memory`

#### Scenario: Constant keys outside the rule
- **WHEN** a page declares `Memory` with the key `""`, a named constant `"a b"`, the expression `"x" + " y"`, a key of 65 bytes or `"Templstack:x"`
- **THEN** each is a generation error at its column, `the key "…" of Memory is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack` (`internal/templgen` `TestMemoryKeyRuleConstants`)

#### Scenario: Keys that are not errors
- **WHEN** a page declares `Memory` with a key of 64 bytes, `"lead:"+id` or a variable
- **THEN** generation reports no error for them (`TestMemoryKeyRuleConstants`)

#### Scenario: A csr=false page
- **WHEN** a csr=false page declares `Memory` itself, in a component it calls, or sets it in a handler
- **THEN** generation reports `csr=false page: Memory needs the browser runtime, which this page does not load` at the declaration and the same for `on.Click`, as for `LocalStorage` and `SessionStorage` (`internal/templgen` `TestNoRuntimeRefusedMemory`)

### Requirement: One memory signal per key for the document
Every declaration of one `Memory` key in a document, in a layout, a page or a
component, SHALL be one signal in the browser, set only by browser handlers
and effects; no answer of the server SHALL set it.

#### Scenario: Layout and page
- **WHEN** a layout's button sets `Memory(ctx, "playing", "")` and the page declares the same key
- **THEN** the page's text and blocks that read it show the new value

### Requirement: Kept until the document loads again
A `Memory` signal's value SHALL survive every navigation without a document
load: one the browser renders, one the server answers in place, and a body
swap after a frame mismatch; the new page SHALL show the current value from
the swap's task. A document load SHALL start from `initial`. The browser SHALL
keep the value in the window's memory, as the JSON text of its wire encoding,
and SHALL write nothing to `localStorage` or `sessionStorage`. The value
SHALL belong to the document, not to the page that declared it: a signal only
one page declares SHALL keep its value when the browser navigates away and
back, and a struct, a slice and a `Derived` over a Memory signal SHALL follow
it across every kind of navigation. Two windows SHALL NOT share a value.

#### Scenario: View navigation
- **WHEN** the layout set the value and the browser renders the next page
- **THEN** the view renders `initial`, as the server does, and the page shows the current value at the swap

#### Scenario: Navigation answered in place
- **WHEN** the server answers the next page and its region is swapped
- **THEN** the region shows the current value at the swap

#### Scenario: Body swap after a frame mismatch
- **WHEN** the next page has another layout and the body is swapped
- **THEN** the layout and the page show the current value at the swap

#### Scenario: Document load
- **WHEN** the document loads again
- **THEN** every declaration shows `initial`

#### Scenario: Stored nowhere
- **WHEN** a handler sets the value
- **THEN** no key of `localStorage` or `sessionStorage` is read or written for it

#### Scenario: A struct, a slice and a Derived value
- **WHEN** a layout's handlers set a struct, a slice and the track that plays, and the browser swaps a region and then the body
- **THEN** the layout's and the page's texts of the struct, the slice and the `Derived` value show the new values at each swap (`browser/test/memoryState.more.test.mjs`)

#### Scenario: A Derived value in a view
- **WHEN** a view the browser renders reads a `Derived` over the track that plays, across two navigations
- **THEN** the value at each swap is the current one, both pages rendered in the browser (`memoryState.more.test.mjs`)

#### Scenario: A signal only a page declares
- **WHEN** a page alone declares a key, a handler sets it, and the browser goes to pages that do not declare it, by region swap and body swap, and back
- **THEN** the page shows the value again at the swap (`memoryState.more.test.mjs`)

#### Scenario: Two windows
- **WHEN** two windows of one page set and navigate
- **THEN** each shows its own value, and a navigation in one does not change the other (`memoryState.more.test.mjs`)

#### Scenario: The development check
- **WHEN** a view navigation is checked in development and the region reads no `Memory`, though one is set
- **THEN** a real difference from the server's render is reported once, as for any value (`memoryState.more.test.mjs`)

### Requirement: Memory keeps the current value once set
A `Memory` key set in the browser SHALL keep the current value, also one
that equals the setting declaration's `initial`: a page that declares the key
with another `initial` SHALL show the current value, not its own. A key never
set SHALL leave each page its own `initial`.

#### Scenario: Set back to the initial
- **WHEN** a page of `initial` `0` sets the key to `5` and then to `0`, and the browser shows a page of `initial` `1`
- **THEN** the page shows `0`, not `1` (`browser/test/memoryKept.test.mjs`)

#### Scenario: Never set
- **WHEN** no handler set the key and the browser shows a page of another `initial`
- **THEN** each page shows its own `initial` (`memoryKept.test.mjs`)

### Requirement: A kept memory value carries its declaration's type
The entry kept for a `Memory` key SHALL carry the type of the declaration
that set it. A declaration of another type SHALL read its own `initial`, never
the text of another type, and its first `Set` SHALL replace the entry; a
declaration of the first type then reads its own `initial`.

#### Scenario: Another type
- **WHEN** a page of `int` sets the key to `5`, a page of `string` declares it and shows `""`, sets `"x"`, and the page of `int` is shown again
- **THEN** the page of `string` showed `""`, not `5`, then `x`; the page of `int` shows its own `initial`, as the string replaced the entry (`memoryKept.test.mjs`)

### Requirement: Memory has no length limit
A `Memory` value SHALL be kept whatever the length of its text: the limit of
the storage areas SHALL NOT apply to it, and nothing SHALL be reported for a
long value. The document SHALL keep every key set until it loads again, with
no cap, so a computed key grows the document's memory by one entry per value
set.

#### Scenario: A long value
- **WHEN** a handler sets a value whose text is over the storage areas' limit, and the browser swaps a region and then the body
- **THEN** every reader shows the whole value after each swap and nothing is reported (`browser/test/memoryKept.test.mjs`, `memoryState.more.test.mjs`)

### Requirement: Handles of storage signals
`rx.NewMemoryState(key, initial)`, `rx.NewLocalState(key, initial)` and
`rx.NewSessionState(key, initial)` SHALL return a `rx.StoredHandle[T]`,
declared once at package level, whose `Use(ctx)` SHALL be the direct
declaration of that kind, key and initial value: `Memory(ctx, key,
initial)`, `LocalStorage(ctx, key, initial)` or `SessionStorage(ctx, key,
initial)`. `Use` SHALL return the same signal, with the same binding in
its entry, as the direct call, and a render that declares the key through
a handle and a direct call SHALL be one signal when they agree and SHALL
panic as two direct calls that disagree. A constructor SHALL check the key
rule, the type and the size of its initial value when the package starts,
with the messages of the direct call under its own name; a `StoredHandle`
no constructor made SHALL panic at `Use`.

#### Scenario: Use is the direct call
- **WHEN** a render declares the signal through `Use`, and another through the direct call of the same kind, key and initial
- **THEN** both entries are the same, and one render that declares both has one signal (`rx` `TestStoredUseIsTheDirectCall`)

#### Scenario: A handle and a direct call that disagree
- **WHEN** one render declares `NewMemoryState("playing", "").Use(ctx)` and `Memory(ctx, "playing", "x")`, in either order
- **THEN** the render panics with `Memory: key "playing" declared in this render with another type or initial value`, and likewise for `LocalStorage` and `SessionStorage` (`TestStoredUseIsTheDirectCall`)

#### Scenario: A constructor breaks the rules
- **WHEN** a package declares `rx.NewMemoryState("templstack:x", 0)`, `rx.NewLocalState("", 0)`, `rx.NewSessionState("k", int64(1))`, `rx.NewLocalState("m", map[string]int{})` or `rx.NewMemoryState("big", ` a text of 65536 bytes `)`
- **THEN** the package panics when it starts, with the message of the direct call under the name `NewMemoryState`, `NewLocalState` or `NewSessionState` (`rx` `TestStoredConstructorChecks`)

#### Scenario: A zero handle
- **WHEN** a render calls `Use` on a `rx.StoredHandle` no constructor made
- **THEN** the render panics at the key rule (`rx` `TestStoredZeroValue`)

#### Scenario: Every shape of a key
- **WHEN** `NewMemoryState`, `NewLocalState` and `NewSessionState` get a key of 65 bytes, with a space, a slash, an accent or a newline, with a digit, a colon or a dot first, or starting with `templstack` in any case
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
- **WHEN** one page declares `kit.Playing.Use(ctx)` and another `Memory(ctx, "playing", "")`, `kit.Playing` being `rx.NewMemoryState("playing", "")`
- **THEN** their views write the same `b.stored` line, byte for byte, and the pages that use a handle of another package, of their own package, a literal initial (`[]string{"new", Silence}`) or a handle in a component all have views (`internal/templgen` `TestSharedStateViews`, `testdata/sharedstate/views.js.golden`)

#### Scenario: An initial value the view cannot write
- **WHEN** a handle is `rx.NewMemoryState("k", strings.ToUpper("x"))` or `rx.NewLocalState("k", base)` for a variable `base`
- **THEN** generation reports at each use `the initial value of the handle at PLACE is not a constant or a literal built of constants, which a page's view writes as the server renders it: declare the handle with one, such as "", 0, false or []string{}, and set the value in an event handler or an Effect` (`TestErrors/storedinitial`)

#### Scenario: The handle read otherwise
- **WHEN** a page reads `kit.Playing` as a value, or a handle of its own package in an expression
- **THEN** the page has no view, its stop naming the selector or the unexported field (`TestSharedStateViews`, pages `Bare` and `BareOwn`)

#### Scenario: Inside a block
- **WHEN** a page uses `kit.Playing.Use(ctx)` inside an `if` over state
- **THEN** the page has no view, its stop naming `Memory` and saying to declare it at page level (`TestSharedStateViews`, page `Late`)

#### Scenario: Shapes of a declaration
- **WHEN** pages use handles declared as `var NAME = rx.NewMemoryState(KEY, INITIAL)`, as the one assignment of a variable declared without a value among the top-level statements of a `func init`, as the result of a function call, as a copy of another handle, assigned inside an `if` of `init`, declared with a value and assigned again, passed by address, left at its zero value, the field of a package variable, the first of two handles one call makes, or declared inside a template
- **THEN** the first two have views and every other page has none, its stop saying the generator cannot read the handle's declaration, or for a handle declared in a template naming `NewMemoryState` (`internal/templgen` `TestStoredHandleReads`)

#### Scenario: Use twice in one template
- **WHEN** a template calls `Use` twice for one handle
- **THEN** its view writes two `b.stored` declarations of the key, byte for byte what two direct calls write (`internal/templgen` `TestStoredUsedTwice`)

#### Scenario: A handle of another module
- **WHEN** a page uses a handle declared in another module, as the rule asks
- **THEN** the page has no view, its stop saying the generator cannot read the declaration (`internal/templgen` `TestStoredHandleOtherModule`)

### Requirement: One handle per kind and key
Two handles of one kind and one key in a module SHALL be a generation error,
naming the other's place; a key of another kind SHALL not clash.

#### Scenario: Two handles of one key
- **WHEN** a package and the package it imports each declare `rx.NewMemoryState("storedclash:playing", "")`, or one package declares `rx.NewSessionState("storedclash:muted", false)` in `init` and again at package level, and a `NewMemoryState` and a `NewLocalState` share the key `storedclash:volume`
- **THEN** generation reports `Memory handle "storedclash:playing" has the key of the Memory handle at PLACE: a Memory key names one signal, which one handle declares; use that handle, or rename one`, the same for `SessionStorage` and `storedclash:muted`, and nothing for the pair of two kinds (`TestErrors/storedclash`)

### Requirement: Handles and direct calls of one key agree across the module
A handle and a direct call of its kind and key whose type or initial value
disagree, in any page of the module, SHALL be a generation error at the
declaration that disagrees with the first of the key (a handle's, once one is
seen), naming that one's place. Two direct calls of one key that
disagree SHALL NOT be a generation error: the render that declares both
refuses them.

#### Scenario: A direct call that disagrees with a handle
- **WHEN** a page declares `Memory(ctx, "playing", "b")` and `SessionStorage(ctx, "size", "0")` for handles `NewMemoryState("playing", "a")` and `NewSessionState("size", 0)`, and another declares `Memory(ctx, "playing", "a")`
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

### Requirement: Handles on a page without the runtime
A page marked csr=false SHALL refuse `Use`, as it refuses the direct call.

#### Scenario: A csr=false page
- **WHEN** a csr=false page writes `{{ p := playing.Use(ctx) }}`
- **THEN** generation reports `csr=false page: playing.Use needs the browser runtime, which this page does not load` (`TestErrors/storednojs`)

### Requirement: A handle behaves as the direct call in both renderers
A page's view that declares a signal through a handle SHALL render, in the
browser, the bytes the server renders, and a block over such a signal, set in
the browser, SHALL render as the server renders the direct call with that
value as its initial value.

#### Scenario: A page and its layout through one handle
- **WHEN** a layout and a page use one handle, with a derived label over it, rows that mark the playing track and an argument that reads its value
- **THEN** the view renders the server's bytes (`internal/coherence/pages` `TestPagesCoherence`, path `/stored/tracks`)

#### Scenario: Set in the browser
- **WHEN** the signal of a handle whose initial is `"t7"` is set to `"t6"`, `""` and `"<t&8>"`
- **THEN** its block renders as `MemoryRows` with that value does (`internal/coherence/blocks` `TestSiblingSteps`, case `StoredRows`)

### Requirement: A key's error names what breaks the rule
A constant key of `LocalStorage`, `SessionStorage` or `Memory`, or of a
handle, outside the storage key rule SHALL be a generation error that states
the rule and then the part the key breaks: `it is empty`, `it is N bytes
long`, `it starts with "C"` for a first character that is no ASCII letter, `it
holds "C"` for a character outside the set, or `it starts with "templstack"`
in the key's own case. A handle's key that is no constant string SHALL be a
generation error saying so.

#### Scenario: Direct calls
- **WHEN** `Memory` is declared with the keys `""`, `"a b"`, a key of 65 bytes and `"Templstack:x"`, and `LocalStorage` with `"templstack:favs"`
- **THEN** each error is `the key "…" of NAME is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack: ` and the part (`internal/templgen` `TestMemoryKeyRuleConstants`, `TestMemoryKeyRule`, `TestErrors/storage`)

#### Scenario: Handles
- **WHEN** handles are declared with a variable key, and with the keys `""`, 65 bytes, `"1storedkey"`, `"storedkey: x"` and `"TemplStack:x"`
- **THEN** each use reports `the key of the handle at PLACE is not a constant string: declare the handle with a constant key`, or `the key "…" of the handle at PLACE is not ` the rule `: ` and the part (`TestErrors/storedkey`)
