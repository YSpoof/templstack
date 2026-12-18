## ADDED Requirements

### Requirement: Values of an input with file fields
`f.Values(initial)` of a form whose input holds a file field or a stored file
field SHALL translate, with a descriptor of the input without those fields
(`typed-values`), and give every other field back. A read of a left-out field,
through `f.Values(...)` or through a variable of the input's type, SHALL stop
with `reads FIELD of EXPR, a stored file field, which does not reach the
browser: show it from a resource` (`a file field` for a file field); so SHALL a
struct literal that sets one (`sets FIELD of T, a stored file field, which does
not reach the browser: leave it out of the literal`) and `==` on such a struct,
which Go compares with them. A literal that leaves them out SHALL translate.

#### Scenario: Reading what travels
- **WHEN** `upload.Values(upIn).Title` and the literal `Upload{Title: s}` are translated, with `Upload` holding `Title`, a stored file field and a file field
- **THEN** the sources are `(upload, upIn) => $.formValues(upload, upIn, "{Title:t}").Title` and `(s) => ({Title: s})` (`internal/transpile` `TestLeftOutFields`)

#### Scenario: Reading what does not travel
- **WHEN** an expression reads `upload.Values(upIn).Doc.Name`, `upload.Values(upIn).Avatar`, `upIn.Doc.Name`, builds `Upload{Title: s, Doc: ui.StoredFile{Name: s}}` or compares `upIn == Upload{}`
- **THEN** each is refused, with the messages above for the first four (`reads Doc of upload.Values(upIn), a stored file field, ...`, `reads Avatar of upload.Values(upIn), a file field, ...`, `reads Doc of upIn, a stored file field, ...`, `sets Doc of api.Upload, a stored file field, ...`) (`internal/transpile` `TestLeftOutFields`)
