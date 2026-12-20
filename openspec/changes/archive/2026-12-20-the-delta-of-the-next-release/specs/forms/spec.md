## MODIFIED Requirements

### Requirement: The author's selected in a form's select is its initial state
On an option of a select with `f.Field`, a `selected` the author writes
(plain, `selected?={ … }` or in a conditional attribute) SHALL be the form's
initial state, for instance an edit form's: it SHALL show only while nothing
was sent. Once a failed submission sent something, the sent value SHALL win
and the author's `selected` SHALL be off, so that never two options are
selected, and a second submission sends what the visitor picked. Generation
SHALL NOT refuse it, as it does on a select bound with `Bind`. One limit
stands: options a block inside the select renders (an `if` or a `for` over
state there) are not marked, so after a failed submission they show the
author's initial option, not the one sent; the whole select goes inside the
block, or the options outside one (`docs/bindings.md`, `docs/formfields.md`).

#### Scenario: Initial and sent
- **WHEN** a form's select has options `free`, `pro` and `team` whose `selected` is `selected?={ c == initial }` with `initial` `team`, and is rendered first, then after a failed submission that sent `pro`, then one that sent `gold`
- **THEN** the first render marks `team` only, the second marks `pro` only and the third marks none (`internal/templgen/pagetest` `TestFormSelectShowsWhatWasSent`; `rx/ref` `TestOptionInitialRef`)

#### Scenario: Plain, conditional and in a condition
- **WHEN** a form's select writes `selected`, `selected?={ initial == "pro" }` and `if initial == "pro" { selected }` on its options
- **THEN** generation succeeds and each is written while the select marks nothing (`internal/templgen` `TestGolden` case `boundselect`, template `Form`; `browser` `boundSelect.test.mjs`, "a form's select keeps the author's selected while nothing was sent")
