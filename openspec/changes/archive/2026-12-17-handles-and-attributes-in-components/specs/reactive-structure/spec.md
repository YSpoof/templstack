# Spec Delta

## ADDED Requirements

### Requirement: A component's handles are hidden parameters
A component that reads a procedure, a stream, a resource or a form (`ui.Form`)
declared as a package variable of its own package, unexported ones too, SHALL
take it as a hidden parameter of its browser form, after the builder, and
every caller, a block or a page's view of the same package or of another,
SHALL pass it after the form's reference. A caller of the same package SHALL
capture the variable by its name. A handle's name is public already (it is an
endpoint). A component that calls such a component SHALL take its handles in
turn, also when it renders them as children of another component.

#### Scenario: A procedure of the component's package
- **WHEN** a block calls `renameButton(s)` and `renameRow(s)`, which calls it, `renameButton` reading the procedure `Rename` of its package in a handler and `Rename.Pending()` in an attribute
- **THEN** the block builds and the browser's markup and the signals of its markers equal the server's

#### Scenario: Handles in children
- **WHEN** a block calls `renameFrame(p.Name)`, which reads `Rename`, with children that bind a field of the block's state, read `Rename.Pending()` and call `kit.Shout`
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: A form of the component's package
- **WHEN** a block calls `signupOwn(s)`, which writes the attributes, a field, the error element and `Signups.Error("Email")` of the form `Signups` of its package and reads `Rename`, alone and as the children of `renameFrame`
- **THEN** the block builds with the form's descriptor from the page's table, and the browser's markup and signals equal the server's

#### Scenario: A page's view
- **WHEN** the case page `/formhandles` renders on the server, its view in the browser, and its form is submitted and fails
- **THEN** each page region, with the state identities, equals the server's, also for a component that is an island's fallback

### Requirement: A handle of another package travels by its registered name
A block or a view of one package that calls a component of another package that
reads a handle its own package declares SHALL pass it as `templstackui.Handle("PKGPATH.name")` (package
`ui/gen`), PKGPATH the import path of the component's package: the generated
`templstack_forms_templ.go` of that package SHALL call
`templstackui.RegisterHandles` from `init` with every handle the forms of its
components read, by qualified name, so that an unexported handle needs no
import. `Handle` SHALL panic with `ui/gen: Handle: NAME is not registered:
generate both packages in one run (templstack generate ./...)` for a name no
package registered.

#### Scenario: An unexported procedure of another package
- **WHEN** a block calls `kit.Shout(s)`, which reads `kit`'s unexported procedure `shout`
- **THEN** the block passes `templstackui.Handle("PKGPATH.shout")`, `kit`'s forms file registers it, and the browser's markup equals the server's

#### Scenario: The generated Go
- **WHEN** the tree `testdata/formhandles` is generated and the root's files are type-checked
- **THEN** they have no error, and the root's blocks and view pass `kit`'s handles by `Handle`

### Requirement: A handle hidden by a variable stops the caller
A block or a view of the component's own package that calls a component
reading a handle SHALL stop, with `calls X, which reads H, a handle its package
declares, which a variable of the same name hides here: rename one of them`,
when a variable of the block's Go, in scope where the block or the view
captures, has the handle's name.

#### Scenario: A parameter named like the procedure
- **WHEN** `Shadowed(save string)` has a block that calls `saveButton`, which reads the package's procedure `save`
- **THEN** generation warns `reads state but is rendered once on the server; the browser cannot render it again because its body calls saveButton, which reads save, a handle its package declares, which a variable of the same name hides here: rename one of them (at app.templ:47:4)`

### Requirement: A form's fingerprint covers its handles
The fingerprint of the browser form of a component (`Forms fingerprints checked
at start-up`) SHALL change with the list of handles the form takes, their names
and their types, so a caller generated against another list is refused at
start-up.

#### Scenario: Another list or another type
- **WHEN** a form's handle changes type under the same name, or the form takes one handle more
- **THEN** each change gives another fingerprint, and the three fingerprints differ

### Requirement: Attributes passed to a component
A handler or a trigger of package `on` (`on.Click(...)`, `on.Mount`,
`on.Visible`, `on.Close`, `on.Leave`, `on.Flash`, `on.Failure`), a ref's `Attr()`,
`Join` of attributes (its `nil` parts dropped, a duplicate key kept in order,
as `rx.Join`), an empty `Join()` and `nil` for a `templ.Attributes` parameter
SHALL be passed to a component as an argument of type `templ.Attributer` or
`templ.Attributes`, and spread by it, in a block or a page's view. The handler
SHALL be the caller's: its table entry and captures are the caller's, and its
marker is written where the component spreads the attributes. A component that
joins attributes of its own (`Join(own.Attr(), attrs)`) SHALL build. A
component that spreads `Join(...)` directly on an element SHALL build.

#### Scenario: Handlers, triggers, refs and Join
- **WHEN** a block passes `on.Click(...)`, `Join(templ.Attributes{...}, on.Click(...))`, `Join(r.Attr(), templ.Attributes{...})`, `Join()`, `Join(nil, a, b)` with a duplicate key, `on.Visible`, `on.Leave`, `Join(on.Flash(...), on.Failure(...))`, `on.Close` to a component that joins a ref of its own, and `nil` to a map parameter, also in keyed rows
- **THEN** the browser's markup and the signals of its markers equal the server's for each argument

#### Scenario: A page's view
- **WHEN** the case page `/attrargs` passes handlers, a ref's `Attr`, `Join` with literals and duplicate keys and an empty `Join` at page level and in a block, with state declared around them
- **THEN** each page region, with the state identities, equals the server's

