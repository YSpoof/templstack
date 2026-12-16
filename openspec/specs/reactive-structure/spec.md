# reactive-structure Specification

## Purpose

An `if`, `for` or `switch` of a template whose header reads state is rendered
by the server as templ does and rendered again in the browser, from a
translated function, whenever that state changes, with no request.

## Requirements

### Requirement: Structure that reads state renders again in the browser
An `if`, `for` or `switch` of a template whose header reads state SHALL be
rendered again in the browser whenever that state changes, unless the line
before it is `//templstack:static`. Its header and body SHALL translate. The
server SHALL render it as templ does, and the browser SHALL render it again
with no request.

#### Scenario: A filtered list
- **WHEN** a page writes `for _, w := range filter(words, query.Get()) { <li>{ w }</li> }` and the visitor types into a field bound to `query`
- **THEN** the list shows the words that match, and no request is sent

#### Scenario: A panel
- **WHEN** a page writes `if open.Get() { <section>...</section> }` and a click sets `open`
- **THEN** the section appears, with markup the server never wrote, and goes when `open` is false again

### Requirement: The rule and its constructs
A block's header and body SHALL be made only of the constructs of the
generator's construct table (docs/structure.md lists them). Anything else
SHALL keep the structure rendered once on the server, and generation SHALL
warn at the structure with the first construct that stops it and its
position.

#### Scenario: Allowed constructs
- **WHEN** a body holds elements, text, `{ expr }`, attributes, nested `if`, `for` over a slice and `switch`, `{{ x := expr }}`, a call of a component of the same file, and a handler of package `on`
- **THEN** the structure is a block

#### Scenario: A shard placed in a body
- **WHEN** a page writes `if open.Get() { @results.Component(q) }`
- **THEN** generation warns `reads state but is rendered once on the server; the browser cannot render it again because its body places a shard (at FILE:L:C)` followed by the shard hint, and the structure is rendered once

#### Scenario: A script in a body
- **WHEN** a body holds a `<script>` element
- **THEN** generation warns that its body writes a `<script>` element

### Requirement: Opt-out
The Go comment line `//templstack:static`, as the last node before a
structure among its siblings, SHALL keep that structure rendered once on the
server, with nothing added to its markup and no warning. Before a structure
that reads no state, or before no structure, generation SHALL warn that it
should be removed.

#### Scenario: Opted out
- **WHEN** a page writes `//templstack:static` before `if count.Get() > 3 { ... }`
- **THEN** generation gives no warning and the server's markup has no block comments

#### Scenario: Opt-out without state
- **WHEN** a page writes `//templstack:static` before `if ready { ... }` with `ready` a plain bool
- **THEN** generation warns `templstack:static stands before a block that reads no state; remove it`

### Requirement: Same markup on both sides
For the same values, the markup the browser's function writes for a block
SHALL equal the server's, byte for byte, except the payloads of markers.
Text and attribute values SHALL be written as templ writes them: `fmt`'s
text, HTML escaping, URL sanitizing in URL attributes.

#### Scenario: Hostile text
- **WHEN** a block shows `{ name }` with `name` holding `"><script>alert(1)</script>`
- **THEN** both sides write `&#34;&gt;&lt;script&gt;alert(1)&lt;/script&gt;`

#### Scenario: Script URL
- **WHEN** a block writes `<a href={ link }>` with `link` holding `javascript:alert(1)`
- **THEN** both sides write `href="about:invalid#TemplFailedSanitizationURL"`

### Requirement: Block comments
The server SHALL write a block as `<!--ts% TOKEN REF PAYLOAD-->`, templ's
markup of the block, and `<!--/ts% TOKEN-->`, or `<!--/ts% TOKEN STATES-->`
with `STATES` the JSON array of the identities of the `State` calls the body
made, and each list of rows rendered alone between `<!--ts%r TOKEN -->` and
`<!--/ts%r TOKEN-->`. Test helpers that strip the framework's markup SHALL
strip them.

#### Scenario: Stripped render
- **WHEN** a page with a block is rendered, and its framework markup is stripped
- **THEN** the result equals the render of the same page with the block opted out

