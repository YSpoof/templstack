## ADDED Requirements

### Requirement: A form's values beside file fields in a view
A page's view SHALL build with `f.Values(initial)` of a form whose input holds
a stored file field (a direct-upload form) or a file field (a multipart form),
the browser giving back the visitor's text after a refused submission as the
server does. A view that reads a left-out field through `f.Values` SHALL stop,
its stop `has an expression the browser cannot run: reads Doc of
docForm.Values(DocIn{}), a stored file field, which does not reach the
browser: show it from a resource`.

#### Scenario: Values of two inputs
- **WHEN** the route tree has a page whose view shows `docForm.Values(DocIn{Title: "start"}).Title` for an input with a stored file field, a page that does the same for an input with a file field, and a page that reads `docForm.Values(DocIn{}).Doc.Name`
- **THEN** the first two views build, with the form's descriptor `{Title:t}`, and the third stops with that stop (`internal/templgen` `TestLeftOutValues` and its golden)

#### Scenario: The server and the view give the text back alike
- **WHEN** the coherence pages of two direct-upload forms and a multipart form with a file field are shown again after a refused submission
- **THEN** the server's `f.Values` and the view give the visitor's text back, byte for byte (`internal/coherence/pages` `TestValuesBackBesideFiles`, `TestPagesCoherence`)
