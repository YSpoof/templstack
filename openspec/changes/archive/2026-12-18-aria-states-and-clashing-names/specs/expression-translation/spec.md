## ADDED Requirements

### Requirement: strconv.FormatBool translates
`strconv.FormatBool(b)` SHALL translate to a call of `$.formatBool` and give
`"true"` or `"false"` in the browser, as Go does. An ARIA state written
`aria-NAME={ strconv.FormatBool(cond) }`, or `aria-NAME={ If(cond, "page",
"false") }`, SHALL be a binding that follows state in a view, as on the
server.

#### Scenario: The call
- **WHEN** `strconv.FormatBool(flag.Get())` is translated
- **THEN** the source is `(flag) => $.formatBool(flag.get())` (`internal/transpile` `TestStdSources`: `stdFormatBool`)

#### Scenario: Both values
- **WHEN** `$.formatBool` gets `true` and `false`
- **THEN** it gives `"true"` and `"false"` (`browser/test/expr.test.mjs` `formatBool`)

#### Scenario: An ARIA state in a view
- **WHEN** a page's view writes `aria-current={ If(n == current.Get(), "page", "false") }` in a loop and `aria-busy={ strconv.FormatBool(results.Pending()) }` on a section
- **THEN** each is a `b.attr` binding of the view that reads the state (`internal/templgen` `TestAriaStates`)
