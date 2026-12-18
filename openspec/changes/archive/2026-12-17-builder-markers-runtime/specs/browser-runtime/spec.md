## ADDED Requirements

### Requirement: The builder writes field bindings
A render of the browser's builder SHALL write `BindField(s, name, option)`,
`BindAt(rows, key, name, option)` and their content and `open` forms as the
server writes them, the markup byte for byte but for the payload: the
attributes of the field (`value` of the field's text, or `checked` for a
bool, or `open`), and `data-ts-model="TOKEN @N [option]"`, `@N` an entry of
the render's live list holding the signal, the path and the key, where the
server's marker holds JSON. `BindAt` SHALL write the field of the first row
whose key is the given one, and the zero value of the field's kind when no
row has it. The builder SHALL throw where the server panics: `Lazy` or
`Debounce` on a bool field (`a checkbox or details element writes its signal
at once; Lazy and Debounce apply to text and number fields`), and a binding
of the `open` form to a field that is not a bool (`ref.OpenRef: a binding on
<details> takes a bool: its open state`). The bind pass SHALL read `@N` from
the live list, and the field SHALL work as on the server's page.

#### Scenario: The same markup
- **WHEN** the cases `BindField`, `BindFieldForms`, `BindFieldAwkward`, `BindAt`, `BindAtAwkward`, `BindAtRows` and `BindFieldRows` of `markertwins.json` render in the browser
- **THEN** each equals the server's markup, payloads aside, with the same identities, awkward text included

#### Scenario: Typing
- **WHEN** a visitor types into a bound text field, a number field and a checkbox
- **THEN** the field of the struct the signal holds takes the value, and a change of the signal shows in the fields; a number field keeps text that means the value while it has the focus

#### Scenario: Lazy
- **WHEN** a field is bound with `Lazy`
- **THEN** it writes the signal on change only, as on the server's page

#### Scenario: A row's field
- **WHEN** a field is bound with `BindAt` to a key and a visitor types
- **THEN** the field of the row of that key takes the value, and a key no row has writes nothing

#### Scenario: A binding the server refuses
- **WHEN** `b.bindField("field", p, "Admin", "lazy")` or `b.bindField("open", p, "Name", "")` is called
- **THEN** each throws with the server's text, and `b.bindAt("field", list, 1n, "Price", "")` of a key no row has writes the field's zero value

#### Scenario: A block rendered again
- **WHEN** a block rendered again holds a bound field with the focus, a caret and typed text
- **THEN** the element is the same, the value is not written again, the caret stays, the binding of the new render writes, and the rows the block adds are bound too

#### Scenario: Rows that move
- **WHEN** a row the block added is typed into and the rows move
- **THEN** the row keeps its state and its element by its key

### Requirement: The builder writes the leave guard
The builder SHALL write `ConfirmLeave(condition, message)` as the server
does, `data-ts-c.N="TOKEN g leave @N"`, `@N` a live entry holding the
condition's expression, its captures and the message; `guard.js` SHALL take
the message from the entry when its payload starts with `@`, and from the
payload's last member, a string, otherwise. The guard SHALL ask before a
navigation with its message while its condition is true, stay on the page
when refused, ask nothing when false, and ask no longer once the block
removed its element.

#### Scenario: The same markup
- **WHEN** the cases `ConfirmLeave` and `ConfirmLeaveTwo` of `markertwins.json` render in the browser
- **THEN** each equals the server's markup, payloads aside, with the same identities

#### Scenario: Asking
- **WHEN** a page's guard, as the server wrote it and as a block rendered it in the browser, has a true condition and a link is followed
- **THEN** `confirm` is asked with the message; refused, the page stays and nothing navigates; with a false condition it asks nothing

#### Scenario: The block removed it
- **WHEN** the block that holds the guard removes its element
- **THEN** a navigation asks nothing

### Requirement: The builder writes the leave, flash and failure triggers
`b.on("t", ...)` SHALL write the marker of `on.Leave`, `on.Flash` and
`on.Failure` as the server writes them, and the triggers SHALL run in markup
the browser renders as on the server's: `on.Leave` when the page is left in
place, `on.Flash` and `on.Failure` for what the runtime announces, none once
the block removed their element.

#### Scenario: The same markup
- **WHEN** the cases `Triggers`, `Mixed` and `Block` of `markertwins.json` render in the browser
- **THEN** each equals the server's markup, payloads aside, with the same identities

#### Scenario: Leave
- **WHEN** the page is left in place, with the trigger as the server wrote it and as a block rendered it again in the browser
- **THEN** `on.Leave` runs, and it does not run once the block removed its element

#### Scenario: Flash and failure
- **WHEN** the runtime announces a flash and a request failure
- **THEN** `on.Flash` and `on.Failure` run with them, on both sides, and not once the block removed them

### Requirement: The twin table of the markers
`browser/testdata/markertwins.json` SHALL hold, for each case, the template,
the server's markup with the token written `T`, held to the server's render
by `rx/ref` `TestMarkersTwins`; every case SHALL have a browser view and every
view a case. A browser render SHALL write the same markup, the bytes outside
the markers' payloads equal, and the same signal identities, those of the
two-way bindings included; a block's first run that adopts the identities
its end comment lists SHALL write the server's content with the same
identities; rows the browser adds SHALL write the server's form, their state
without an identity, and a page view's slots SHALL name it.

#### Scenario: The table is complete
- **WHEN** the table's cases and the views of the test are listed
- **THEN** they are the same set

#### Scenario: Only the payloads differ
- **WHEN** every case renders in the browser and the markers and comments are stripped from it and from the server's markup
- **THEN** the remaining bytes are equal

#### Scenario: The comparison can tell
- **WHEN** a binding of another field, or a guard of another kind (`t leave` for `g leave`), is compared with the server's markup
- **THEN** the comparison finds a difference

#### Scenario: A block adopts the identities
- **WHEN** the blocks of `BindAtRows`, `BindFieldRows` and `Block` run in the browser from the identities the server's end comment lists
- **THEN** each writes the server's content with the server's identities

#### Scenario: Rows the browser adds
- **WHEN** the browser adds a row with a bound field and a checkbox, in a block and in a page view
- **THEN** the markup is the server's form with `@N` payloads; the page view's slots name the state `0:2`, a block's new row has none

### Requirement: The marker module loads on demand
`blockMarkers.js` SHALL load only with a module of generated code that calls
`b.bindField`, `b.bindAt` or `b.guard`, after `formRender.js` when both are
needed, and once; a table of expressions without these calls SHALL not import
it. Before it loads the builder SHALL have none of its methods, and once it
did, the builder SHALL have `bindField`, `bindAt` and `guard`. The generator
does not write these calls yet.

#### Scenario: Where it is imported
- **WHEN** a module's source calls `b.bindField`, `b.bindAt` or `b.guard`
- **THEN** it imports `./blockMarkers.js`, after `./formRender.js` when it calls `b.formAttrs` too

#### Scenario: Where it is not
- **WHEN** a module's source calls `b.bind`, `b.on` or a method named `guard` of another object, or a table has no such call
- **THEN** it imports nothing of `blockMarkers.js`; and a table with a guard imports it once

#### Scenario: The builder's methods
- **WHEN** `blockMarkers.js` has not been imported, and when it has
- **THEN** the builder has none of its three methods, and has all three
