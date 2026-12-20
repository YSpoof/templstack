## MODIFIED Requirements

### Requirement: A generic component binds rows of its type parameter
A generic component SHALL build with `{ BindAt(rows, key, field)... }` over
`rows`, a `Signal[[]R]` with `R` a type parameter of the component, and a
`key`, of a type such as `int` or `string` or of a type parameter `K`
with `K ~int | ~string`, both the component's OWN parameters (or passed on as
such to another generic component, of its package or of another), as in
`RowField[R any](rows Signal[[]R], key int, field string)`. The browser form
of the component SHALL be one for every row type: the browser SHALL take the
field's kind from the signal's type when it runs. A block that reads the
rows or the key of such a `BindAt` other than as the component's own
parameters, from a struct of options (`o.Rows`, `o.Key`), SHALL stop with
`binds rows by o.Rows of type rx.Signal[[]R], which holds a type parameter: a
generic component's BindAt takes the rows and the key as its own parameters,
as in RowField[R any](rows rx.Signal[[]R], key int, field string)`. The
browser's render of a block that places such a component SHALL equal the
server's for every row type.

The generator SHALL follow the field's name from calls in `.templ` files, by
name, of generic components of the same package or of another package of the
same module, where the name is a constant, `f.Name(...)` with constant parts,
a field of a struct literal, or a parameter or a field of one, at most
`maxPathFields` (eight) fields deep: a path through components is BOUNDED, so a
recursive component that passes a path on through a pointer field generates
and ends. A pointer field a struct literal leaves out is a path the generator
cannot follow, not `""`. Everything else, a name it cannot follow or past the
bound, SHALL be checked when the template renders: the server's render
panics, naming the row type and the field (`rx.BindAt: view.Line has no field
"Nope"`), and the visitor gets the error page (500). `BindAt(...)` passed to a
component as attributes SHALL be a generation error, whatever the parameter's
type: its form depends on the element it is spread on.

#### Scenario: A row input shared by row types
- **WHEN** a page calls `RowField(lines, l.Key, "Note")` and `RowField(items, it.Key, "Price")` with the rows of two types, `Labeled` which passes its parameters on to `RowField`, and `kit.Cell(tags, t.Key, "Done")` of another package, generic over the key's type too
- **THEN** the page has a view with no stop, each loop a block that writes `b.bindAt` as a component of no type parameter does (`internal/templgen` `TestGenericBindAt`, page `Home`)

#### Scenario: A field the generator cannot follow
- **WHEN** a page calls `RowField(lines, 1, col)` with `col` the result of a function call
- **THEN** the page has a view with no stop, which binds the field named by the argument, and the render checks the field (`internal/templgen` `TestGenericBindAt`, page `Named`)

#### Scenario: Rows read from a struct of options
- **WHEN** `OptionField[T, R]` spreads `BindAt(o.Rows, o.Key, col)` with `o` a struct of options that holds a `Signal[[]R]`
- **THEN** the page that calls it has a view that stops with the message above, at the rows, and its call is checked as any (`internal/templgen` `TestGenericBindAt`, page `Opts`)

#### Scenario: One input over two row types renders alike
- **WHEN** a block places `RowInput[R any, K ~int | ~string]` for the fields `Note` and `Qty` of `Line` rows keyed by an `int` and for the field `Label` of `Tag` rows keyed by a `string`, a visitor edits a line's field, a tag's field and the order of the lines
- **THEN** the browser's markup equals the server's after each step, the wire carrying an `int` key and field as a string (`internal/coherence/blocks` `TestSiblingSteps`, case `GenericRows`)

#### Scenario: A bool, a name of two kinds and rows that start empty render alike
- **WHEN** a block places the generic input for a `Line`'s `Done` as a checkbox, for the `Note` of a `Line` (a string) and the `Note` of a `Score` (an `int`), a visitor checks the box and edits each note, and a second block starts with no rows beside inputs by a key no row has, the rows arriving later and being edited
- **THEN** the browser's markup equals the server's after each step: the browser takes each field's kind from the signal's type, not from a row (`internal/coherence/blocks` `TestSiblingSteps`, cases `GenericRows` and `GenericRowsEmpty`)

#### Scenario: A recursive component's path ends
- **WHEN** `Fields[R any](rows, key, c *Col)` calls `RowField(rows, key, c.Name)` and, when `c.Next != nil`, `Fields(rows, key, c.Next)`, and a page calls it with `&Col{Name: "Note"}`, which leaves the pointer field `Next` out
- **THEN** generation ends with no error, and no `has no field ""` (`internal/templgen` `TestRecursivePathEnds`, case `rowField`)

#### Scenario: A recursive component's page
- **WHEN** a page calls `Fields(lines, 1, &Col{Name: "Note", Next: &Col{Name: "Qty"}})`
- **THEN** generation ends and the page's view stops, with `reading c.Name through a pointer is not supported in a reactive expression` (`internal/templgen` `TestGenericBindAt`, page `Columns`)

#### Scenario: A name the generator does not follow, at render
- **WHEN** a block calls `RowInput(lines, 1, field)` with `field` holding `Qty`, a field of `Line`, and then `Nope`
- **THEN** the render of `Qty` writes the field's value, and the render of `Nope` panics with `rx.BindAt: view.Line has no field "Nope"` (`internal/coherence/blocks` `TestGenericRowsNamedAtRender`)

#### Scenario: A call of another package's component
- **WHEN** a template calls `kit.Cell(lines, "x", "Note")` and `kit.Cell(lines, 1, "Nope")`, `kit.Cell` of another package of the module generic over the key's type, `lines` rows with an `int` `Key` and no field `Nope`
- **THEN** generation fails with `kit.Cell(lines, "x", "Note"): Line: the Key field has type int, so the key must have type int, not string` and `kit.Cell(lines, 1, "Nope"): Line has no field "Nope"` (`internal/templgen` `TestGenericBindAtOtherPackage`)

#### Scenario: BindAt passed as attributes
- **WHEN** a template calls `@Wrap(BindAt(lines, 1, "Note"))` with `Wrap(attrs templ.Attributer)`, or with `Wrap(attrs templ.Attributes)`
- **THEN** generation fails, for the first with `BindAt cannot stand in Join or be passed to a component: its form depends on the element it is spread on, which the generator does not see there; spread it directly on the element, and pass a component the signal`, for the second with `cannot use BindAt(lines, 1, "Note") (value of interface type templ.Attributer) as templ.Attributes value in argument to Wrap` (`internal/templgen` `TestBindAtPassedAsAttributes`)
