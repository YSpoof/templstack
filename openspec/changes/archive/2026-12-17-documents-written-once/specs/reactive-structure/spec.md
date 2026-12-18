# Spec Delta

## ADDED Requirements

### Requirement: ui.Styles and ui.Scripts stop a block or a view
`ui.Styles` and `ui.Scripts` in a block, in a page's view or in a component they
call SHALL stop it, with `calls ui.Scripts, which belongs to the head of a
layout or of the framework's document` (`ui.Styles` likewise); any other
component of package `ui` the browser cannot render (such as `ui.Script`) SHALL
stop it with `calls ui.Script, a component of package ui the browser cannot
render`. The stop SHALL be of its own class in `-explain=all`: `uiHead` and
`uiComponent`, not `head`.

#### Scenario: ui.Scripts in a block
- **WHEN** a block calls `@ui.Scripts()`
- **THEN** the block stays on the server and generation warns that its body calls ui.Scripts, which belongs to the head of a layout or of the framework's document
