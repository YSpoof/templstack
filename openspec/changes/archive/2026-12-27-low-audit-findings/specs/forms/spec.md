## MODIFIED Requirements

### Requirement: Row names in templates
`f.Name(rows, i, field)` SHALL return the body name of field `field` of row
`i` of the row field `rows`, on the server and in reactive expressions.
`templstack generate` SHALL refuse a constant `rows` that is no row field of
`T` and a constant `field` that is no field of its row. On the server `Name`
SHALL panic, naming the form, for an index outside 0 to 999 or a path that is
no row's field. In the browser `Name` SHALL panic for an index outside 0 to
999 too, with the server's message without the form's name, which the
expression does not hold (`ui: form: Name: row 1000 is outside 0 to 999`).
Whether a path is a row's field the browser SHALL NOT check: `templstack
generate` checks constant parts, else the server alone.

#### Scenario: Name of a row's field
- **WHEN** a template writes `name={ order.Name("Items", 2, "Price") }`
- **THEN** the control's name is `Items.2.Price`

#### Scenario: Misspelled row field
- **WHEN** a template writes `order.Name("Items", i, "Prize")`
- **THEN** generation fails with a message that the row of `Items` has no field `Prize`

#### Scenario: Index out of range
- **WHEN** a page renders `order.Name("Items", 1000, "Price")`
- **THEN** the render fails with a panic naming the form and the index

#### Scenario: Field component in a row
- **WHEN** a row loop renders `@Field(order, order.Name("Items", i, "Description"), "Description", item.Description)` with a field component that reads `f.Error(name)`
- **THEN** its error text follows the error of `Items.N.Description` of that row, on the server and in place

#### Scenario: Index out of range in the browser
- **WHEN** `f.Name("Items", n, "Price")` runs in Go and translated in the browser for `n` 0, 7, 999, 1000, -1 and the largest and smallest `int`
- **THEN** both give the same name, or panic with the same message but for the form's name (`internal/transpile` `TestFormNameRun`)

### Requirement: What a hand-written input registers and withholds
For an input that may have a `name`, with the values of its `type` as
generation sees them:

- the `type` read for certain and no `password` among its values: nothing SHALL
  be registered or withheld, whatever its name;
- `password` read for certain, and the `name` read for certain: the name SHALL
  be registered and nothing withheld, also where another value of the `type` is
  not certain;
- `password` among the values, and the `name` not read for certain: every
  `name` seen that is a field SHALL be registered and the values withheld;
- the `type` not read for certain and `password` seen only as a guess: every
  `name` seen that is a field SHALL be registered and the values withheld;
- the `type` not read for certain and no `password` seen: nothing SHALL be
  registered and the values withheld.

An input that certainly has no name SHALL register and withhold nothing.

The `name` that `f.Field` gives a password input SHALL be exempt from these
rules, since `f.Field` registers it itself or stops the block, unless its path
depends on the build target, such as a constant of a file with build
constraints: that path SHALL be registered and the values withheld ("A
password path of the build target withholds its values").

#### Scenario: Password and name read for certain
- **WHEN** an input has a `password` that generation reads for certain beside a value it cannot read, or a written `type="password"` and then a bound `type`
- **THEN** the name is registered and nothing is withheld (`internal/templgen` `TestLiteralTypes`, the rows `a password or what is unreadable`, `a bound type of a password`; `TestLiteralPasswords`, the row `a reactive type, a binding`)

#### Scenario: A password whose name is not read
- **WHEN** a password input's name is computed, bound, beside a key that is no constant, or of a string type of its own
- **THEN** the values are withheld, and the names seen are registered (`internal/templgen` `TestLiteralTypes`, the rows `a computed name, a followed type`, `a bound name of a password`, `a name beside a key not constant`, `a name of a string type of its own`)

#### Scenario: A name that only some builds compile
- **WHEN** a password input's name, or a row's by `f.Name`, is a constant of a file with a build constraint
- **THEN** `Pin`, or `Rows.0.Pin`, is registered and the values are withheld (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a name of a tagged file`, `a row's name of a tagged file`)

