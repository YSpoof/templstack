# Spec Delta

## MODIFIED Requirements

### Requirement: Declaring a form
`ui.NewForm(name, fn)` SHALL register a form whose function takes `*ui.Cx`
and a struct `T` and returns an `error`. Names SHALL follow the procedure name
rule and be unique among forms. A bad name, a nil function, a second form of
one name, or a `T` outside the field rule SHALL panic when the program starts,
with a message that names the form.

#### Scenario: Declared form
- **WHEN** a package declares `var signup = ui.NewForm("signup", fn)` with `T` a struct of a `string` and an `int`
- **THEN** the program starts and the form can be submitted

#### Scenario: Name used twice
- **WHEN** two forms are created with the name `signup`
- **THEN** the program panics at start and the message names `signup`

#### Scenario: Refused field type
- **WHEN** `T` has a field of type `[]struct{ Parts []struct{ Name string } }` or a tagged field
- **THEN** the program panics at start, naming the form and the field

#### Scenario: Form with rows
- **WHEN** `T` has a field `Items []struct{ Key int; Description string; Quantity int; Price float64 }`
- **THEN** the program starts and the form can be submitted

### Requirement: Fields map to the input struct
A field's name in the body SHALL be the exported Go field name; a field of a
nested struct SHALL be named `Outer.Inner`, a field of a row `Items.0.Inner`.
A slice of `string`, `int` or `float64` SHALL take every value of its name in
order. Field types SHALL be `string`, `int`, `float64`, `bool`, named types
of those, such slices, the file fields of `form-uploads`, slices of structs
(rows), and nested structs of these, at most 8 levels deep.

#### Scenario: Nested and repeated
- **WHEN** the body is `Address.City=Lisbon&Tags=a&Tags=b`
- **THEN** the function receives `Address.City` `Lisbon` and `Tags` `[a b]`

#### Scenario: Rows
- **WHEN** the body is `Items.0.Description=Pump&Items.0.Quantity=2&Items.1.Description=Hose`
- **THEN** the function receives `Items` with two rows, `Pump` with quantity 2 and `Hose` with quantity 0

### Requirement: Failure answers without JavaScript
When the function returns only errors made by `ui.Invalid` or `ui.Again`,
alone or joined with `errors.Join`, or decoding gave field errors, a document
submission SHALL be answered with the page rendered again in the same
request, status 422 and `Cache-Control: no-store`. The first message of a
field SHALL win. A redirect rendered by that page SHALL be the answer
instead.

#### Scenario: Taken email without JavaScript
- **WHEN** the function returns `ui.Invalid("Email", "is taken")` for a document submission
- **THEN** the answer is 422 holding the page, where `signup.Error("Email")` rendered `is taken`

#### Scenario: Redirect in the page rendered again
- **WHEN** the page rendered for a 422 renders `ui.Redirect("/signin")`
- **THEN** the redirect is the answer

#### Scenario: Shown again without JavaScript
- **WHEN** the function returns `ui.Again(in)` for a document submission
- **THEN** the answer is 422 holding the page, rendered with the input `in` and no error

### Requirement: Other errors fail closed
An error not made by `ui.Invalid` or `ui.Again`, a mix of those and others,
an `Invalid` naming no field path of `T`, an `Again` of another type than
`T`, `cx.Fail` with a status outside 400 to 599, or a panic SHALL be a plain
500 without detail in the body, for a document submission too, logged with
the form's name. A 400 SHALL carry no reason.

#### Scenario: Other error
- **WHEN** the function returns `errors.New("db down")`
- **THEN** the answer is 500, its body does not hold `db down`, and the log does

