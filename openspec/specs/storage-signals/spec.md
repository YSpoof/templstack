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
and the browser, pinned in one shared table. It is the rule of a `Broadcast`
key and of a `Leader` name too. A constant key SHALL be checked
at generation. The key SHALL be used in storage exactly as written. The keys
of `LocalStorage`, of `SessionStorage`, of `Memory` and of `Broadcast` and the
names of `Leader` SHALL each be a namespace of their own: one text used by two
of them SHALL name two signals.

#### Scenario: Non-constant key
- **WHEN** a template declares `LocalStorage(ctx, prefix+"favs", 0)`
- **THEN** generation succeeds and the key is checked at render

#### Scenario: Reserved prefix
- **WHEN** a template declares `SessionStorage(ctx, "TemplStack.x", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Declared in a shard component
- **WHEN** a shard component declares `LocalStorage(ctx, "cart", []string{})`
- **THEN** generation succeeds

#### Scenario: One key in several kinds
- **WHEN** one render declares `Broadcast`, `Memory`, `LocalStorage` and `Leader` under `cart`, with unlike types
- **THEN** none disagrees with another (`rx` `TestBroadcastDeclarations`), and in the browser a `Broadcast` and a `Memory` signal of one key, and a leader and a `Broadcast` signal of one name, are two signals (`browser/test/tabState.test.mjs`: `a key of Broadcast and one of Memory are two signals; Memory opens no channel`; `tabState.leader.test.mjs`: `a leader and a shared signal of one name are two signals; no channel is opened for a leader`)

### Requirement: One signal per key
Every declaration of one kind (`LocalStorage`, `SessionStorage`, `Memory`,
`Broadcast`, `Leader`) and key in a page SHALL be one signal
in the browser: a change through any of them SHALL show in all. Within one
render the declarations SHALL agree on type and initial value, or the render
SHALL fail naming the key; across renders (a shard answer) a declaration
that disagrees SHALL be reported once and SHALL work in memory from its
initial value. A `Leader` takes no initial value, so its declarations never
disagree.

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

#### Scenario: Declarations of one leader
- **WHEN** a page declares `Leader(ctx, "poll")` twice and `Leader(ctx, "mail")` once
- **THEN** the two of `poll` are one signal and the window makes one lock request for each name (`browser/test/tabState.leader.test.mjs`: `the declarations of a name in a window share one request, across a navigation in place too`; `rx` `TestLeaderDeclarations`)

#### Scenario: Broadcast declarations that disagree
- **WHEN** one render declares `Broadcast(ctx, "n", 1)` and `Broadcast(ctx, "n", 2)`, or declarations of one key that disagree meet in the browser
- **THEN** the render panics with `Broadcast: key "n" declared in this render with another type or initial value`, and in the browser the disagreeing declaration is reported once and works in memory (`rx` `TestBroadcastDeclarations`; `browser/test/tabState.test.mjs`: `malformed bindings and a disagreeing declaration are reported once and work in memory`)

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
set `data-templstack-stored` on `<html>`. For a `Broadcast` signal the read is
of what the window holds, and for a `Leader` whether the tab leads: neither the
bind nor the mark SHALL wait for another tab or for a lock, so a tab just
opened shows `initial`, or `false`, until an answer or the lock comes.

#### Scenario: No flash after bind
- **WHEN** the stored value differs from `initial` and the page is bound
- **THEN** every binding reading the signal already shows the stored value, and `<html>` carries `data-templstack-stored`

#### Scenario: Deferred shard
- **WHEN** a shard placed with `Defer` takes the signal as an argument
- **THEN** its first request carries the stored value

#### Scenario: A stored value no option holds
- **WHEN** a select's `value` is bound one way to a storage signal whose stored value `z` none of its options holds, and the page is bound
- **THEN** the select keeps the option the server's page shows and its `value` attribute holds `z` (`browser` `boundSelect.test.mjs`, "as the page starts, a select bound one way whose options hold none of the value is left alone"; `browser/e2e` `TestBoundSelectKeepsItsSignalInTheBrowser`, cases `oneWayStored`, `oneWayStoredMarked`)

#### Scenario: A tab just opened
- **WHEN** a tab is opened while another holds `dark` under a `Broadcast` key of initial `light`, or while another leads
- **THEN** at the bind it shows `light`, or `false`, as the server rendered it, and the shared value shows when the answer arrives (`browser/test/tabState.test.mjs`: `a tab opened later asks once and shows the value, whoever answers`; `tabState.leader.test.mjs`: `one of three tabs leads; the next one after it closes, or is cached`)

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
key again; a `Leader` has no key to read. A `storage` event concerns the two
storage areas alone: `Broadcast` and `Leader` signals follow the other tabs as
their own requirements say.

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
A shard that takes a storage signal (of `LocalStorage`, `SessionStorage`,
`Memory`, `Broadcast` or `Leader`) as an argument SHALL be placed with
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

#### Scenario: A broadcast and a leader signal
- **WHEN** a page places one shard with `Defer` and a `Broadcast` signal and another with `Lazy` and a `Leader` signal, then places a shard with `Component` and a `Leader` signal
- **THEN** the first two carry `["b",KEY]` and `["e",NAME]` in their entries, and the third fails with `argument 1 is a LocalStorage, SessionStorage, Memory, Broadcast or Leader signal, whose value only the browser knows; place the shard with Defer or Lazy` (`ui` `TestShardTabSignalArgument`, `TestShardStorageArgument`)

### Requirement: Storage signals declared inside a shard
A storage signal declared inside a shard SHALL NOT be passed as an argument
to a shard placed there: the render SHALL fail with a message that says to
declare it outside every shard and pass it in, since in the enclosing
shard's render again `Defer` renders like `Component`.

#### Scenario: Passed on from a shard
- **WHEN** a shard's content declares `LocalStorage(ctx, "favs", []string{})` and renders `grid.Defer(favs, nil)`
- **THEN** the render fails with a message saying to declare it outside every shard

#### Scenario: A leader declared inside a shard
- **WHEN** a shard's content declares `Leader(ctx, "sync")` and places a shard with it using `Defer`
- **THEN** the render fails with a message saying to declare it outside every shard (`ui` `TestShardTabSignalArgument`)

### Requirement: The server does not write storage
Setting a storage signal on the server, during a render, SHALL fail the
render with a message that says the server cannot write the browser's
storage. Setting a `Broadcast` signal during a render SHALL fail it with
`rx.Signal.Set: broadcast signal "KEY": the server cannot set a signal the
browser's tabs share; set it in an event handler or an Effect function, which
run in the browser`; a `Leader` signal no code may set ("A leader signal is
read-only"). `templstack generate` SHALL refuse such a `Set` where it can follow it
(`url-state`, "No template sets stored state while it renders"); the panic
remains for the rest.

#### Scenario: Set in a template
- **WHEN** a template runs `{{ favs.Set([]string{"x"}) }}` on a `LocalStorage` signal
- **THEN** the render fails with a message saying to set it in an event handler or an Effect

#### Scenario: Refused at generation
- **WHEN** `templstack generate` reads a template that sets a `LocalStorage` signal while it renders
- **THEN** generation fails at the call, naming the key (`internal/templgen` `TestErrors` case `storedset`)

#### Scenario: A broadcast signal set in a template
- **WHEN** a template sets a `Broadcast` signal, directly or through a handle's `Use`, while it renders
- **THEN** generation fails at each call naming the key, and a render that reaches such a `Set` panics with the broadcast message (`internal/templgen` `TestErrors` case `leaderset`; `rx` `TestBroadcastDeclarations`)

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
`rx.NewMemoryState(key, initial)`, `rx.NewLocalState(key, initial)`,
`rx.NewSessionState(key, initial)` and `rx.NewBroadcastState(key, initial)`
SHALL return a `rx.StoredHandle[T]`,
declared once at package level, whose `Use(ctx)` SHALL be the direct
declaration of that kind, key and initial value: `Memory(ctx, key,
initial)`, `LocalStorage(ctx, key, initial)`, `SessionStorage(ctx, key,
initial)` or `Broadcast(ctx, key, initial)`. `Leader` SHALL have no handle. `Use` SHALL return the same signal, with the same binding in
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
- **THEN** the render panics with `Memory: key "playing" declared in this render with another type or initial value`, and likewise for `LocalStorage`, `SessionStorage` and `Broadcast` (`TestStoredUseIsTheDirectCall`)

#### Scenario: A constructor breaks the rules
- **WHEN** a package declares `rx.NewMemoryState("templstack:x", 0)`, `rx.NewLocalState("", 0)`, `rx.NewSessionState("k", int64(1))`, `rx.NewLocalState("m", map[string]int{})` or `rx.NewMemoryState("big", ` a text of 65536 bytes `)`
- **THEN** the package panics when it starts, with the message of the direct call under the name `NewMemoryState`, `NewLocalState` or `NewSessionState` (`rx` `TestStoredConstructorChecks`)

#### Scenario: A zero handle
- **WHEN** a render calls `Use` on a `rx.StoredHandle` no constructor made
- **THEN** the render panics at the key rule (`rx` `TestStoredZeroValue`)

#### Scenario: Every shape of a key
- **WHEN** `NewMemoryState`, `NewLocalState`, `NewSessionState` and `NewBroadcastState` get a key of 65 bytes, with a space, a slash, an accent or a newline, with a digit, a colon or a dot first, or starting with `templstack` in any case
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

#### Scenario: A broadcast handle
- **WHEN** a page uses `kit.Cart.Use(ctx)`, `kit.Cart` being `rx.NewBroadcastState("cart", 0)`, and declares `Broadcast(ctx, "cart", 0)`
- **THEN** its view declares both as `b.stored("b", ("cart"), "i", (0n))` (`internal/templgen` `TestTabSignalViews`, `testdata/tabstate/tabstate.golden`: `Shared`)

### Requirement: One handle per kind and key
Two handles of one kind and one key in a module SHALL be a generation error,
naming the other's place; a key of another kind SHALL not clash.

#### Scenario: Two handles of one key
- **WHEN** a package and the package it imports each declare `rx.NewMemoryState("storedclash:playing", "")`, or one package declares `rx.NewSessionState("storedclash:muted", false)` in `init` and again at package level, and a `NewMemoryState` and a `NewLocalState` share the key `storedclash:volume`
- **THEN** generation reports `Memory handle "storedclash:playing" has the key of the Memory handle at PLACE: a Memory key names one signal, which one handle declares; use that handle, or rename one`, the same for `SessionStorage` and `storedclash:muted`, and nothing for the pair of two kinds (`TestErrors/storedclash`)

#### Scenario: Two Broadcast handles of one key
- **WHEN** a package declares `rx.NewBroadcastState("storedclash:cart", 0)` twice and `rx.NewMemoryState` of the same key once
- **THEN** generation reports `Broadcast handle "storedclash:cart" has the key of the Broadcast handle at PLACE: a Broadcast key names one signal, ...`, and nothing for the `Memory` handle (`internal/templgen` `TestErrors` case `storedclash`)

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

#### Scenario: A Broadcast handle and a direct call
- **WHEN** a page declares `Broadcast(ctx, "storeddisagree:cart", 1)` and `Broadcast(ctx, "storeddisagree:cart", 0)` for a handle `NewBroadcastState("storeddisagree:cart", 0)`
- **THEN** generation reports the first, naming the handle's place, and nothing for the second (`internal/templgen` `TestErrors` case `storeddisagree`)

### Requirement: Handles on a page without the runtime
A page marked csr=false SHALL refuse `Use`, as it refuses the direct call.

#### Scenario: A csr=false page
- **WHEN** a csr=false page writes `{{ p := playing.Use(ctx) }}`
- **THEN** generation reports `csr=false page: playing.Use needs the browser runtime, which this page does not load` (`TestErrors/storednojs`)

#### Scenario: A Broadcast handle
- **WHEN** a csr=false page writes `{{ c := cart.Use(ctx) }}` for a `NewBroadcastState`
- **THEN** generation reports `csr=false page: cart.Use needs the browser runtime, which this page does not load` (`internal/templgen` `TestErrors` case `storednojs`)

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
A constant key of `LocalStorage`, `SessionStorage`, `Memory` or `Broadcast`,
or of a handle, and a constant name of `Leader`, outside the storage key rule SHALL be a generation error that states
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

#### Scenario: Broadcast keys and leader names
- **WHEN** a page declares `Broadcast` with the keys `""`, a named constant `"a b"` and `"Templstack:x"`, `Leader` with `""`, `"x" + " y"` and a name of 65 bytes, then `Leader` with a name of 64 bytes and with `"lead:"+id`, and `Broadcast` with a variable
- **THEN** generation reports the first six, naming `Broadcast` or `Leader` and the part, and nothing for the others (`internal/templgen` `TestTabSignalKeyRule`, `testdata/tabkeys`)

### Requirement: Declaring broadcast signals
`rx.Broadcast(ctx, key, initial)` SHALL return a `Signal[T]` with the key
rule, the types and the agreement of `Memory`, declared wherever the storage
kinds are (a page, a layout, a component, a shard's content), whose entries
carry the binding `["b", KEY]`. The server SHALL render `initial`, and `Set`
during a render SHALL panic. An initial value whose text is longer than 65536
bytes, a type that cannot travel and a key that breaks the key rule SHALL panic
at the declaration, under the name `Broadcast`. A shard's render SHALL neither
hold the signal in its signal table nor start it from a value a request sent
for it. A shard's request SHALL NOT carry it as scoped state.

#### Scenario: The entry
- **WHEN** a render declares `Broadcast(ctx, "cart", []string{})` twice and binds an attribute to it
- **THEN** its marker entry ends with `["b","cart"]` and the value is empty (`rx` `TestBroadcastDeclarations`)

#### Scenario: A declaration that cannot be
- **WHEN** a render declares `Broadcast` with `int64(1)`, a map, a text of 65536 bytes, or the key `""` or `templstack:x`, or calls `Set` or `SetOptimistic` on the signal
- **THEN** it panics, naming `Broadcast` and the key, or with the message of the method (`rx` `TestBroadcastDeclarations`)

#### Scenario: A request cannot set it
- **WHEN** a shard request carries values under the identities of a `Broadcast` and a `Leader` signal declared in the shard
- **THEN** the render uses `initial` and `false`, and the signal table holds neither (`rx` `TestTabSignalsNotHeldInAShard`)

#### Scenario: Left out of a shard's request
- **WHEN** the browser gathers the scoped signals of a shard that declares a `Broadcast` signal and a `State`
- **THEN** only the `State` is among them (`browser/test/tabState.test.mjs`: `a shard's request leaves the declarations of its scope out`)

