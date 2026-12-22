## ADDED Requirements

### Requirement: A payload in an HTML comment is JSON after unescaping
A payload carried in an HTML comment (the signal table `<!--ts= TOKEN TABLE-->`
with the payloads of its derived values, its descriptors and its outcome, and a
shard's start comment with its payload) is written with `-`, `<`, `>` and `&`
as `\u002d`, `\u003c`, `\u003e` and `\u0026` (requirement "The table echoes the
request's values, and cannot be broken out of"). Those escapes are valid only
inside a JSON string, so no writer SHALL emit a negative bare number: a number
that can be negative travels as a string (an integer or a float in a payload),
and a time limit travels as a whole number from 0, `0` for no limit
(`ui.NoLimit`), so that the escaping of `-`, `<`, `>` and `&` only ever falls
inside strings and the comment's text, after the browser's unescaping, is JSON
that the runtime and the test client parse.

#### Scenario: A procedure without a limit in a table comment
- **WHEN** procedures of every shape of a time limit (`ui.NoLimit` with a policy, with `ui.Refreshes` of a resource, with `ui.Refreshes` of a shard, a limit of 180000 ms, the longest limit, a policy alone) are captured inline and by a derived value in a table comment
- **THEN** each entry is `["a","drop",0]`, `["c","queue",[],["s"],0]`, `["d","overlap",["sh"],0]`, `["b","overlap",180000]`, `["e","latest",2147483647]` or `["f","drop"]`, the comment's text holds none of `-`, `<`, `>` and `&` after the escaping, it is JSON, and the server's reader takes it (`internal/render` `TestProcLimitInComment`)

#### Scenario: A form without a limit in a table comment
- **WHEN** forms declared with `ui.TimeLimit(ui.NoLimit)`, with `300` ms and without a limit are used in a render with a table comment
- **THEN** the member `d` is `[["f",false,0,null,null,null,null,0],["g",false,0,null,null,null,null,300],["h",false,0,null,null,null,null]]`, it is JSON and the server's reader takes it, and the marker of the first has `0` as its eighth member (`internal/render` `TestFormLimitInComment`)

#### Scenario: Every number that can be negative
- **WHEN** a render with a table comment holds captures of every kind that writes a number (signals and plain values of every encoded kind, among them `-5`, `-2.5`, `-0`, `1e-7`, negative infinity, `NaN`, `math.MinInt` and slices of negative integers; procedures of every limit; a resource with `limit=0`; references; a shard; a form with errors, with an upload limit and with a time limit; derived values), resource results read with arguments and values that hold `-`, a view recorded for the page, and a failed submission whose input and texts hold negative numbers and `-`
- **THEN** the table comment is one comment whose text holds none of `-`, `<`, `>` and `&` and is JSON, holds the members `s`, `f`, `r`, `v`, `d` and `o`, and each marker payload stays JSON once escaped as a comment (`internal/render` `TestCommentPayloadsStayJSON`)

#### Scenario: The test client reads the table
- **WHEN** the table comment of a page holds a procedure entry and a form descriptor of `ui.TimeLimit(ui.NoLimit)`, written by the writers through the escaping
- **THEN** the test client reads the table and resolves a shard's placement from it (`ui/uitest` `TestNoLimitProcedureInTable`)

#### Scenario: The runtime reads a limit that was escaped
- **WHEN** the runtime parses the tables of `TestProcLimitInComment` and `TestFormLimitInComment` as the page writes them, and the text `[["a","drop",\u002d1]]`, and reads procedure entries whose limit is `-1`, `-2`, `1.5` or `2^31`
- **THEN** the tables are read, an entry with `0` reads as no limit and one without a limit as the default, the text with `\u002d1` bare is a syntax error, and the entries with the other limits are refused as `procedure expected` (`browser` `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`)

#### Scenario: A wire 0 arms no timer
- **WHEN** a procedure's entry ends with `0` and a form's marker ends with `0`, and time passes: ten minutes for the call, 2^31-1 ms for the form and for the call, ten minutes after its body is sent for a submission with files
- **THEN** no timer is set, they stay pending and nothing failed or was aborted (`browser` `procedure.limit.test.mjs`: `an entry's own limit: 100 ms fails at 100 ms, none never fails and sets no timer`; `form.limit.test.mjs`: `a marker's limit of 300 ms fails then; 0 sets no timer`; `limit.rest.test.mjs`: `files under ui.NoLimit: once the body is sent no answer timer runs`)

#### Scenario: A page in a real browser
- **WHEN** the coherence pages, whose procedure `Rename` and form `Profiles` are declared with `ui.TimeLimit(ui.NoLimit)`, are rendered and loaded in a browser
- **THEN** their markers bind and the table is read (`internal/coherence/pages` `TestPagesCoherence`, run at integration)