#### Scenario: A list of rows
- **WHEN** a block writes `<ul>` with `for _, w := range list.Get() { <li data-templstack-key={ w.ID }>...</li> }`
- **THEN** the rows stand between one `<!--ts%r TOKEN -->` and one `<!--/ts%r TOKEN-->` inside the `<ul>`, with nothing per row

### Requirement: Live payloads only in a client render
A marker whose payload is `@N` SHALL be bound only by the walk of markup the
browser rendered itself; elsewhere it SHALL be skipped and reported.

#### Scenario: A page marker with a live payload
- **WHEN** a page's markup holds a marker with the page's token and the payload `@0`
- **THEN** the binding is skipped and reported

### Requirement: Rows and state in a body
Rows SHALL keep their elements across renders by their `data-templstack-key`
or `id`. `State` declared in a block's body SHALL keep its signal per row key
and branch across renders; a row that leaves loses it. `State` SHALL be
refused in a row whose element has no key, and in a block inside a shard.

#### Scenario: Row state kept across a filter
- **WHEN** rows keyed by id each declare `{{ n := State(ctx, 0) }}`, row 2 is clicked to 1, and the list is filtered so row 2 moves
- **THEN** row 2 still shows 1

#### Scenario: Row that comes back
- **WHEN** row 2 leaves the list and comes back
- **THEN** its state starts from its initial value

### Requirement: Disposal of a body
A render again SHALL stop every effect, listener and trigger of the markup it
replaces before it binds the new markup, and the `ui.After` timers of its
effects and of the triggers `visible`, `size` and `interval`. A row rendered
alone that is unchanged or moved SHALL keep them. A handler's run and its
`ui.After` timers SHALL belong to the page, as in a shard.

#### Scenario: Timer of a panel that closes
- **WHEN** a handler in a panel starts a `ui.After` timer and the panel closes before it fires
- **THEN** the timer's function runs, and its write to a signal declared outside the panel shows

#### Scenario: Effect's timer of a panel that closes
- **WHEN** an `Effect` function in a panel starts a `ui.After` timer and the panel closes before it fires
- **THEN** the timer's function does not run

#### Scenario: Trigger of an unchanged row
- **WHEN** a row with `on.Visible` is in view and another row of its list changes
- **THEN** the row's trigger does not run again

### Requirement: A block publishes only what it reads
A block SHALL stop, rendered once on the server with a warning naming the
value, the unread fields and the remedies, when a value it captures that is
not state holds a struct with an exported field the block never reads. Only
a field selector SHALL count as a read, followed through the components and
package functions it calls; a struct SHALL count as read whole only when a
handler or effect function hands the block's own value that is not state to
a call that is not a builtin.

#### Scenario: Users with emails
- **WHEN** a block over state ranges `users`, a slice of `User{Name, Email}` that is not state, and shows only `u.Name`
- **THEN** generation warns that the block reads users, whose field User.Email it does not show, and the page holds no email

#### Scenario: A view type
- **WHEN** the block ranges a slice of `Card{Name}` and shows the name
- **THEN** it is a block

#### Scenario: Through a component
- **WHEN** the block passes each user to a component of the file that shows only the name
- **THEN** generation warns as for the loop itself

#### Scenario: State
- **WHEN** the block ranges `list.Get()`, a signal of users
- **THEN** it is a block

#### Scenario: A helper that takes the length
- **WHEN** the block shows `{ names(users) }` and `names` returns `len(list)`
- **THEN** generation warns that the block reads users, whose fields it does not show

#### Scenario: A helper that reads a field
- **WHEN** the block shows `{ o.Name } { contact(o) }` and `contact` of the package returns `o.Email`
- **THEN** it is a block

#### Scenario: Handed to state in a handler
- **WHEN** a row's handler writes `picked.Set(o)`
- **THEN** every field of `o`'s type counts as read

#### Scenario: A state value handed beside the rows
- **WHEN** the block shows only `u.Name` of `users` and a handler writes `picked.Set(me.Get())` with `me` a signal of `User`
- **THEN** generation warns that the block reads users, whose fields it does not show