#### Scenario: Unknown field in Invalid
- **WHEN** the function returns `ui.Invalid("Emial", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Again of another type
- **WHEN** the function of a form of `Order` returns `ui.Again(Signup{})`
- **THEN** the answer is a logged 500

### Requirement: Reading errors and values
`f.Error(field)` SHALL give the message for the field (`""` the form-level
one) of the submission the render shows, or `""`. `f.Values(initial)` SHALL
give the input of a failed submission of `f` that the render shows, the one
`ui.Again` gave or else the decoded one, its file fields cleared, else
`initial`. `f.Pending()` SHALL be false and `f.Failed()` empty on the
server. Outside a failed submission of `f` the errors SHALL be empty.

#### Scenario: Edit form
- **WHEN** a page renders `{{ v := edit.Values(Profile{Name: user.Name}) }}` on a GET
- **THEN** `v.Name` is the user's name

#### Scenario: Values after failure
- **WHEN** the same page renders for a failed submission with `Name=Ann`
- **THEN** `v.Name` is `Ann`

#### Scenario: Another form on the page
- **WHEN** a page holds forms `a` and `b` and `a` failed
- **THEN** `b.Error("X")` is empty and `b.Values(init)` is `init`

#### Scenario: Rows after failure
- **WHEN** a page renders for a failed submission of three rows whose second has `Items.1.Description=Hose&Items.1.Quantity=abc`
- **THEN** `v.Items` holds three rows, the second with `Description` `Hose` and `Quantity` 0, and `f.Error("Items.1.Quantity")` is `is not a whole number`

#### Scenario: Values given by Again
- **WHEN** the function appends an empty row to two submitted rows and returns `ui.Again(in)`
- **THEN** `v.Items` holds three rows in the page rendered again

#### Scenario: File field in the input of Again
- **WHEN** a form with `Avatar *multipart.FileHeader` receives a file and its function returns `ui.Again(in)`
- **THEN** `f.Values(init).Avatar` is `nil` in the page rendered again

### Requirement: Form placement is checked at generation
`templstack generate` SHALL refuse `f.Attrs()` anywhere but as a direct spread
on a `<form>` element, a form element with `Attrs` that also has `method`,
`action` or `enctype`, a second `Attrs` on one element, and a constant
argument of `f.Error` that is neither `""` nor a field path of `T`. A row's
field SHALL be a field path with its index (`Items.0.Price`); the row field
(`Items`), a row (`Items.0`) and a row's field without its index
(`Items.Price`) SHALL NOT.

#### Scenario: Attrs on a div
- **WHEN** a template writes `<div { signup.Attrs()... }>`
- **THEN** generation fails naming `<form>`

#### Scenario: Misspelled field
- **WHEN** a template writes `signup.Error("Emial")`
- **THEN** generation fails with a message that `Signup` has no field `Emial`

#### Scenario: Row's field with its index
- **WHEN** a template writes `order.Error("Items.0.Price")`
- **THEN** generation succeeds

#### Scenario: Row field
- **WHEN** a template writes `order.Error("Items")`
- **THEN** generation fails with a message that `Order` has no field `Items`

#### Scenario: Row
- **WHEN** a template writes `order.Error("Items.0")`
- **THEN** generation fails with a message that `Order` has no field `Items.0`

#### Scenario: Row's field without its index
- **WHEN** a template writes `order.Error("Items.Price")`
- **THEN** generation fails with a message that a row's field takes its index, as in `Items.0.Price`

## ADDED Requirements

### Requirement: Row names
The body name of a row's field SHALL be the path of the row field, the row's
index and the field's name, joined by dots: `Items.0.Description`. An index
SHALL be decimal, from 0 to 999, without leading zeros. Any other name of a
row field SHALL be no field path, answered 400 before the function runs: one
without an index, with an index that is not of this form, with an index
after a field that is no row field, or the row field's name alone.

#### Scenario: Leading zero
- **WHEN** the body holds `Items.01.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Index too high
- **WHEN** the body holds `Items.1000.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Row field without an index
- **WHEN** the body holds `Items.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Index after a struct
- **WHEN** `Customer` is a nested struct and the body holds `Customer.0.Name=Ann`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Placeholder in a name
- **WHEN** the body holds `Items.%23.Price=1`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Row field alone
- **WHEN** the body holds `Items=x`
- **THEN** the answer is 400 and the function does not run