### Requirement: A broadcast signal is shared by the open tabs
A `Broadcast` signal SHALL be one signal in every open tab of the origin that
declared its key with its type. A change made by the page's code in one tab
SHALL be sent to the others once, as a message `set` `{ key, type, text,
counter, tab }` on the channel `state` (`browser-tabs`), `text` being the JSON
text of the wire encoding; a tab that receives it SHALL set its signal without
sending anything. A change that leaves the text as it is SHALL send nothing.
The value SHALL be written to no storage. It belongs to the window: a
navigation in place SHALL keep it and the one channel, a tab SHALL go on taking
and answering for a key that no page on its screen declares any more, and a
document load SHALL start without it. So the value SHALL last while a tab that
declared the key stays open: a document load in the only such tab starts from
`initial`. A value another tab set is a change like any other: what reads it
SHALL follow, an Effect that watches it and a shard that takes it included.

A tab that declares a key for the first time, or with another type than before,
SHALL ask for it with `ask` `{ keys }`, the keys declared in one task together,
at most 64 in a message. A tab SHALL answer an `ask` with one `set` for each
key asked whose value it holds and some tab set, with that value's own type,
counter and tab id; a tab that never declared the key, or that holds a value
nobody set, SHALL NOT answer. Several answers SHALL do no harm, and no tab is
asked to lead the others. A key nobody set SHALL leave each page its own
`initial`.