### Requirement: What attributes passed to a component cannot be
Attributes that may hold a handler or a trigger (a parameter or a local made
of one, `Join` of one) SHALL stop a block or a view when they are spread or
passed on inside a `for` loop they were not made in (`uses a inside a for loop,
attributes made outside it that may hold a handler or a trigger: make them
inside the loop, or spread them outside it`), or when they are made into a
component value (`makes a component value of X with attributes that may hold a
handler or a trigger: call the component with @ where it renders`). A spread of
the result of a Go function of the module SHALL stop (`spreads F(), attributes a
Go function makes: write the templ.Attributes literal in the template`).
`BindField`, `BindAt` and `ConfirmLeave`, and `Bind` and `BindGroup`, passed to
a component or to `Join` SHALL be an error at generation, as an unsupported
form of a handler is: `Bind cannot stand in Join or be passed to a component:
its form depends on the element it is spread on, which the generator does not
see there; spread it directly on the element, and pass a component the signal`,
`BindField cannot stand ...`.

#### Scenario: Used in a loop it was not made in
- **WHEN** a block ranges over a list and spreads `a`, made outside the loop from `on.Click`
- **THEN** the block stops with `uses a inside a for loop, attributes made outside it that may hold a handler or a trigger: make them inside the loop, or spread them outside it`

#### Scenario: A Go function's result
- **WHEN** a block spreads `linkAttrs()`, a function of the module that returns `templ.Attributes`
- **THEN** the block stops with `spreads linkAttrs(), attributes a Go function makes: write the templ.Attributes literal in the template`

#### Scenario: Made into a component value
- **WHEN** a block makes a component value of `attrsArg(m)` with attributes that may hold a handler
- **THEN** the block stops with `makes a component value of attrsArg with attributes that may hold a handler or a trigger: call the component with @ where it renders`

#### Scenario: A field binding passed to a component
- **WHEN** a template writes `@Box(BindField(person, "Email"))` or `@Box(Join(BindField(person, "Email")))`, or passes a `Bind`, a `BindGroup`, a `Class`, a `Style`, a `Keep` or a `ConfirmLeave` to `Box`
- **THEN** generation fails at the argument, with the message of the construct

### Requirement: A component in a field of a struct stops
A block or a view SHALL stop at `@o.Actions`, a `templ.Component` held in a field
of a struct that is neither a parameter nor a local holding a struct built at a
call of a component (`shard-handles-functions-and-structs-in-views` makes
those build), with `renders o.Actions, a templ.Component in a field of a struct,
which the browser cannot hold: pass the component as the children of the call,
or as an argument of its own`.

#### Scenario: Actions in an options struct
- **WHEN** a block renders `@shownOptions.Actions`, `shownOptions` a package variable of a struct type with a `templ.Component` field
- **THEN** the block stops with the message above and the warning names the place of the render

## MODIFIED Requirements

### Requirement: Attributes as values
A `templ.Attributes` literal with constant keys SHALL be compiled at
generation to the attribute text templ's `RenderAttributes` writes: the keys
sorted by their bytes, each value escaped and, for a key in the URL context
(`href`, `src`, `action`, `xlink:href`, ... in any case), sanitized; `false`
and `nil` dropped, `true` a bare name, `templ.KV(s, on)` written as `s` when
`on`; the values evaluated in the order written. A value of `string`, `int`,
`float64`, `bool`, `templ.SafeURL` or `templ.KV(string, bool)` SHALL build. A
value of type `templ.Attributes` or `templ.Attributer` (a ref's `Attr`, a
literal, `Join` of attributes, a handler or a trigger of package `on`, a local
or a parameter of the template) SHALL be attribute text, made where Go makes
the value and written where it is spread, passed on to a component or
declared. A block SHALL stop at a map or attributes from outside the block or
the view (`uses m, attributes from outside the block or the view: a map does
not travel; write the templ.Attributes literal inside it`), a key that is not a
constant (`spreads templ.Attributes with the key k: write each key as a
constant attribute name`), a key in the event, style, `srcset`, `srcdoc` or
animation context (`spreads templ.Attributes with the key "onclick", an
attribute in the event context: use a handler of package on`), a value of
another type (`spreads templ.Attributes with the key "data-l" of type level,
which templ skips or the browser cannot write: give it a string, an int, a
float64, a bool, a templ.SafeURL or templ.KV(string, bool)`) and any other
spread (`spreads templ.Attributes`).

#### Scenario: Every kind of value
- **WHEN** a block spreads a literal with a string, a bool, an int, a float, `false`, `templ.KV`, `nil`, URL keys by name and in upper case, a `templ.SafeURL` and an empty literal, a local spread, and a literal passed on to a component that spreads it
- **THEN** the browser renders what the server renders for each argument of the cases

#### Scenario: A map from outside
- **WHEN** a block passes `m`, a parameter of type `templ.Attributes`, to a component
- **THEN** the block stops with `uses m, attributes from outside the block or the view: a map does not travel; write the templ.Attributes literal inside it`

#### Scenario: A key that is no constant
- **WHEN** a block spreads `templ.Attributes{k: "v"}`, `k` a parameter
- **THEN** the block stops with `spreads templ.Attributes with the key k: write each key as a constant attribute name`

#### Scenario: A key in the event context
- **WHEN** a block spreads `templ.Attributes{"onclick": "x()"}`
- **THEN** the block stops with `spreads templ.Attributes with the key "onclick", an attribute in the event context: use a handler of package on`

#### Scenario: A value of a named type
- **WHEN** a block spreads `templ.Attributes{"data-l": lvl}`, `lvl` of the module's type `level`
- **THEN** the block stops with the text that lists the types a value may have

#### Scenario: Join
- **WHEN** a block spreads `Join(templ.Attributes{"a": "b"})` on an element
- **THEN** the block builds, and writes the attribute text of its parts in order
