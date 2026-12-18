## ADDED Requirements

### Requirement: Declaring memory signals
`rx.Memory(ctx, key, initial)` SHALL return a `Signal[T]` with the key rule,
the types, the limits and the agreement of `LocalStorage` and
`SessionStorage`, whose entries carry the binding `["m", KEY]`. Its keys SHALL
be its own: a `Memory` key and a storage key of the same name SHALL be two
signals. The server SHALL render `initial`, and `Set` during a render SHALL
panic as for the storage kinds.

#### Scenario: Declarations that disagree
- **WHEN** one render declares `Memory(ctx, "n", 1)` and `Memory(ctx, "n", 2)`
- **THEN** the render panics with `Memory: key "n" declared in this render with another type or initial value`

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
refuse it.

#### Scenario: Inside a block
- **WHEN** a page declares `Memory` inside an `if` over state
- **THEN** the page has no view, its stop naming `Memory`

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
and SHALL write nothing to `localStorage` or `sessionStorage`.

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
