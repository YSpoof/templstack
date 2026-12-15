## MODIFIED Requirements

### Requirement: Binding options
`Bind` SHALL take the options `Lazy` and `Debounce(d)` of type `BindOption`
of package `rx`, at most one of them. On a `<select>` and on a `<details>`
the generator SHALL refuse them. `ref.BindRef` SHALL take the same options
and fail the render for an invalid duration or two options.

#### Scenario: Debounced search field
- **WHEN** a template writes `<input type="search" { Bind(q, Debounce(300*time.Millisecond))... }/>`
- **THEN** generation succeeds and the marker reads `[SIGNAL] debounce:300`

#### Scenario: Options on a select
- **WHEN** a template writes `<select { Bind(size, Lazy)... }>`
- **THEN** generation fails, saying a select writes its signal on each choice

#### Scenario: Options on a details
- **WHEN** a template writes `<details { Bind(more, Lazy)... }>`
- **THEN** generation fails, saying a details element writes its signal on each toggle
