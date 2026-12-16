## MODIFIED Requirements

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

## ADDED Requirements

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
