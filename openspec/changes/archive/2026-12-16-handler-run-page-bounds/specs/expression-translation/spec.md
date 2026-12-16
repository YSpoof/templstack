## MODIFIED Requirements

### Requirement: Translating ui.CopyText
`ui.CopyText(text)` SHALL translate to `(await $.copyText(run$, text))`, a
`bool`, with the run the root literal declares, and make the root literal
asynchronous, as a procedure call does. It SHALL count as a wait for the
placement of `e.PreventDefault()` and for shared functions. It SHALL be
refused in a nested function literal, outside a handler or `Effect`
function, and in a package function.

#### Scenario: Copy as a condition
- **WHEN** `func() { if ui.CopyText(code.Get()) { copied.Set(true) } else { failed.Set(true) } }` is translated
- **THEN** the output is an `async` handler `(e$, run$)` whose condition is `(await $.copyText(run$, code.get()))`

#### Scenario: Copy in a nested literal
- **WHEN** `func() { later := func() { ui.CopyText("x") }; later() }` is translated
- **THEN** it is refused with "calling ui.CopyText in a nested function literal"

#### Scenario: Copy in a reactive value
- **WHEN** `ui.CopyText("x")` is translated as a reactive value
- **THEN** it is refused with "calling ui.CopyText outside a handler"
