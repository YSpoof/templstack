## MODIFIED Requirements

### Requirement: One signal table per page or shard answer
A page that `ui.Page` renders, whose markers captured a signal, derived value
or form, or whose shards created a signal with `State`, SHALL hold one signal
table, a comment `ts= TOKEN TABLE` with the render's token, just before the
body's real end tag (else before `</html>`, else at the end). A shard answer
SHALL end with its own. A render that captured none and created no signal in
a shard SHALL write none.

#### Scenario: Counter page
- **WHEN** the counter page is rendered
- **THEN** it holds exactly one `<!--ts= TOKEN` comment, with the page's token, directly before `</body>`

#### Scenario: Page without captures
- **WHEN** a page whose markers capture no signal, derived value or form, and that places no shard creating a signal, is rendered
- **THEN** it holds no signal table and its bytes are those of today

#### Scenario: Page signal no marker captures
- **WHEN** a page outside every shard creates `State(ctx, 1)` that no marker captures
- **THEN** its table has no entry for that signal

#### Scenario: Body end tag in raw text
- **WHEN** a `script`, a `textarea` or a `noscript` element after the body's content holds the text `</body>`
- **THEN** the table stands before the body's real end tag

#### Scenario: Body end tag the search cannot see
- **WHEN** an author writes `</body>` as text inside a `plaintext` element and no real body end tag follows
- **THEN** the browser receives the table as text, no marker that refers to it binds, and one console error says the signal table is missing

## ADDED Requirements

### Requirement: Uncaptured shard state in the table
A signal created with `State` in a shard scope that no marker captures SHALL
have an entry after those of the captured values, holding the value it has
when the render ends. One created while the render writes into nothing (a
discarded fallback) SHALL have none.

#### Scenario: Uncaptured state set during the render
- **WHEN** a shard creates `n := State(ctx, 1)`, no marker captures it, and the render calls `n.Set(2)`
- **THEN** the table's last entry holds `n` with `2`

#### Scenario: State of a discarded fallback
- **WHEN** a shard rendered again places a deferred shard whose fallback creates a signal no marker captures
- **THEN** the answer's table holds no entry for that signal