### Requirement: Decoding of rows
Row N SHALL take the values whose names carry index N, each by the rule of
its field. The indexes of a row field SHALL run from 0 without a gap, else
400 before the function runs, and the slice SHALL hold one row per index
sent, in index order. An absent row slice SHALL be empty, not nil. A field of one row given twice
SHALL be 400; a number that does not parse a field error under its full path.

#### Scenario: Gap in the indexes
- **WHEN** the body holds `Items.0.Key=1&Items.0.Description=Pump&Items.2.Key=3&Items.2.Description=Hose`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Indexes not from 0
- **WHEN** the body is `Items.999.Description=Pump`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Two row fields
- **WHEN** the input has row fields `Items` and `Order.Items` and the body holds `Items.0.Key=1&Items.1.Key=2&Order.Items.0.Key=7`
- **THEN** `Items` holds two rows and `Order.Items` one

#### Scenario: No rows
- **WHEN** the body holds no name of `Items`
- **THEN** `Items` is an empty slice, not nil, and the function runs

#### Scenario: Unchecked checkbox in a row
- **WHEN** a row has `Urgent bool` and the body holds `Items.0.Description=Pump&Items.0.Urgent=on&Items.1.Description=Hose`
- **THEN** row 0 is urgent and row 1 is not

#### Scenario: Field of a row given twice
- **WHEN** the body holds `Items.0.Quantity=1&Items.0.Quantity=2`
- **THEN** the answer is 400 and the function does not run

#### Scenario: Number of a row that does not parse
- **WHEN** the body holds `Items.0.Description=Hose&Items.0.Quantity=abc`
- **THEN** the function does not run and the answer is a failure with the field error `is not a whole number` for `Items.0.Quantity`

### Requirement: Fields of a row
A row's struct SHALL follow the field rule of the input, and its fields SHALL
be `string`, `int`, `float64`, `bool` or named types of those. A row with a
struct, a slice, a file field, or no field, or whose longest name with the
index 999 exceeds 256 bytes, SHALL panic when the program starts, naming the
form and the field. A row field SHALL be accepted at any level of the input,
its row's struct counting as one of the 8 levels.

#### Scenario: Rows in a row
- **WHEN** a row has a field `Parts []struct{ Name string }`
- **THEN** the program panics at start, naming the form and `Items.Parts`

#### Scenario: File in a row
- **WHEN** a row has a field `Photo *multipart.FileHeader`
- **THEN** the program panics at start, naming the form and `Items.Photo`

#### Scenario: Name too long from some row on
- **WHEN** a row's leaf is named so that its name is 256 bytes for row 0 and 258 bytes for row 999
- **THEN** the program panics at start, naming the form and that leaf

#### Scenario: Rows in a nested struct
- **WHEN** `T` has `Order struct{ Items []Item }` and the body holds `Order.Items.0.Description=Pump`
- **THEN** the function receives one row in `Order.Items`

### Requirement: Errors of a row's field
A row's field SHALL take errors by its full path: `ui.Invalid` and
`f.Error` take `Items.1.Quantity`, the runtime's 422 body carries it, and the
runtime moves focus to the control of that name. An error key SHALL be up to
8 identifiers joined by dots, with at most one index between two of them,
at most 256 bytes. An `Invalid` naming the row field, a row, or a row's field
without its index SHALL be a logged 500.

#### Scenario: Error of a row with the runtime
- **WHEN** the function returns `ui.Invalid("Items.1.Quantity", "must be positive")` for a runtime submission
- **THEN** the answer is 422 with body `{"errors":{"Items.1.Quantity":"must be positive"}}`