#### Scenario: A password seen as a guess
- **WHEN** `password` is of a string type of its own, passed to a component in such a type or in attributes, given to a component that renders itself or sets the parameter, or added to attributes that another variable holds
- **THEN** the name is registered and the values are withheld (`internal/templgen` `TestLiteralTypes`, the rows `a password of a string type of its own`, `such a password of a component`, `a password in attributes passed in`, `a password of one that calls itself`, `a password of one that sets it`, `attributes seen by another name`)

#### Scenario: A password that only some builds compile
- **WHEN** an input's type is `password` by a constant or a function of a file with a build constraint
- **THEN** `Pin` is registered and the values are withheld (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a password of a tagged file`, `a tagged function's password`)

#### Scenario: The path of f.Field on a password input
- **WHEN** `f.Field` on a password input takes a constant of a file with a build constraint, and then a constant of every build
- **THEN** both register `Pin`, and only the first withholds the values, with one note that names the constant (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a tagged file's name of Field`, `a name of Field in every build`)

#### Scenario: No name, or no field
- **WHEN** a password input has no name, or a name that is no field of the input
- **THEN** nothing is registered or withheld (`internal/templgen` `TestLiteralPasswords`, the rows `no name`, `a name that is no field`)

### Requirement: The notes about hand-written password inputs say first what a visitor sees
The note at an input that withholds the values, since generation cannot read its name or its type, SHALL read, `FORM` being the
form as the spread writes it and `TYPE` its input type without the package:
`after a failed submission the browser shows the form's initial values, not
what was typed, wherever it renders FORM.Values or FORM.Field itself on the 422
page (the HTML the server sent, and a submission in place, still show what was
typed): this <input> may be a password input, since generation cannot read its
name or its type, so no form of the input type TYPE, FORM among them, sends its
values with that page; write it with FORM.Field(path) and a constant type, before any
attributes that generation cannot read, or
give it a constant name (or f.Name with constant parts) and a type that is a
constant or that generation can follow to constants (docs/formfields.md, "A
password input written by hand"); name a password's field in ui.Sensitive in any case`. A path of `f.Field` that depends on the build target has, in place of this note, the one of "A password path of the build target withholds its values"; an input with both causes has both.

The note of a password input whose form's input type the generated code cannot
name SHALL read: `after a failed submission the browser shows this field empty,
not what was typed, wherever it renders FORM.Values itself, if the 422 page
holds the input as a password input, and may be sent what was typed if it does
not (a closed block): WHAT, written by hand, cannot be registered, since the
generated code cannot name its form's input type, TYPE (generic, declared in a
function, or unexported in another package); name its field in ui.Sensitive`,
`WHAT` being `the password input "PATH"`, or `an input that may be a
password's` where generation cannot read its name or type.

Where `TYPE` is a type parameter, the first note SHALL name, in place of `the
input type TYPE`, `the input types that the component NAME is called with (its
type parameter TYPE)`, and the second SHALL add `, a type parameter of the
component NAME` after `TYPE`. Where generation cannot tell which form the input
is in, the second SHALL say `the form's values` and name no type.

#### Scenario: The two notes
- **WHEN** `f`, of the input type `In`, has a password input of a computed name, and `k`, of the input type `Gen[int]`, has a password input `Pin` and one of a computed name
- **THEN** the three notes read as above, with `f` and `In`, then `k`, `Gen[int]` and `the password input "Pin"`, then `an input that may be a password's` (`internal/templgen` `TestWithheldNoteText`)

#### Scenario: The note as the command prints it
- **WHEN** `templstack generate` reads a form `f` of the input type `In` with a password input of a computed name
- **THEN** standard error holds the file, line and column, `note:` and the first note, and the exit status is 0 (`cmd/templstack` `TestWithheldValuesNote`)

#### Scenario: A generic form component
- **WHEN** a component with the type parameter `T` writes a form `h` with a password input of a computed name, and another is called with a form that the call does not show
- **THEN** the first note names `the input types that the component open is called with (its type parameter T), h among them`, and the second says `the form's values` and names no type (`internal/templgen` `TestWithheldNoteGeneric`)

#### Scenario: A path of the build target
- **WHEN** a password input of its form takes its path from a constant of a tagged file, by `f.Field`, by `f.Name` or through a component, and another also spreads attributes generation cannot read before `f.Field`
- **THEN** each of the first has one note, which names the constant, and the last has that note and the one above (`internal/templgen` `TestLiteralTypesOfOtherBuilds`, the rows `a tagged file's name of Field`, `a tagged file's row of Field`, `such a name passed on`, `such a name after attributes`)

## ADDED Requirements

### Requirement: A constant value and input type are read as the browser decodes them
Wherever `templstack generate` compares or registers a constant attribute
value, such as the own `value` of a checkbox or radio and the `type` of an
`<input>`, it SHALL read it as the browser decodes it: character references
are decoded, and a named reference without its `;` followed by `=`, a letter or
a digit stays as written. So after a failed submission the box or radio whose
decoded value was sent SHALL be checked, not one for the text as written, on
the server and in a block the browser renders; the `checked` an author writes
on a box or radio whose `type` is written with references SHALL be its initial
state as on any other; and an input whose decoded `type` is `password` SHALL
NOT be given its text back.

#### Scenario: Values written with character references
- **WHEN** boxes `value="R&amp;D"`, `value="a&copy=b"` and `value="plain"`, a radio `value="&quot;x&#34;"` and an input `type="passwor&#100;"` are written with `f.Field`, and failed submissions, with `ui.Again` and without, send `R&D`, `a&copy=b`, `"x"` and `hunter2`, or `R&amp;D`, `plain` and `&quot;x&#34;`
- **THEN** the first checks the first two boxes and the radio, the second checks `plain` alone, and no page holds `hunter2` (`internal/templgen/pagetest` `TestOwnValueWithReferences`)

#### Scenario: In a block
- **WHEN** the browser renders a block with a box `value="R&amp;D"` on a failed submission that sent `R&D`
- **THEN** the box is written `checked` (`internal/templgen` `TestOwnValueWithReferencesInBlock`)

#### Scenario: A type written with character references
- **WHEN** a box `type="check&#98;ox"` and a radio `type="r&#97;dio"` with their author's `checked`, and a second such radio, are rendered first, after a failure that sent only the second radio, and after one that sent what the author checked
- **THEN** the box and the first radio are checked, then only the second radio, then the box and the first radio (`internal/templgen/pagetest` `TestOwnInitialsWithReferences`)

### Requirement: A password path of the build target withholds its values
A constant path of a password input's `f.Field` (the path, or a part of
`f.Name` other than the row's index) that depends on the build target (as
"A constant the generator folds is the same on every target" of capability
`expression-translation` has it) SHALL be registered as this build has it, and
the values of the form's input type SHALL be withheld, wherever the input
stands: in its form's element, outside it, or in a component that takes the
path, or the form too. Generation SHALL succeed, with one note at the constant
for this cause, however often it is passed on. The note SHALL start `after a
failed submission the browser shows the form's initial values, not what was
typed, wherever it renders them itself on the 422 page: no form of this input
type sends its values with that page, since this path of a password input may
name another field on the server: `, SHALL name the constant, and SHALL end
`; f.Values on the server may still give the password on another target: name
the field in ui.Sensitive, with a constant that is the same on every target`.

Limit: `f.Values` withholds by the registered path alone, so on a server of
another target it may give the password that "A password input is never given
back" withholds; `ui.Sensitive` closes that.

#### Scenario: A constant of the target
- **WHEN** a password input, outside a form's element, takes a constant of a file for one system, its join with another, an `f.Name` with such a field, or a component parameter given one, also twice, with a form of a type parameter, or among the children of a component that writes the form
- **THEN** generation succeeds, the path is registered, the values are withheld and there is one note, while a constant of every target withholds nothing and has no note (`internal/templgen` `TestTargetConstantInPasswordPath`)
