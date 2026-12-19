## ADDED Requirements

### Requirement: Translating ui.CopyTextOf
`ui.CopyTextOf(ref)` SHALL translate to `(await $.copyText(run$, ref))` with
the ref's object, a `bool`, as `ui.CopyText` does: with the run the root
literal declares, making it asynchronous, counting as a wait for
`e.PreventDefault()` and for shared functions. It SHALL be refused in a
nested function literal, outside a handler or `Effect` function and in a
package function, as `ui.CopyText` is.

#### Scenario: Copy a ref, an id, a condition, an Effect
- **WHEN** a handler copies a captured ref and sets a signal, copies `rx.ElementByID("invite")`, uses the answer as a condition, and an `Effect` function copies a ref
- **THEN** each is `(await $.copyText(run$, …))` with the ref's object, `$.byID("invite")` for the id, in an `async` handler or Effect function (`internal/transpile` `TestCopyTextOf`)

#### Scenario: Refused where ui.CopyText is
- **WHEN** `ui.CopyTextOf` is translated as a reactive value, in a nested function literal, in a package function a handler calls, or before `e.PreventDefault()`
- **THEN** it is refused: "calling ui.CopyTextOf outside a handler", "calling ui.CopyTextOf in a nested function literal", "calling ui.CopyTextOf in a package function", "would run after the event was handled" (`internal/transpile` `testdata/rejected/copytextof.go`)
