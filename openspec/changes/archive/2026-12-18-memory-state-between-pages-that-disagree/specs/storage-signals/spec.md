## MODIFIED Requirements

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

## ADDED Requirements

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
