## MODIFIED Requirements

### Requirement: A form's Field and ErrorFor need a path the generator checked
The server's `Field` and `ErrorFor` refuse a path the form's input lacks; the
browser knows a path's grammar only. A block or a view that spreads `Field` or
`ErrorFor` of a form with an input type SHALL build only when the path is a
constant or `f.Name` with constant rows and field (`f.Name("Items", len(n),
"Title")` counts, `f.Name(name, 0, "Title")` does not), for `ErrorFor` and for
`Field` of every kind of control (text, select, textarea, password, hidden). A
generic helper whose form type holds a type parameter has no input type
there: it SHALL leave its path to its callers, which check it as their own
(`forms`, "Paths through generic form helpers"). Otherwise the block stays on
the server with `with a path the generator cannot follow: write a constant path,
or f.Name with constant parts`.

#### Scenario: Paths that build
- **WHEN** a block spreads `Signups.ErrorFor("Email")`, `ErrorFor("Items.3.Title")`, `ErrorFor(Signups.Name("Items", len(name), "Title"))`, `Field("Email")` on a select, `Field(Signups.Name(...))` on an input, or passes the form and a constant, or `Signups.Name("Items", len(name), "Title")`, to a generic helper
- **THEN** each block is built (`internal/templgen` `TestBlockFormPaths`)

#### Scenario: Paths that stop
- **WHEN** a block spreads `ErrorFor(name)`, `ErrorFor("Em" + name)`, `ErrorFor(Signups.Name(name, 0, "Title"))`, `Field(name)` on an input, a select, a textarea, a password input or a hidden input, `rf.ErrorFor(name)` of `Signups.At("k")`, calls a helper of a concrete form with `name`, or passes `name` to a generic helper
- **THEN** each block stays on the server and its warning holds `with a path the generator cannot follow: write a constant path, or f.Name with constant parts` (`internal/templgen` `TestBlockFormPaths`)
