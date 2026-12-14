## ADDED Requirements

### Requirement: Emitting events from a procedure
`cx.Emit(name)` and `cx.Emit(name, detail)` inside a procedure SHALL add the
event to the call's answer, in the order of the calls, in the header
`X-Templstack-Emit`: a JSON array of `[name, detail]` pairs in printable
ASCII, the detail the empty string when none was given. The header SHALL be
written on the 200 answer and on the 204 redirect answer, and not when the
procedure panics. A detail that is not valid UTF-8 SHALL be sent with each
invalid sequence replaced by U+FFFD.

#### Scenario: Toast from a procedure
- **WHEN** a procedure calls `cx.Emit("app:toast", "saved")` and returns
- **THEN** the answer carries `X-Templstack-Emit: [["app:toast","saved"]]`

#### Scenario: Emit and redirect
- **WHEN** a procedure calls `cx.Emit("app:toast", "welcome")` and `cx.Redirect("/account")`
- **THEN** the 204 answer carries both headers

#### Scenario: Invalid UTF-8 in a detail
- **WHEN** a procedure emits a detail holding the byte `0xff`
- **THEN** the header holds `\ufffd` in its place

#### Scenario: Text outside ASCII
- **WHEN** a procedure emits the detail `olá ✓`
- **THEN** the header holds `ol\u00e1 \u2713`

### Requirement: Emitted events are checked
An emitted name SHALL follow the application event name rule: a valid event
name of at most 64 bytes holding `-`, `:` or `.`, not starting with
`templstack:` in any case. An answer SHALL hold at most
8 events, details of at most 256 bytes and a header of at most 4096 bytes.
Otherwise, and for a second detail, the call SHALL answer 500, logged with
the procedure and the reason, never the detail.
`browser/testdata/procedures.json` SHALL pin the rule and the limits.

#### Scenario: Standard event name
- **WHEN** a procedure calls `cx.Emit("click")`
- **THEN** the answer is a 500 and the log names the procedure and the rule

#### Scenario: Too many events
- **WHEN** a procedure emits 9 events
- **THEN** the answer is a 500

#### Scenario: Detail too long
- **WHEN** a procedure emits a detail of 257 bytes
- **THEN** the answer is a 500 and the log does not hold the detail

#### Scenario: Event of the framework
- **WHEN** a procedure calls `cx.Emit("Templstack:navigate")`
- **THEN** the answer is a 500 and the log names the rule
