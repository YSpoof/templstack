## ADDED Requirements

### Requirement: Identities of the page region
A signal or derived value created in the page region SHALL get the identity
`"0:N"`, N its order in the region, and a shard placed in the region the
instance `"0.M"`; the identities outside the region SHALL NOT depend on
what the region creates. The region SHALL NOT be a shard: its signals take
any type, are not held for shard requests, and may be URL state or
snapshots.

#### Scenario: Layout identities apart from the page
- **WHEN** two pages of one layout create 1 and 30 signals, and the layout creates one after `{ children... }`
- **THEN** the layout's signal has the same identity on both pages, and the pages' signals are `"0:0"`, `"0:1"`, ...

#### Scenario: A shard in the region
- **WHEN** a page inside a layout places a shard
- **THEN** its instance is `"0.1"` and its signals `"0.1:N"`

### Requirement: The page region
The generated route handler SHALL render a page or error page that has at
least one layout inside `ui.PageRegion`, which writes
`<!--ts& TOKEN page-->` before the page's output and `<!--/ts& TOKEN-->`
after it. A page without layouts SHALL have none. Visitor text cannot form
the comments, and markup without the render's token is not a region.

#### Scenario: Region around the page
- **WHEN** a page inside the root layout is rendered
- **THEN** its output stands between the two region comments of the render's token

#### Scenario: A page that writes the document
- **WHEN** a page without layouts is rendered
- **THEN** the document starts with `<!DOCTYPE html>` and holds no region comment

### Requirement: The frame digest
A page with exactly one region SHALL announce on the framework's script
element `data-templstack-frame`, 128 bits of SHA-256 in hex over the bytes
before the head, the body outside the region and the layouts' entries of
the signal table, without the render's token and nonce. A page whose
layouts place their children twice or not at all SHALL announce none.

#### Scenario: Children twice or not at all
- **WHEN** a layout places `{ children... }` twice or not at all
- **THEN** the page announces no frame digest

### Requirement: What the frame digest tells apart
Two renders whose layouts' output is the same SHALL announce the same frame
digest, whatever their regions hold. Any difference in the layouts' output,
the html or body attributes or the layouts' signal values SHALL give
another. The head digest SHALL NOT change because of the frame.

#### Scenario: Frame digest equal
- **WHEN** two pages of one layout chain are rendered with the same data, with other content, size and identities in their regions
- **THEN** they announce the same frame digest

#### Scenario: Frame digest differs
- **WHEN** a layout's nav item, a text read from the session, an `aria-current` computed from the path, a signal's initial value, a marker's capture, or the `<body>` or `<html>` attributes differ
- **THEN** the frame digests differ
