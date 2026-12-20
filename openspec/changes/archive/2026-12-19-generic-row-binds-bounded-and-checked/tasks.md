# Tasks

- [x] 1 A component that passes a field of a pointer field on to itself generates and ends, for a row bind's field and for a form's path, the pointer field a literal leaves out no `has no field ""` error (`internal/templgen` `TestRecursivePathEnds`, cases `rowField` and `formPath`)
- [x] 2 The generator follows a path eight fields deep (`maxPathFields`); the `Columns` page of a recursive component generates, its view stopping for the pointer read of `c.Name` (`internal/templgen` `TestGenericBindAt`, page `Columns`, `testdata/genericbindat/recursive.templ`)
- [x] 3 A generic row bind on `<details>` needs a bool field, checked at each call with the prefixed message: a direct call, through a component that passes the field on, a constant in the component (`internal/templgen` `TestErrors`, case `genericbindat`: `Open`, `OpenTwice`, `OpenNote`)
- [x] 4 Every fault of a call is reported: two bad constants of one component both at the call (`TestErrors`, case `genericbindat`: `Pair`)
- [x] 5 A constant `"Key"` in a generic component is reported once at the component, with and without a caller (`TestErrors`, case `genericbindat`: `KeyField`, `KeyPass`)
- [x] 6 A call of a generic component of another package of the module is checked by its row type and its key type (`internal/templgen` `TestGenericBindAtOtherPackage`)
- [x] 7 A field name the generator does not follow renders when it names a field of the row and panics naming the field when not (`internal/coherence/blocks` `TestGenericRowsNamedAtRender`)
- [x] 8 `BindAt(...)` passed to a component as attributes is a generation error (`internal/templgen` `TestBindAtPassedAsAttributes`, cases `templ.Attributer` and `templ.Attributes`)
- [x] 9 A generic input binds a bool as a checkbox and a field name of two kinds over two row types, and renders in the browser as on the server, also when the rows start empty (`internal/coherence/blocks` `TestSiblingSteps`, cases `GenericRows` and `GenericRowsEmpty`)
- [x] 10 Documentation: `docs/bindings.md` "A field of a row, by key"
