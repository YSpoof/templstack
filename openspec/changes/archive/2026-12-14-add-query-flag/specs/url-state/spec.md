# Spec Delta

## ADDED Requirements

### Requirement: Presence flags
`QueryFlag(ctx, key)` SHALL return a `bool` signal of the render that is URL
state under `key` by presence: true when the address holds exactly one
well-formed pair with the key, whatever its value; false otherwise (none,
repeated, over the length limit). Both sides SHALL read it by one rule,
pinned in the shared table. Its key and place SHALL follow `Query`'s rules.

#### Scenario: Empty value
- **WHEN** `/?add=` is requested and the page declares `QueryFlag(ctx, "add")`
- **THEN** the page renders with the flag true

#### Scenario: Absent key
- **WHEN** `/` is requested
- **THEN** the flag is false

#### Scenario: Any value
- **WHEN** `/?add=false` is requested
- **THEN** the flag is true

#### Scenario: Repeated flag
- **WHEN** `/?add&add=1` is requested
- **THEN** the flag is false on the server and in the browser

### Requirement: Writing a presence flag
Setting a flag true SHALL write the key with an empty value (`key=`) where
its pair was, or appended, unless the address already reads true, which
SHALL be left as it is; setting it false SHALL remove every pair of the key.
History entries, the spacing of writes, pending writes, back and forward and
links that change only URL state SHALL treat a flag as any URL state.

#### Scenario: Open
- **WHEN** a handler on `/` runs `add.Set(true)`
- **THEN** 300 ms later the address is `/?add=`, and history holds no new entry

#### Scenario: Close
- **WHEN** the flag is set false on `/?sort=new&add=`
- **THEN** the address becomes `/?sort=new`

#### Scenario: A value is kept
- **WHEN** the address is `/?add=1` and the flag, true, is set true again or another key is written
- **THEN** the pair stays `add=1`

#### Scenario: Link to the flag
- **WHEN** a visitor on `/` clicks `<a href="/?add=">`
- **THEN** the flag is true, a history entry was added and the page was not fetched; back sets it false

## MODIFIED Requirements

### Requirement: Keys of URL state
A key SHALL be a constant string of an ASCII letter followed by ASCII
letters, digits, `-`, `_` and `.`, at most 32 bytes, by the same rule in the
generator, the render and the browser, pinned in one shared table. One render
SHALL declare a key at most once, counting `Query` and `QueryFlag` together;
a second declaration SHALL fail the render with a message that names the
key.

#### Scenario: Reserved form
- **WHEN** a template declares `Query(ctx, "_form", "")`
- **THEN** generation fails and names the key rule

#### Scenario: Key declared twice
- **WHEN** a layout and its page both declare `Query(ctx, "q", "")`
- **THEN** the render fails with a message naming `q`

#### Scenario: A flag and a value on one key
- **WHEN** a page declares `Query(ctx, "add", "")` and `QueryFlag(ctx, "add")`
- **THEN** the render fails with a message naming `add`
