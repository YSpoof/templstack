## MODIFIED Requirements

### Requirement: Paths through generic form helpers
A generic form helper (`templ Field[T any](f ui.Form[T], name string)`) that
spreads `f.Field(path)` or `f.ErrorFor(path)` SHALL leave the path to its
callers: each component SHALL carry a summary of the paths it leaves open, the
parameter that passes the path, a field of it (`o.Name`), or a constant, through
the helpers it calls, of its package and of other packages of the module. A
call that passes a form of a named input type SHALL resolve the path at the
call: a constant, `f.Name` with constant parts, or a struct literal's constant
field. A constant path the form's input lacks SHALL be a generation error that
names the call and the path, as the form's own spread does; any other path
SHALL stop the view or the block that makes the call (`spreads f(...) with a
path the generator cannot follow: write a constant path, or f.Name with constant
parts`), and a helper that spreads a path that is neither its parameter nor a
field of one SHALL stop its own. The generator follows a path through
components at most eight fields deep (`maxPathFields`): a component that passes
a field of a pointer field on to itself generates and ends, the path beyond the
bound being one the generator cannot follow, which stops the view as any such
path does (`stopFieldPath`). A pointer field a struct literal leaves out is a
path the generator cannot follow too, not `""`.

#### Scenario: Paths that build
- **WHEN** a view passes `"Email"` to a helper directly, through two levels of helpers, to a helper of another package and through one, `signUp.Name("Items", i, "Title")` for each row, `Opts{Name: "Email", Label: "E-mail"}` to a helper that spreads `o.Name`, and `"Email"` to a helper's select
- **THEN** the view builds and each helper's summary lists the open path it passes on (`internal/templgen` `TestHelperPaths`; blocks `internal/coherence/blocks` `TestHelperPathsCoherence`)

#### Scenario: A path the input lacks
- **WHEN** a template calls `errorOf(signUp, "Nope")`, `twice(signUp, "Items.Title")`, `kit.ErrorOf(signUp, "Items")`, a helper with a struct literal whose field names `"Nope"` or leaves it out, or `selectOf(signUp, "Items.0.Nope")`
- **THEN** generation fails once per call, at the call, with `errorOf(signUp, "Nope"): SignUp has no field "Nope": ErrorFor takes a field path such as "Email" or "Address.City"`, and for a row's field written without its index with `a row's field takes its index, as in "Items.0.Title"` (`internal/templgen` `TestHelperPaths`: the six errors of `bad.templ`)

#### Scenario: A path the generator cannot follow
- **WHEN** a view passes `computed()` to a helper, passes its own path parameter on to a helper of a concrete form, or calls a helper that assigns its path parameter
- **THEN** the view stops, with `spreads errorOf(signUp, computed()) with a path the generator cannot follow`, `spreads errorOf(f, path) with a path the generator cannot follow` and `writes parameter path` (`internal/templgen` `TestHelperPaths`: the verdicts of `Computed`, `Concrete`, `Assigned`)

#### Scenario: A recursive helper's path ends
- **WHEN** `Fields[T any](f ui.Form[T], c *Col)` spreads `f.Field(c.Name)` and, when `c.Next != nil`, calls `Fields(f, c.Next)`, and a page calls it with `&Col{Name: "Email"}`, which leaves the pointer field `Next` out
- **THEN** generation ends with no error (`internal/templgen` `TestRecursivePathEnds`, case `formPath`)


#### Scenario: A path of eight fields is followed, one of nine is not
- **WHEN** `Fields[T any](f ui.Form[T], c *Col)` spreads `f.Field(c.Name)` and calls itself with `c.Next`, and a page calls it with a chain of `&Col{Name: "Email", Next: ...}` that ends in `&Col{Name: "Nope"}` after one, eight and nine fields
- **THEN** generation reports `In has no field "Nope"` for the chains of one and of eight fields, and for the chain of nine it reports nothing, its name left to the render (`internal/templgen` `TestPathCutOff`, cases `1Fields`, `8Fields`, `9Fields`)