A page that declares the key with another type than the value held SHALL show
its own `initial`; a later value of its own type, whatever its clock, SHALL be
taken.

#### Scenario: A set shows in every tab
- **WHEN** one of three tabs sets the signal, and then another
- **THEN** all three show each value, each sent once with the counter 1 and then 2 (`browser/test/tabState.test.mjs`: `a set in one tab shows in the others, sent once`; `a handler's set is shared`)

#### Scenario: A tab opened later
- **WHEN** a tab that declares the set key `theme` and the unset key `size` is opened beside two tabs
- **THEN** it asks once for both, both tabs answer with the clock of the set, it shows the value of `theme` and its own initial for `size` (`tabState.test.mjs`: `a tab opened later asks once and shows the value, whoever answers`)

#### Scenario: Nobody set it
- **WHEN** a tab of initial `blue` is opened beside tabs that hold the initial `light` of a key nobody set
- **THEN** it shows `blue`, the others `light`, and nothing is sent (`tabState.test.mjs`: `a tab opened later keeps its initial value, and nobody answers, where nobody set one`)

#### Scenario: Set back to the initial value
- **WHEN** one tab sets `dark` and another sets `light`, the initial value
- **THEN** every tab shows `light`, and so does a later tab whose page has the initial `blue` (`tabState.test.mjs`: `a set back to the initial value reaches the others, now and later`)