#### Scenario: Focus on the row's field
- **WHEN** focus is in the form and the answer is 422 with an error for `Items.1.Quantity`
- **THEN** focus moves to the control named `Items.1.Quantity`

#### Scenario: Error without its index
- **WHEN** the function returns `ui.Invalid("Items.Quantity", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Error with a placeholder
- **WHEN** the function returns `ui.Invalid("Items.#.Quantity", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Error on the row field
- **WHEN** the function returns `ui.Invalid("Items", "x")`
- **THEN** the answer is a logged 500

#### Scenario: Key with two indexes
- **WHEN** a 422 body holds the error key `Items.0.1.Quantity`
- **THEN** the runtime sets `Failed()` to `malformed response`

### Requirement: Row names in templates
`f.Name(rows, i, field)` SHALL return the body name of field `field` of row
`i` of the row field `rows`, on the server and in reactive expressions.
`templstack generate` SHALL refuse a constant `rows` that is no row field of
`T` and a constant `field` that is no field of its row. On the server `Name`
SHALL panic, naming the form, for an index outside 0 to 999 or a path that
is no row's field.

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

### Requirement: Row limit for templates
`ui.FormRows` SHALL be the row limit, 1000, for a template that clamps the
rows it renders from what the visitor sent, such as a shard's argument.

#### Scenario: Rows of a shard argument clamped
- **WHEN** a crafted shard request gives the rows' shard 1001 rows and the shard renders `shown(rows)`, its rows clamped to `ui.FormRows`
- **THEN** the shard renders rows 0 to 999 and no render fails

### Requirement: Showing the form again
`ui.Again(in)` returned by a form's function, alone or joined with
`ui.Invalid` errors, SHALL be a failure that shows the input `in` with the
joined errors, none when alone. A runtime submission SHALL get the 422 of
those errors, `{}` when none, logged as a warning naming the form when none.
Of several `Again` the first SHALL win. A `cx.Redirect` SHALL win over it; a
`cx.Stay` SHALL NOT change it.

#### Scenario: Row added without JavaScript
- **WHEN** the visitor, JavaScript off, submits two rows with the button `<button name="Add" value="true" formnovalidate>` and the function returns `ui.Again(in)` with an empty row appended
- **THEN** the page comes back with 422, three rows, the two rows' text, and no error

#### Scenario: Again with the runtime
- **WHEN** the function returns `ui.Again(in)` alone for a runtime submission
- **THEN** the answer is 422 with body `{"errors":{}}`, a warning naming the form is logged, the form's errors are cleared, and the controls keep their values

#### Scenario: Again with an error
- **WHEN** the function returns `errors.Join(ui.Again(in), ui.Invalid("Items.0.Price", "is required"))` for a document submission
- **THEN** the page comes back with 422, the input `in`, and the error for `Items.0.Price`

#### Scenario: First Again wins
- **WHEN** the function returns `errors.Join(ui.Again(a), ui.Again(b))` for a document submission
- **THEN** the page is rendered with the input `a`

#### Scenario: Redirect before Again
- **WHEN** the function calls `cx.Redirect("/orders")` and returns `ui.Again(in)` for a document submission
- **THEN** the answer is 303 with `Location: /orders`

#### Scenario: Again after a stay
- **WHEN** the function calls `cx.Stay()` or `cx.Stay(ui.KeepValues)` and returns `ui.Again(in)`
- **THEN** the answer is the failure, not the stay answer

#### Scenario: Row removed in the middle without JavaScript
- **WHEN** the visitor, JavaScript off, removes the second of three rows and the function returns `ui.Again(in)` without it
- **THEN** the page comes back with the two rows named `Items.0` and `Items.1`, and sending its fields again is no gap

#### Scenario: Button left to the browser
- **WHEN** the runtime runs and the visitor clicks `<button name="Add" value="true" formmethod="post" formnovalidate>`
- **THEN** the runtime does not handle the submit, the browser posts the form, and the page comes back with the row added
