# Spec Delta

## ADDED Requirements

### Requirement: Event in window and document handlers
Inside a window or document handler, `e.Key()` SHALL return the key of a
keyboard event, as for elements. `e.Value()` and `e.Checked()` read the
element a handler is on, which a window or document handler does not have:
they SHALL be an error at generation inside a wrapper, with a message that
says so. The runtime SHALL give them `""` and `false` for such a handler.

#### Scenario: Key of a window keydown
- **WHEN** `{ on.Window(on.KeyDown(func(e Event) { last.Set(e.Key()) }))... }` receives the key `k`
- **THEN** `last` holds `k`

#### Scenario: Value in a window handler
- **WHEN** a template writes `{ on.Window(on.KeyUp(func(e Event) { text.Set(e.Value()) }))... }`
- **THEN** generation fails at `e.Value()`, saying a window or document handler has no element to read