#### Scenario: Many keys
- **WHEN** a page declares 150 keys
- **THEN** it asks in three messages of 64, 64 and 22 keys (`tabState.test.mjs`: `the keys of a page are asked for at most 64 in a message`)

#### Scenario: Navigation in place
- **WHEN** a tab navigates to a page that does not declare the key, another tab sets it, and the tab navigates back
- **THEN** the page shows the new value at the bind, nothing is asked again and the window has one channel (`tabState.test.mjs`: `the value and the channel stay across a navigation in place`)

#### Scenario: Another type under the key
- **WHEN** a tab holds a string under a key and then shows a page that declares it as an `int`
- **THEN** the page shows its initial, asks, takes an `int` of a lower counter, and its own set is shared as an `int` (`tabState.test.mjs`: `a page that declares the key with another type starts from its initial, asks, and its set is of its type`)

#### Scenario: A page the browser renders
- **WHEN** the browser renders a view that declares a `Broadcast` and a `Leader` signal, in a tab beside one that set the value and leads
- **THEN** the view renders the initial value and `false` as the server does, then shows the held value, a set from the view reaches the other tab, and the tab leads once the other is closed (`browser/test/tabState.view.test.mjs`: `a view renders the initial values, then follows the other tabs and the lock`)

#### Scenario: In a browser
- **WHEN** two Chrome tabs of one page set a note both ways, a third is opened, one tab navigates in place while another sets, is reloaded, and goes to the back-forward cache and back
- **THEN** every tab shows the tabs' value at each step, and no key of `localStorage` or `sessionStorage` holds it (`examples/stored` `TestBroadcastInTheBrowser`, built with `e2e`)