#### Scenario: A length in a handler
- **WHEN** the block shows only `u.Name` of `users` and a handler writes `n.Set(len(users))`
- **THEN** generation warns that the block reads users, whose fields it does not show

### Requirement: State in a component of a row
State declared in a component that a block's row calls SHALL be kept by the
key of the element the component starts with; without such a key the block
SHALL stop as a row with state and no key. A block in a shard SHALL stop at
every call of a component that declares state.

#### Scenario: Reversed component rows
- **WHEN** rows call `@counted(id)` whose `<li id>` declares `State` and the rows are reversed
- **THEN** each row keeps its count

### Requirement: No block in SVG or MathML
A block whose nearest enclosing element is `<svg>` or `<math>` or inside one,
outside a `foreignObject`, SHALL stop. The browser SHALL bind one that a
component brings there as the server wrote it and report it. The development
check SHALL compare element namespaces.

#### Scenario: A block in a drawing
- **WHEN** `if n.Get() > 0 { <circle/> }` stands inside `<svg>`
- **THEN** generation warns that it is inside <svg>

### Requirement: A block changes only its own Go
The generator SHALL change no Go outside a block's statement for the block;
a component whose float product would need a conversion SHALL stop a block
that calls it.

#### Scenario: A component with a float product
- **WHEN** a block calls a component that writes `{ x*x + 1 }` with `x` a float64
- **THEN** generation warns that it calls the component, which multiplies floating-point values, and the component's Go is unchanged

### Requirement: Script and style in any case
`<script>` and `<style>` SHALL stop a block whatever the case of their name.

#### Scenario: Mixed case
- **WHEN** a block's body holds `<sCRIPT>x()</sCRIPT>`
- **THEN** generation warns that its body writes a <script> element

### Requirement: Style in a block's rows under a strict policy
The markup a block renders in the browser SHALL carry its `Style` markers
with the page's token, so that under `style-src 'self'` without
`style-src-attr 'unsafe-inline'` a `Style` element of a row gets its
declarations through the style object at bind and on each change, and a
kept element's style attribute without a `Style` marker SHALL be written as
an attribute.

#### Scenario: Row made by the browser
- **WHEN** a block under the policy renders a new row whose paragraph has `Style("display:block", "width", w.Get())`
- **THEN** the paragraph is shown with its width, follows `w`, and a style attribute of the row's own stays blocked

### Requirement: Rows rendered again alone
A `for` of a block's own body, not inside another `for`, whose row is one
element with no space between rows, SHALL render its rows again alone: only
rows whose markup or captured values changed, and new rows, SHALL be parsed,
in the context of the list's parent, morphed and bound; a removed row's
bindings SHALL stop; an unchanged or moved row SHALL keep its element and
bindings, also when the markup around the rows changes. Anything else SHALL
render the block whole.

#### Scenario: One row changes
- **WHEN** one row of 1000 changes its text
- **THEN** only that row is parsed and bound again, and the others keep their elements and bindings

#### Scenario: A captured value that is not shown
- **WHEN** a row's handler captures a field that changes but is not shown
- **THEN** the row is bound again, and its handler acts on the new value

#### Scenario: Equal data in a new slice
- **WHEN** the list is set to a new slice with equal rows
- **THEN** no row is parsed or bound again

#### Scenario: Repeated keys
- **WHEN** two rows of a list have the same key
- **THEN** the block renders whole, as before, and the next render with unique keys reports nothing

#### Scenario: Rows in SVG
- **WHEN** an HTML block holds `<svg>` with a list of `<circle>` rows and a point is added
- **THEN** every circle is an SVG element

#### Scenario: A list inside Keep
- **WHEN** a block holds a list inside an element kept whole and another list after it
- **THEN** the block renders whole, and the other list's handlers act on its own rows

#### Scenario: A value changed during the bind
- **WHEN** a control before the block corrects a value the rows show while the page binds
- **THEN** the next change renders the block whole, and every row shows the corrected value

#### Scenario: A count beside the rows
- **WHEN** a block shows `{ len(items.Get()) } left` beside its rows and a row is added
- **THEN** the count and the new row alone are parsed, and the other rows keep their bindings
