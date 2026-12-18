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
classes and styles alike. After each page is bound the runtime SHALL
set `data-templstack-stored` on `<html>`.

#### Scenario: No flash after bind
- **WHEN** the stored value differs from `initial` and the page is bound
- **THEN** every binding reading the signal already shows the stored value, and `<html>` carries `data-templstack-stored`

#### Scenario: Deferred shard
- **WHEN** a shard placed with `Defer` takes the signal as an argument
- **THEN** its first request carries the stored value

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
storage.

#### Scenario: Set in a template
- **WHEN** a template runs `{{ favs.Set([]string{"x"}) }}` on a `LocalStorage` signal
- **THEN** the render fails with a message saying to set it in an event handler or an Effect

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
When reading storage, a bare JSON number SHALL be accepted where an `int` is
declared if it is a safe integer, and where a `float64` is declared if it is
finite, at any depth of slices and structs; any other number there SHALL
read as `initial`. Writes SHALL keep the wire's strings, every other type
SHALL stay strict, and values that travel between server and browser SHALL
NOT change.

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