### Requirement: Which of two values counts
Each value SHALL carry a clock, the counter of the set and the id of the tab
that made it, 32 lower-case hex digits drawn once per window. A set SHALL take
the counter the tab holds for the key plus one. A tab SHALL take a received
value only when its counter is higher than that of the value held, or equal
with a greater tab id, so that the tabs end with one value in whatever order
the messages arrive. A set made before the answer to a tab's question arrives
takes the counter the tab knows, and an answer with a later clock replaces it.
A counter SHALL be a safe integer. At the largest one a set SHALL keep it and
count only by a greater tab id; a set that does not count SHALL be undone in
its own tab too, which shows the value held again. A forged message with that
counter thus pins its value in every tab whose id is not greater than the one
it gives, until those tabs close.

#### Scenario: Sets made at once
- **WHEN** two tabs set the signal in the same task
- **THEN** both sets have counter 1 and every tab ends with the value of the greater tab id, in either order of the messages, and the next set outranks both (`browser/test/tabState.test.mjs`: `sets made at once in two tabs end in one value in every tab, whichever message comes first`)

#### Scenario: The counter comes first
- **WHEN** a tab that holds counter 2 receives counter 7, then counter 8 of a lower tab id, then counter 8 of a greater one
- **THEN** it takes each (`browser/test/tabState.messages.test.mjs`: `a well-formed later value is adopted, members it does not know ignored`)

#### Scenario: An older answer after a newer value
- **WHEN** a tab just opened hears a value of a later clock before the answer to its question arrives
- **THEN** it keeps the later value (`tabState.messages.test.mjs`: `a value heard before the answer is not lost to an older answer`)

#### Scenario: A set before the answer
- **WHEN** a tab just opened sets the signal before the answer, of a higher counter, arrives
- **THEN** every tab ends with the answer's value (`browser/test/tabState.order.test.mjs`: `a set made before the answer with a higher counter arrives loses in every tab`)

#### Scenario: Messages in opposite orders
- **WHEN** two tabs set in one task and two others receive the two messages in opposite orders
- **THEN** all four end with one value (`tabState.order.test.mjs`: `sets of one counter delivered in opposite orders end in one value`)

#### Scenario: The largest counter
- **WHEN** the tabs hold a value of the largest counter, of the lowest tab id and then of the greatest, and tabs set the signal
- **THEN** a tab of a greater id wins once with the same counter, a set that cannot win leaves every tab, its own included, at the held value, and one counter before the largest a set takes the largest (`tabState.order.test.mjs`: `after the last counter a set wins or loses by the tab id, the same in every tab`; `one counter before the last, a set takes the last`)

### Requirement: A message of another tab is checked
Any script of the origin and a tab of another build can send on the channel, so
a received message SHALL be checked as a stored value is, and what does not
pass SHALL be dropped without a report and without a trace. A `set` SHALL be
taken only for a key the window declared, with the type text of its
declaration, a counter that is a safe integer above 0, a tab id of 32
lower-case hex digits, and a text of at most 65536 characters that decodes
strictly as a value of the type. Members it does not know SHALL be ignored. An
`ask` SHALL be answered only when `keys` is an array of at most 64 entries,
once for each key in it. A kind it does not know SHALL be ignored.

#### Scenario: Messages that are dropped
- **WHEN** a tab receives a set of another type, of text that is not JSON, of another type's text or too long, with a counter that is 0, negative, a fraction, infinite, past the safe integers or no number, with no or a malformed tab id, or for a key that is not declared, and payloads that are no objects
- **THEN** the value stays and nothing is reported (`browser/test/tabState.messages.test.mjs`: `every other set is dropped without an error`; `a counter of 0 is nobody's set, also for a key nobody set`)

#### Scenario: A key no page declared
- **WHEN** a tab receives a set of a key no page of it declared, then an ask for it, and later shows a page that declares it
- **THEN** it answers nothing and the page shows its initial (`tabState.messages.test.mjs`: `a key no page of the window declared leaves no trace`)

#### Scenario: An ask that is too long or malformed
- **WHEN** a tab receives asks of one key twice among other entries, of 64 entries, of 65, and whose `keys` is no array
- **THEN** it answers the first two once each and the others not at all (`tabState.messages.test.mjs`: `an ask is answered once per key; one that is too long or malformed is not`)

### Requirement: Values the other tabs do not get
An optimistic value SHALL NOT be sent: a set of another tab SHALL land under it
and show when it ends. A value whose text is longer than 65536 characters SHALL
stay in its tab, across a navigation in place too, SHALL be reported once and
SHALL NOT be sent, as an answer or after a restore; it SHALL keep the clock of
the value of its type before it, and nobody's, never that of another type,
where there is none, so that the next set of any tab replaces it.

