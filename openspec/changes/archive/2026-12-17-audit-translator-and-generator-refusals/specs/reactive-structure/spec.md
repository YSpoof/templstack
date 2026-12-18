## ADDED Requirements

### Requirement: A value written through a Format method stops a block
The server writes `{ v }` and an attribute's `{ v }` with `fmt.Sprint`, which
calls a `Format` method before `String` or `Error`. A block that writes a value
of a type with a `Format` method (in text, in an attribute, in a URL, from a
row's variable, as the result of a call such as `Hex(len(s))` or `Shown(s ==
"")`) SHALL stop, with `has no text the browser writes as fmt does`.

#### Scenario: Values of a type with Format
- **WHEN** a block writes `{ Masked(s) }`, `title={ Masked(s) }`, `href={ Masked(s) }`, `{ Hex(len(s)) }`, `data-on={ Shown(s == "") }` or `id={ Masked(s) }` inside a loop over `ss`
- **THEN** each block stays on the server with a warning that holds `has no text the browser writes as fmt does` and no block is built for them (`internal/templgen` `TestBlockContextStops`)

### Requirement: A reactive attribute's name follows the shared rule on every side
A reactive attribute's name SHALL be refused by one rule, the shared table's
`boundAttributes`, on the three sides that read it: `rx/ref`'s name check at
render, the generator and the browser (`mayBind`, the builder's `b.attr` and
`b.attrValue`). `srcdoc` SHALL be refused by its local name (`data-srcdoc`,
`x:srcdoc`, in any case), and a name that is no attribute name (a space, `=`,
`>`, a quote, a slash, a backtick, `&`, `<`, an empty name) SHALL be refused,
so a name one side writes and another refuses never makes a page that renders
on one side only. The generator SHALL also stop a block whose marker's attribute
templ writes in a context of its own (event, style, `srcdoc`, `srcset`, the
animation attributes) instead of the default or URL context.

#### Scenario: The shared table
- **WHEN** each name of the shared table's `boundAttributes` is given to the generator's attribute check
- **THEN** the check agrees with the table's `valid` (`internal/templgen` `TestAttrProblemFollowsTheSharedTable`)

#### Scenario: Names templ writes in another context
- **WHEN** `onclick`, `hx-on:click`, `style`, `srcdoc`, `data-srcdoc`, `x:srcdoc`, `srcset`, `to`, `from`, `values` and `by` are given on a plain element and on `<set>` and `<animate>`
- **THEN** the generator refuses each that templ writes in a context other than the default and the URL (`internal/templgen` `TestAttrProblemCoversTheContexts`), and a block with `srcdoc={ s }`, `SRCDOC={ s }`, `data-srcdoc={ s }` or `templ.Attributes{"srcdoc": s}` stays on the server with `writes an attribute in the srcdoc context` (`internal/templgen` `TestBlockContextStops`)

#### Scenario: The builder
- **WHEN** the builder is given a name of the table's `boundAttributes`, a name with a space, `=`, `>`, a quote, a slash, a tab, `<`, a backtick or `&`, `onclick` or `srcdoc`
- **THEN** a valid name is written as ` name="..."` and each other throws an error that names `rx.Attr` (`browser` `blockRender.attrnames.test.mjs`: `a name rx.Attr takes is written, one it refuses throws`, `a name that would change the element's structure is never written`)

### Requirement: A form's Field and ErrorFor need a path the generator checked
The server's `Field` and `ErrorFor` refuse a path the form's input lacks; the
browser knows a path's grammar only. A block or a view that spreads `Field` or
`ErrorFor` of a form with an input type SHALL build only when the path is a
constant or `f.Name` with constant rows and field (`f.Name("Items", len(n),
"Title")` counts, `f.Name(name, 0, "Title")` does not), for `ErrorFor` and for
`Field` of every kind of control (text, select, textarea, password, hidden). A
generic helper whose form type holds a type parameter has no input type
there and SHALL keep its parameters' paths. Otherwise the block stays on the
server with `with a path the generator cannot follow: write a constant path, or
f.Name with constant parts`.

#### Scenario: Paths that build
- **WHEN** a block spreads `Signups.ErrorFor("Email")`, `ErrorFor("Items.3.Title")`, `ErrorFor(Signups.Name("Items", len(name), "Title"))`, `Field("Email")` on a select, `Field(Signups.Name(...))` on an input, or passes the form and `name` to a generic helper
- **THEN** each block is built (`internal/templgen` `TestBlockFormPaths`)

#### Scenario: Paths that stop
- **WHEN** a block spreads `ErrorFor(name)`, `ErrorFor("Em" + name)`, `ErrorFor(Signups.Name(name, 0, "Title"))`, `Field(name)` on an input, a select, a textarea, a password input or a hidden input, `rf.ErrorFor(name)` of `Signups.At("k")`, or calls a helper of a concrete form with `name`
- **THEN** each block stays on the server and its warning holds `with a path the generator cannot follow: write a constant path, or f.Name with constant parts` (`internal/templgen` `TestBlockFormPaths`)
