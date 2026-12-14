## MODIFIED Requirements

### Requirement: Derived value written once per payload
In a render without a signal table, a derived value that the captures of one
binding reach several times SHALL be written in full once in that binding's
payload and referred to by its identity afterwards. The browser SHALL create
one computation for it.

#### Scenario: Derived value captured twice
- **WHEN** a reactive text reads `total.Get()` and `double.Get()`, where `double` is derived from `total`
- **THEN** the binding's payload defines `total` once and refers to it the second time, and the browser computes `total` once per change

## ADDED Requirements

### Requirement: Derived value written once per render
In a page or shard answer with a signal table, a derived value that the
render's markers capture SHALL be written in full once, in the table, as
`[id, "=", REF, PAYLOAD]`, and referred to as `[id]` by every marker and by
the payloads of other derived values. The browser SHALL create one
computation for it.

#### Scenario: Derived value captured twice on a page
- **WHEN** a page's reactive text reads `total.Get()` and `double.Get()`, where `double` is derived from `total`
- **THEN** the page's table defines `total` once, both payloads refer to it by `[id]`, and the browser computes `total` once per change

#### Scenario: Chain of derived values
- **WHEN** `a` is a signal, `b` is derived from `a`, `c` from `b`, one text reads `c` and a second text reads `c + b`
- **THEN** both texts follow `a` when it changes

#### Scenario: Derived value that captures itself
- **WHEN** a table's derived entry refers, through other entries, to its own identity
- **THEN** the bindings that read it are skipped and reported, and the runtime does not loop