#### Scenario: An optimistic value
- **WHEN** a handler shows an optimistic value while another tab sets the signal
- **THEN** nothing is sent for the guess, and when it ends the tab shows the other tab's value (`browser/test/tabState.test.mjs`: `an optimistic value is not sent; another tab's set lands under it`)

#### Scenario: A value too long to send
- **WHEN** a tab sets two texts over the limit, a tab is opened, and then the first tab sets a short one
- **THEN** one error is reported, the new tab gets the older value from the tab that can send it, the long value stays in its own tab, and the short one reaches all (`tabState.test.mjs`: `a value too long to send stays in its tab, said once, and the next set is shared again`)

#### Scenario: Too long after another type
- **WHEN** a tab sets a key several times as an `int`, then declares it as a list and sets a text over the limit, and a tab opened later sets a short list
- **THEN** both show the short list (`browser/test/tabState.order.test.mjs`: `a value too long to send takes no clock of another type`)

#### Scenario: Too long while hidden
- **WHEN** a hidden tab sets a short value and then one over the limit, and is shown again
- **THEN** neither is sent, and a later set of another tab reaches both (`tabState.order.test.mjs`: `a set followed by one too long to send, both while cached: neither is sent on the restore`)

### Requirement: Broadcast and the back-forward cache
A hidden page SHALL have no open channel. A page shown again from the
back-forward cache SHALL open it again, SHALL ask for every key the window
declared, and then SHALL send every value it holds that some tab set and that
is within the limit, those it took from other tabs included, each with its
clock. So a tab that asked while this one could not answer, and never asks
again, gets the value, and a later value of another tab still counts.

#### Scenario: What was missed
- **WHEN** a tab is hidden into the cache, another sets the signal, and the first is shown again
- **THEN** it asks once and shows the new value (`browser/test/tabState.test.mjs`: `a tab shown again from the back-forward cache asks for what it missed`)

#### Scenario: A value set while hidden
- **WHEN** a hidden tab's code sets the signal and the tab is shown again, with and without later sets of another tab meanwhile
- **THEN** every tab ends with its value when there were none, and with the later value otherwise (`tabState.test.mjs`: `a value set as the page was hidden is sent when it is shown again, unless a later one came`)

#### Scenario: Opened while the holder was cached
- **WHEN** a tab is opened while the only tab that set the value is cached, and that one is shown again
- **THEN** the new tab shows the value (`browser/test/tabState.order.test.mjs`: `a restored tab brings its value to a tab opened while it was cached`)

#### Scenario: An adopted value
- **WHEN** a tab that only received the value is restored while another, restored before it, still shows its initial
- **THEN** both show the value, though the tab that set it is closed (`tabState.order.test.mjs`: `a restored tab brings its value, also one it adopted, to a tab restored while it was cached`)

### Requirement: Broadcast without BroadcastChannel
Where the browser has no `BroadcastChannel`, or refuses one, a `Broadcast`
signal SHALL work as a `Memory` signal of its tab, and development mode SHALL
say so once per tab. Nothing SHALL be emulated through storage.

#### Scenario: No channel
- **WHEN** `BroadcastChannel` is absent, or its constructor throws, and one tab sets the signal and navigates in place
- **THEN** it keeps the value, the other tab keeps its own, and each tab reports once in development (`browser/test/tabState.test.mjs`: `without a channel it is a Memory signal of its tab, said once in development`)

### Requirement: Declaring a leader signal
`rx.Leader(ctx, name)` SHALL return a `Signal[bool]`, declared wherever the
storage kinds are, whose name follows the key rule, whose entries carry the
type of a bool, the value `false` and the binding `["e", NAME]`, and which
takes no initial value. The server SHALL render `false`.

#### Scenario: The entry
- **WHEN** a render declares `Leader(ctx, "sync:orders")` and binds an attribute to it
- **THEN** its marker entry is `[ID,"b",false,["e","sync:orders"]]` and the value is `false` (`rx` `TestLeaderDeclarations`)

#### Scenario: A name outside the rule
- **WHEN** a render declares `Leader` with the name `""` or `a b`
- **THEN** it panics, naming `Leader` and the name (`rx` `TestLeaderDeclarations`)

#### Scenario: A binding that is not a leader's
- **WHEN** the browser reads an entry of binding `e` whose type is no bool, whose value is not `false` or whose name breaks the rule
- **THEN** it is reported, no lock is asked for, and the signal keeps the entry's value (`browser/test/tabState.leader.test.mjs`: `a binding that is no bool with the initial false, or of a bad name, is reported and asks for nothing`)

### Requirement: One tab leads for a name
In the browser a `Leader` signal SHALL be `true` while its tab holds the lock
`templstack:lead.NAME` of the origin (`browser-tabs`), so in at most one tab of
the origin for each name, and `false` before the grant. It SHALL be `false`
while the page that first declares the name in a window is bound, and SHALL
turn `true` only in a later task, so that an `Effect` on it runs when the lead
comes. A page shown in place while the tab already leads SHALL start from
`true`, without a run of its Effects for it. When the leading tab
closes, the tab that has waited longest SHALL lead. A tab SHALL hold the lock,
or its place in the queue, while the layout or the page region on screen
declares the name, and a window SHALL make one request per name for all
declarations. When a navigation in place leaves none, the tab SHALL release the
lock, or give its place up, in a microtask after the swap's task, and the signal
of the page left SHALL read `false`; two pages that both declare the name SHALL
keep the lead without a gap, and a return SHALL ask again at the back of the
queue. A shard's declaration counts for its whole page, also after new content
of the shard drops it. The runtime SHALL NOT take a lock from a tab that holds
it. A tab whose lock another script steals SHALL turn `false` and ask again,
behind the tabs that wait. Whether a tab is visible SHALL NOT matter: a hidden
tab may lead.

#### Scenario: One after another
- **WHEN** three tabs declare one name, and the first closes, then the second is cached and shown again, then the third closes
- **THEN** one is `true` at a time, in the order they asked, the second asking again behind the third (`browser/test/tabState.leader.test.mjs`: `one of three tabs leads; the next one after it closes, or is cached`)

#### Scenario: Navigation in place to a page with the name
- **WHEN** the leading tab declares the names `poll` and `mail` and navigates in place to a page that declares `poll`
- **THEN** the page shows `true` at the bind and after it, the other tab stays `false`, and the window holds the lock of `poll` alone (`browser/test/tabState.leader.test.mjs`: `the declarations of a name in a window share one request, across a navigation in place too`)

#### Scenario: Navigation in place to a page without the name
- **WHEN** the leading tab shows a page without the name, is cached and restored, and later declares it again
- **THEN** the other tab leads, the signal left reads `false`, the restore asks for nothing, and the return waits behind until the other closes (`tabState.leader.test.mjs`: `a page without the name gives the lead up: another tab takes over, and the return waits behind it`)

#### Scenario: A waiting tab leaves the page
- **WHEN** the second of three tabs shows a page without the name and the first closes
- **THEN** the third leads (`tabState.leader.test.mjs`: `a tab that leaves the page while it waits gives its place up`)

#### Scenario: A layout and its pages
- **WHEN** a layout declares `app`, its page `poll` and `app`, and the browser swaps the page region for one without them and back
- **THEN** the lead of `app` stays, that of `poll` goes to the other tab, and the page shown again waits for `poll` (`browser/test/tabState.region.test.mjs`: `the layout's lead stays, the page's goes with the page and is asked for again on the return`)

#### Scenario: In a browser
- **WHEN** Chrome tabs of one page are opened, the leading one is closed, then the next leader goes to the back-forward cache and comes back
- **THEN** exactly one leads at each step, and the restored tab waits (`examples/stored` `TestLeaderInTheBrowser`, built with `e2e`)

#### Scenario: An Effect runs when the lead comes
- **WHEN** a page declares a leader signal and an `Effect` on it, with `navigator.locks`, without it, or where it refuses
- **THEN** the page is bound with `false` and the `Effect`'s function has not run, then the signal turns `true` and the function runs once, with `true` (`browser/test/tabState.leader.test.mjs`: `locks works: the page binds with false, and an Effect runs once when the lead comes`, and the same for `absent` and `refused`)

#### Scenario: The next page in place
- **WHEN** the leading tab navigates in place to a page with the name and an `Effect` on it, and is then cached and restored
- **THEN** the page starts from `true` and the `Effect`'s function does not run, then runs when the lead is had again (`tabState.leader.test.mjs`: `locks works: an Effect of the next page in place starts from the lead the tab has, and does not run for it`, and the same for `absent` and `refused`)

#### Scenario: A view
- **WHEN** the browser renders a view that declares a leader signal, with or without `navigator.locks`
- **THEN** it renders and binds `false`, and shows the lead after (`browser/test/tabState.view.test.mjs`: `locks works: a view renders and binds with false, and shows the lead after`, and the same for `absent`)

### Requirement: A leader in the back-forward cache
A hidden page SHALL give up the lead, or its place in the queue, and turn
`false` before it is kept; shown again from the back-forward cache it SHALL ask
again, behind the tabs that wait, for the names a page on screen still
declares.

#### Scenario: A cached leader
- **WHEN** the leading tab is hidden into the cache
- **THEN** it turns `false`, holds no lock or channel, and another tab leads (`browser/test/tabState.leader.test.mjs`: `one of three tabs leads; the next one after it closes, or is cached`; `browser/test/tabLock.test.mjs`: `a cached page neither leads nor waits; shown again it asks again, at the end`; `examples/stored` `TestLeaderInTheBrowser`)

### Requirement: A leader without Web Locks
Where the browser has no lock manager, as on plain HTTP outside localhost, or
refuses a lock, every tab SHALL lead, turning `true` in a later task as with a
granted lock ("One tab leads for a name"), and development mode SHALL say so
once per tab with the cause.

#### Scenario: No locks
- **WHEN** `navigator.locks` is absent or a request is refused, with three tabs
- **THEN** all three are `true` and each reports once in development (`browser/test/tabState.leader.test.mjs`: `without locks every tab leads, said once per tab in development`; in Chrome with `navigator.locks` removed, `examples/stored` `TestLeaderWithoutLocks`)

### Requirement: A leader signal is read-only
No code SHALL set a `Leader` signal. `templstack generate` SHALL refuse a
`Set`, a `SetOptimistic`, a `Bind` and a `BindGroup` of one, in a handler and an
`Effect`'s function too, followed through variables and the fields of a struct a
variable holds, with `CALL writes a leader signal, WHICH, which is read-only:
the browser sets it when this tab leads; set a State instead`, `WHICH` being
`the key "NAME"` or `a key not known at generation`; a write that runs while a
template renders SHALL be followed through parameters as one of stored state is.
A `Set` or `SetOptimistic` that reaches the server's render SHALL panic with
`rx.Signal.METHOD: the leader signal "NAME" is the browser's alone: no code sets
it`. A write the generator cannot follow, such as a handler's `Set` of a parameter
or an input that a `Bind` of a parameter binds, SHALL be refused in the
browser: the value stays, a bound field SHALL show it again, and it is reported
once per window and name as `the leader signal "NAME" is read-only`.

#### Scenario: Refused at generation
- **WHEN** templates set, guess or bind a leader signal in a handler, an `Effect`, a Go function, through a variable, a struct's field and a parameter while rendering
- **THEN** generation fails at each call with the message, and a handler that sets its parameter is not refused (`internal/templgen` `TestErrors` case `leaderset`, `testdata/errors/leaderset`)

#### Scenario: Refused on the server
- **WHEN** a render calls `Set` or `SetOptimistic` on a leader signal
- **THEN** it panics with the message of the method (`rx` `TestLeaderDeclarations`)

#### Scenario: Refused in the browser
- **WHEN** in a tab that does not lead a handler sets `true` on the signal, and code sets it and guesses `true`
- **THEN** the signal stays `false`, one error is reported, and the tab still turns `true` when it comes to lead (`browser/test/tabState.leader.test.mjs`: `a write is refused, reported once, and the value stays`)

#### Scenario: A details element
- **WHEN** the visitor opens or closes a `<details>` bound to a signal that refuses the write
- **THEN** the element is put back at once and still follows the signal (`browser/test/model.details.test.mjs`: `a details element whose write is refused is put back, open or closed`)

### Requirement: Broadcast and Leader in the generator
The generator SHALL accept `Broadcast` and `Leader` wherever it accepts
`Memory`: a page's view declares them with `b.stored("b", KEY, TYPE, INITIAL)`
and `b.stored("e", NAME, "b", (false))`, also in a component the page calls and
under a computed key, and a read or a `Derived` over a leader starts from
`false`. Declared inside a block they SHALL stop the page's view, and a page
marked `csr=false` SHALL refuse them (`page-modes`). Declarations of a
`Broadcast` key SHALL take part in the agreement across the module as those of
`Memory` do ("Handles and direct calls of one key agree across the module"); a
`Leader` has nothing to agree on. The names `Broadcast`, `Leader` and
`NewBroadcastState` collide as the other names of package `rx` do in a package
that imports it with a dot.

#### Scenario: The views
- **WHEN** pages declare `Broadcast` and `Leader` under constant and computed keys, read them in text, blocks, a `Derived`, an `Effect`, a resource's argument and a deferred shard
- **THEN** each has a view with those `b.stored` declarations, and a read from a leader starts from `false` (`internal/templgen` `TestTabSignalViews`, `testdata/tabstate/tabstate.golden`: `Shared`, `Leads`)

#### Scenario: Inside a block
- **WHEN** a page declares `Broadcast` or `Leader` inside an `if` over state
- **THEN** it has no view, its stop saying to declare it at page level (`TestTabSignalViews`: `LateShared`, `LateLeads`)

#### Scenario: The names taken
- **WHEN** a package that imports `rx` with a dot declares `Broadcast`, `Leader` or `NewBroadcastState`
- **THEN** generation reports each as already declared through the dot import (`internal/templgen` `TestCollisionNames`, `testdata/errors/collisionnames`)

#### Scenario: The browser renders the server's bytes
- **WHEN** a layout and its page declare one `Broadcast` key, the page declares a `Leader` and reads both in text, an attribute, a `Derived`, blocks and rows, and a block over a `Broadcast` signal is set in the browser to several values
- **THEN** the view renders what the server renders, with no lead, and the block renders as the server renders it with that value as initial (`internal/coherence/pages` `TestPagesCoherence`, `/player/tabs`; `internal/coherence/blocks` `TestSiblingSteps`, case `BroadcastRows`; `examples/stored` `TestTabs`, `TestDifferStored`)
