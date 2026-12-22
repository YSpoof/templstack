## MODIFIED Requirements

### Requirement: A form declares its time limit
`ui.NewForm` SHALL take an optional `ui.TimeLimit(d)` among its options. It
SHALL set how long the browser waits for the answer of a submission in place,
as "A form submission in place has a time limit" of `browser-runtime` says,
in whole milliseconds rounded down; for a submission with files it SHALL set
the wait for the answer once the body is sent, not the stall rule.
`ui.TimeLimit(ui.NoLimit)` SHALL lift it. A duration out of the range of
procedures' (1 ms to 2^31-1 ms, else `ui.NoLimit`) and a second
`ui.TimeLimit` SHALL panic at start-up with a message naming the form
(`ui: form "x": ...`), and the form SHALL NOT be registered. The limit SHALL
travel as the eighth member of the form's marker `data-ts-form` and of its
descriptor, in whole milliseconds from 1 to 2^31-1, `0` for `ui.NoLimit` (no
payload carries a negative number: "A payload in an HTML comment is JSON after
unescaping" of `page-rendering`), and nothing for the default: a form without
it writes neither, so a page rendered without it is as it was. The runtime and
the server's reader of a table SHALL read `0` as no limit, which sets no timer,
and SHALL refuse a marker or a descriptor whose eighth member is below 0,
above 2^31-1 or not a whole number, and the runtime SHALL skip the form.

#### Scenario: Marker and descriptor of limited forms
- **WHEN** a form is declared with `ui.TimeLimit(2*time.Minute)`, another with `ui.TimeLimit(ui.NoLimit)` and a third without
- **THEN** the marker of the first ends with `120000`, the second with `0`, and the third is its name alone; the descriptors read the same eighth member and the third has seven (`ui` `TestFormTimeLimitMember`)

#### Scenario: Out of range or twice
- **WHEN** a form is declared with `ui.TimeLimit(-time.Second)` or with two `ui.TimeLimit`
- **THEN** the program panics while starting, naming the form (`ui: form "x": ui.TimeLimit(-1s) is out of range`, `ui: form "x" is declared with 2 ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

#### Scenario: The server reads a descriptor of eight members
- **WHEN** a signal table holds the descriptors `["f",false,0,null,null,null,null]`, the same with `300`, `0` or `2147483647` as the eighth member, and the same with `-1`, `-2`, `2147483648`, `1.5`, `"300"` or a ninth member
- **THEN** the first four are accepted and the others refused, and a descriptor with `TimeLimit: 300` writes a marker of eight members (`internal/render` `TestFormDescriptorTimeLimit`)

#### Scenario: The browser reads descriptors and markers
- **WHEN** the browser reads the table's descriptors with `300`, `0`, `-1`, `-2`, `2^31`, `1.5`, `"300"` and `null` as the eighth member, and binds forms whose marker ends with `300`, `0`, `-1` and `-2`
- **THEN** `300` and `0` are read and the others refused, a marker with `300` or `0` binds and one with `-1` or `-2` is skipped with a console error, and a form's marker is its entry with every list written before the limit (`browser` `limit.wire.test.mjs`: `a form descriptor of eight members holds a time limit`, `a form marker whose limit is negative is malformed and skipped: 0 is none`, `a form's marker carries its limit last, with every list before it`)

#### Scenario: No limit in a table comment
- **WHEN** a table comment holds the descriptors of a form declared with `ui.TimeLimit(ui.NoLimit)`, one with `300` and one without a limit
- **THEN** the comment's text holds no `-` and is JSON, the descriptors end with `0`, `300` and the seventh member, the server's reader takes it, the marker of the first has `0` as its eighth member, and the browser reads the first as no limit, the second as 300 ms and the third as the default (`internal/render` `TestFormLimitInComment`; `browser` `limit.wire.test.mjs`: `a table comment's procedures and forms without a limit read as none`)
