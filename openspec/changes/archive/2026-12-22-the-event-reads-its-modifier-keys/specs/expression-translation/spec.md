## ADDED Requirements

### Requirement: Translating the modifier keys
`e.CtrlKey()`, `e.ShiftKey()`, `e.AltKey()` and `e.MetaKey()` SHALL translate
to the event view's `ctrlKey`, `shiftKey`, `altKey` and `metaKey`, wherever a
pointer fact of the event translates, also in a handler of `on.Window` or
`on.Document`.

#### Scenario: A click that a modifier leaves alone
- **WHEN** `func(e rx.Event) { if e.TargetMatches("a") && !e.CtrlKey() && !e.MetaKey() && !e.ShiftKey() || e.AltKey() { count.Set(1) } }` is translated
- **THEN** the output reads `e.ctrlKey()`, `e.metaKey()`, `e.shiftKey()` and `e.altKey()` (`internal/transpile` `TestEventSources`: `modifiedClick`)
