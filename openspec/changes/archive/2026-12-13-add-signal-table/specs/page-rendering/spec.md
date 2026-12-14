## MODIFIED Requirements

### Requirement: Bindings in the HTML
For each reactive value, reactive attribute and event handler, the HTML SHALL
carry the rendered initial value, a reference to the expression's JavaScript,
and the values the expression captured. In a `ui.Page` page or a shard
answer, a captured signal, derived value or form SHALL be written as a
reference to the render's signal table; elsewhere with its value, as before.
None of this SHALL be executable script, and none SHALL be able to end the
comment or attribute that holds it.

#### Scenario: Initial value without JavaScript
- **WHEN** a page with `@Text(count.Get())` is loaded with JavaScript disabled
- **THEN** the initial count is visible

#### Scenario: Hostile captured string
- **WHEN** a reactive expression captures a string holding `--><script>alert(1)</script>`
- **THEN** the HTML holds no `script` element from that string and the browser receives the string unchanged

#### Scenario: Hostile signal value
- **WHEN** a signal captured by a handler of a page holds `--><script>alert(1)</script>` and U+2028
- **THEN** the signal table holds no `-->`, `<` or `>` from that value, the HTML holds no `script` element from it, and the browser's signal holds the string unchanged

#### Scenario: Signal in a page binding
- **WHEN** a button's handler on a page captures the signal of identity 0 holding `3`
- **THEN** the button's marker holds `[0]` and the page's signal table holds `[0,"i","3"]` under `s`

#### Scenario: Static output
- **WHEN** a component with `@ui.Scripts()` and a counter is rendered through `ui.NewContext` into a string
- **THEN** its markers hold `[0,"i","0"]` as before this change, it holds no signal table, and served as a page it binds

## ADDED Requirements

### Requirement: One signal table per page or shard answer
A page that `ui.Page` renders, whose markers captured a signal, derived value
or form, SHALL hold one signal table, a comment `ts= TOKEN TABLE` with the
render's token, just before the body's real end tag (else before `</html>`,
else at the end). A shard answer SHALL end with its own. A render that
captured none SHALL write none.

#### Scenario: Counter page
- **WHEN** the counter page is rendered
- **THEN** it holds exactly one `<!--ts= TOKEN` comment, with the page's token, directly before `</body>`

#### Scenario: Page without captures
- **WHEN** a page whose markers capture no signal, derived value or form is rendered
- **THEN** it holds no signal table and its bytes are those of today

#### Scenario: Body end tag in raw text
- **WHEN** a `script`, a `textarea` or a `noscript` element after the body's content holds the text `</body>`
- **THEN** the table stands before the body's real end tag

#### Scenario: Body end tag the search cannot see
- **WHEN** an author writes `</body>` as text inside a `plaintext` element and no real body end tag follows
- **THEN** the browser receives the table as text, no marker that refers to it binds, and one console error says the signal table is missing

### Requirement: Each value written once per render
A signal, derived value or form SHALL have one entry in its render's
table, whatever the number of markers that capture it, so the size of a
page or answer grows with the number of markers plus the size of these
values, not with their product.

#### Scenario: Rows captured by every row
- **WHEN** the rows shard of `examples/formrows` renders 1000 rows whose buttons each capture the rows' signal and the form
- **THEN** the rows' value and the form's errors occur once in the answer, which is under 4 MB where it was 130 MB, and the handler takes under 2 seconds

#### Scenario: Failing rows
- **WHEN** a submission of 50 rows of `examples/formrows` fails with an error on every row
- **THEN** the form's error map occurs once in the 422 page, which is under 300 KB where it was 2 MB

#### Scenario: Linear size
- **WHEN** a page render writes N handler markers that capture one signal whose encoded value has S bytes
- **THEN** doubling N adds less than N times the size of one marker without its value, and doubling S adds less than 2S bytes

### Requirement: The table holds the value the render first wrote
A table entry SHALL hold the signal's value, or the form's errors, as they
were when the render wrote the first marker capturing it. A `Set` or a
change in place later in the render SHALL NOT change the entry; content
rendered after it shows the new value as rendered text.

#### Scenario: Set between two markers
- **WHEN** a page writes a reactive text of `n` holding `1`, calls `n.Set(2)`, and writes a second reactive text of `n`
- **THEN** the table holds `1`, the second text shows `2` as rendered, and the browser's `n` starts at `1` without rewriting either text

#### Scenario: Marker of a discarded fallback
- **WHEN** a shard rendered again places a deferred shard whose fallback captures a signal no other marker captures
- **THEN** the answer's table holds no entry for that signal
