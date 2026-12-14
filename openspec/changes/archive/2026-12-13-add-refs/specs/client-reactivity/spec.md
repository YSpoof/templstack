# Spec Delta

## ADDED Requirements

### Requirement: Element references
`Ref(ctx)` SHALL return an `ElementRef` of the render. `{ r.Attr()... }`
spread on an element SHALL name that element, and a handler or an effect
function SHALL act on it through the methods `Focus`, `Blur`, `Select`,
`ScrollIntoView`, `Click`, `ShowModal`, `Show`, `Close`, `ShowPopover`,
`HidePopover`, `Reset` and `RequestSubmit`.

#### Scenario: Focus a field
- **WHEN** a template writes `{{ field := Ref(ctx) }}`, `<input { field.Attr()... }/>` and `<button { on.Click(func() { field.Focus() })... }>` and the button is clicked
- **THEN** the input has the focus

#### Scenario: Modal dialog
- **WHEN** a handler calls `dialog.ShowModal()` for `<dialog { dialog.Attr()... }>`
- **THEN** the dialog is open as a modal

### Requirement: One element per ref
A ref SHALL name one element: a second `Attr()` of the same ref in one render
SHALL fail the render.

#### Scenario: Ref in a loop
- **WHEN** a template spreads `r.Attr()` inside a `for` over two items
- **THEN** the render fails, saying a ref names one element
