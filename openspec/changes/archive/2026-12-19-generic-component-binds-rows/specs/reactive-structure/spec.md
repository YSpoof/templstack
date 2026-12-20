## MODIFIED Requirements

### Requirement: Generic components
A call of a generic component of the module, in the package or in another,
SHALL have one verdict whether its type arguments are inferred or written,
and SHALL build when the component's body builds, with one form for every
type argument: JavaScript has no types. A parameter or a local whose type
holds a type parameter SHALL only be passed on, as it is, to a component's
argument; any other use of it, the text of a value, its translation or its
descriptor, SHALL stop every call at the body (`reads v of type T, which
holds a type parameter: a generic component may only pass such values on to a
component`), for a component of another package with the call's text as
written (`calls kit.Boxed[int], whose body reads ...`). A `ui.Form[T]` SHALL
be the exception: a generic component SHALL read `Error`, `Pending`,
`Failed`, `Progress`, `Sent` and `Total` of it, spread `Attrs` and
`ErrorFor`, and call `Reset` and `Cancel` in a handler, since what the
builder and the translator write for them depends on the form's name, errors
and submission, not on `T`, so one form serves every `T`. Any other use of
such a form, `Values`, `At`, `Name` or a read of the form itself, yields a `T`
or its type and SHALL stop with `reads f of type ui.Form[T], which holds a type
parameter: a generic component may only read Error, ErrorFor, Pending,
Failed, Attrs, Progress, Sent and Total of such a form, call Reset and
Cancel in a handler, and pass it on to a component`, and a spread of `Field`
SHALL stop with `spreads f.Field(name) of ui.Form[T], a form whose type holds
a type parameter: the input's kind depends on the field's type, which a
generic component does not know; spread the field in a component of the
form's own type`. `BindAt` SHALL be the other exception, over the rows and the
key a generic component takes as its own parameters (see "A generic component
binds rows of its type parameter").

#### Scenario: Calls that build
- **WHEN** a block calls `@tag("a", 1)`, `@tag[string]("b", "x")`, `@kit.Tag("c", 1)`, `@kit.Tag[string]("d", "x")` and a component that passes its value on
- **THEN** the block is built, with no warning, and its browser render equals the server's for `Generics`

#### Scenario: A body that reads the value
- **WHEN** a block calls `@boxed(1)`, `@boxed[int](1)`, `@kit.Boxed(1)` or `@kit.Boxed[int](1)`, whose body writes `fmt.Sprint(v)`
- **THEN** each call stops with the type parameter's text and the place of the body, the calls of another package naming `kit.Boxed` or `kit.Boxed[int]`

#### Scenario: A field helper over two form types
- **WHEN** `OptionsField[T]` reads `f.Error`, `f.ErrorFor`, `f.Pending` and `f.Failed` and a page uses it with forms of two types, one after a failed submission of each
- **THEN** the page has a view and each page region equals the server's (`internal/templgen` `TestGenericForms`; `internal/coherence/pages` `TestPagesCoherence`, page `/genericforms` and its two failed submissions)

#### Scenario: Field and Values
- **WHEN** `InputField[T]` spreads `f.Field(name)` and `ValuesField[T]` reads `f.Values(initial)`
- **THEN** each page's view stops with the message above, `Values` with `reads f of type ui.Form[T], which holds a type parameter: ...` (`internal/templgen` `TestGenericForms`)

#### Scenario: An upload widget over two form types
- **WHEN** `Upload[T]` writes `<progress value={ f.Progress() }>`, `{ rx.Format(f.Sent()) }`, `{ rx.Format(f.Total()) }`, `hidden?={ !f.Pending() }` and a button whose handler calls `f.Cancel()`, in the page's package and in another, and a page uses it with the forms `photos` and `docs`, of two input types
- **THEN** each page has a view with no stop (`internal/templgen` `TestGenericUploads`, pages `Home` and `Kit`)

#### Scenario: A generic reset button
- **WHEN** `ResetButton[T]` has a button whose handler calls `f.Reset()`
- **THEN** its page has a view with no stop (`internal/templgen` `TestGenericUploads`, page `Reset`)

#### Scenario: A generic component reads At
- **WHEN** `AtError[T]` declares `{{ rf := f.At("one") }}` of its `ui.Form[T]`
- **THEN** its page's view stops with the message that lists what a generic component may read and call (`internal/templgen` `TestGenericUploads`, page `At`)

#### Scenario: Upload widgets render alike
- **WHEN** a block and a page place the widgets of their package and of kit for two forms of different input types, shown at each address of the form cases and after a refused submission of each form
- **THEN** the browser's markup equals the server's (`internal/coherence/blocks` `TestGenericUploadsCoherence`; `internal/coherence/pages` `TestPagesCoherence`, page `/genericuploads` and its two submissions)

#### Scenario: A widget follows its own form
- **WHEN** two forms of one page share the widget and one of them uploads, then `Cancel` runs in the widget of that form
- **THEN** the progress and bytes follow that form's upload alone and the cancel stops it and not the other's (`browser/test/form.genericupload.test.mjs`)


## ADDED Requirements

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
