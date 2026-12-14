## ADDED Requirements

### Requirement: Preventing the default action conditionally
A handler with an `Event` parameter SHALL prevent the default action of its
event exactly when it calls `e.PreventDefault()`, also on a `wheel` or
`touchmove` listener of the window or the document. On the server the call
SHALL do nothing.

#### Scenario: Enter chooses while the list is open
- **WHEN** a form's text input has a `keydown` handler that calls `e.PreventDefault()` for Enter only while the signal `open` is true, and the visitor presses Enter with `open` true
- **THEN** the form is not submitted

#### Scenario: Enter submits while the list is closed
- **WHEN** the visitor presses Enter in that input with `open` false
- **THEN** the form is submitted
