# reactive-structure Specification

## Purpose

An `if`, `for` or `switch` of a template whose header reads state is rendered
by the server as templ does and rendered again in the browser, from a
translated function, whenever that state changes, with no request.

## Requirements

### Requirement: Structure that reads state renders again in the browser
An `if`, `for` or `switch` of a template whose header reads state SHALL be
rendered again in the browser whenever that state changes, unless the line
before it is `//templstack:static`. The header of a `switch` is its tag and
each of its `case` expressions. Its header and body SHALL translate. The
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
- **WHEN** a body holds elements, text, `{ expr }`, attributes, nested `if`, `for` over a slice and `switch`, `{{ x := expr }}`, a call of a component of the same package, and a handler of package `on`
- **THEN** the structure is a block

#### Scenario: A shard placed in a body
- **WHEN** a page writes `if open.Get() { @results.Component(q) }`
- **THEN** generation warns `reads state but is rendered once on the server; the browser cannot render it again because its body places a shard (at FILE:L:C)` followed by the shard hint, and the structure is rendered once

#### Scenario: A script in a body
- **WHEN** a body holds a `<script>` element
- **THEN** generation warns that its body writes a `<script>` element

### Requirement: Opt-out
The Go comment line `//templstack:static`, alone or with a reason after a space
or a tab, before a structure among its siblings with only white space and
other comments between them, SHALL keep that structure rendered once on the
server, with nothing added to its markup and no warning. Before a structure
that reads no state, outside every block, generation SHALL warn
`templstack:static stands before a block that reads no state: the mark only
keeps this markup out of the blocks that render this component`; before what
is no structure, it SHALL warn that the mark should be removed.

A block that would render a marked structure, at any depth or through a
component it calls, a component value or children, SHALL stop, also when the
marked structure reads no state, with `holds a block marked
//templstack:static, which only the server renders: the whole block stays on
the server`, of the class `static`: the browser would render the marked markup
with it, and its code is public. A block beside it SHALL be built. A page's
view renders a marked structure outside its blocks in place, its code holding
the page's markup (capability `page-views`); a marked structure inside a block
of a view stops that block, and the view with it.

A comment before an `if`, a `for` or a `switch` that reads as the mark but for
white space after the slashes or around the colon, for being a block comment,
or for punctuation right after `static`, SHALL be an error of generation, with
or without a reason: the structure would be a block. A longer word, as
`//templstack:staticx` or `//templstack:static-list`, SHALL stay a comment.
The spelling of marks elsewhere is that of every mark (capability `routing`,
"A mark that would mark nothing is an error").

#### Scenario: Opted out
- **WHEN** a page writes `//templstack:static` before `if count.Get() > 3 { ... }`
- **THEN** generation gives no warning and the server's markup has no block comments

#### Scenario: Opt-out without state
- **WHEN** a page writes `//templstack:static` before `if ready { ... }` with `ready` a plain bool
- **THEN** generation warns `templstack:static stands before a block that reads no state: the mark only keeps this markup out of the blocks that render this component`

#### Scenario: Alone or with a reason
- **WHEN** `//templstack:static`, also followed by a space or a tab and a reason, or by other Go or HTML comments, stands before a block over state
- **THEN** the block is not built and there is no warning, while `//templstack:staticx`, `//templstack:static-list`, `// templstack:staticx` and `// a templstack:static block` leave it built (`internal/templgen` `TestStaticMarkSpellings`, `TestStaticMarkAcrossComments`)

#### Scenario: A mark before no structure
- **WHEN** the mark and a comment stand before a paragraph
- **THEN** generation warns at the mark that it stands before no `if`, `for` or `switch` (`TestStaticMarkAcrossComments`)

#### Scenario: A misspelled mark
- **WHEN** `//templstack: static`, `// templstack:static`, `//templstack :static`, `/* templstack:static */`, `//templstack:static: it is a secret` or `//templstack:static,` stands before an `if`, also one inside another block
- **THEN** generation fails at the comment, saying that it has white space after the colon, that it reads as a static mark or that the mark has no white space after its word (`TestStaticMarkSpellings`)

#### Scenario: A marked block inside a block
- **WHEN** a marked structure stands in a branch, a case, a row or an element of a block over state, or in a component, component value or children the block calls or holds
- **THEN** the outer block is not built, the marked markup is in no script, and a warning says that its body holds a marked block (`TestStaticMarkNested`, `TestStaticMarkAcrossComments`)

#### Scenario: Beside a block
- **WHEN** a block holds a marked structure and another block stands after it
- **THEN** the second is built (`TestStaticMarkBeside`)

#### Scenario: In a page's view
- **WHEN** a page has a marked `switch` outside its blocks, in its template, a component it calls, a component value or children
- **THEN** the view renders it in place, with no block of its own and no warning (`TestStaticMarkInView`)

#### Scenario: In a block of a view
- **WHEN** a marked block stands inside a block of a page, or of a component it calls
- **THEN** the page has no view, its verdict being the stop of class `static` (`TestStaticMarkInBlockOfView`)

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

A block is inside a shard, for this refusal, when it stands in the template of a
shard component (`shards`) or in a helper of it: a component of the package that
only that template and other helpers of it call, each call passing one of the
shard's arguments on, as it is, at the same parameter. A block of any other
component the shard calls, one it gives no argument of its own or one of another
package, is not checked: it SHALL be built without a warning, and its state can
show another value after an answer.

The generator SHALL refuse a block inside a shard that holds a `State` or a
`Ref`, declared in the block, in a component it calls, or in a component value
that the block or such a component makes, in the package or in another of the
module. The block SHALL be rendered once on the server with a warning that its
body declares state inside a shard; where the state is hidden in a component
value that a called component makes, the warning SHALL name the component the
block calls. A component value that holds neither, and a parameter that takes
one, SHALL NOT stop the block, and outside a shard a `State` hidden in a
component value SHALL stop nothing. The reason: the server numbers a shard's
state at each answer while a block's follows its branches and rows, so after
the browser closes and reopens a branch, or removes a row, the next answer of
the shard would give a `State` another one's value.

#### Scenario: Row state kept across a filter
- **WHEN** rows keyed by id each declare `{{ n := State(ctx, 0) }}`, row 2 is clicked to 1, and the list is filtered so row 2 moves
- **THEN** row 2 still shows 1

#### Scenario: Row that comes back
- **WHEN** row 2 leaves the list and comes back
- **THEN** its state starts from its initial value

#### Scenario: A State hidden in a called component
- **WHEN** a shard's block calls a component that gives `ui.NotFound` a component with a `State` or a `Ref`, gives it to a component that renders it, holds it in a struct or a local, or gives `ui.NotFound` a component whose body does so
- **THEN** the block is rendered once on the server with the warning `calls X, whose body declares state inside a shard`, X being the component the block calls (`internal/templgen` `TestHiddenStateInShards`: `a State given to ui.NotFound`, `a Ref given to ui.NotFound`, `a State given on`, `a State in a struct`, `a State in a local`, `a State in the body of a value`)

#### Scenario: Hidden by another package
- **WHEN** a component of another package of the module gives `ui.NotFound` a component with a `State`, and a shard's block calls it, or calls a component that calls it
- **THEN** the block stops with the same warning, naming the component the block calls (`TestHiddenStateInShards`: `a State another package hides`, `one another package hides, called`)

#### Scenario: A value the block makes
- **WHEN** a shard's block gives a component of another package a call of one with a `State`
- **THEN** the block stops with `declares state inside a shard`, naming no component (`TestHiddenStateInShards`: `a State seen in the block's value`)

#### Scenario: Component values without state
- **WHEN** a shard's block, or a component it calls, gives a component without a `State` or a `Ref` to `ui.NotFound`, to a component that renders its parameter or in a struct, also through another package
- **THEN** the block is built without a warning (`TestHiddenStateInShards`: `no State given to ui.NotFound`, `no State given on`, `no State given in the block`, `no State in a struct in the block`, `no State in another package`)

#### Scenario: The same calls outside a shard
- **WHEN** a page's block calls what stops a shard's block in the scenarios above
- **THEN** it is built without a warning (`TestHiddenStateInShards`, each case outside a shard)

#### Scenario: A stale package's component given on
- **WHEN** a shard's block calls a component that gives `ui.NotFound` a component of a package whose generated files are stale
- **THEN** generation fails with the error of the stale file, as outside a shard, and not with this warning (`TestHiddenStateOfStalePackage`)

#### Scenario: Why the block is refused
- **WHEN** a block the generator does not check holds a `State` in a component value, and the visitor counts to 5, closes its branch, opens it, counts to 7 and the shard answers; or, with rows keyed by their element's id, counts 5 in row a and 7 in row b, removes row a and the shard answers
- **THEN** the branch shows 5 where 7 was counted, and row b shows 7 until the shard's next answer and row a's 5 after it (`browser/test` `runtime.shardBlockState.test.mjs`: the cases `known: ...`)

#### Scenario: Known limit: a component the shard merely calls
- **WHEN** a shard's template calls, with none of its arguments, a component of the package whose block holds a `State`, called or in a component value, or calls such a component of another package
- **THEN** that block is built without a warning (`internal/templgen` `TestHiddenStateUnderShardUnseen`: `known limit: a State seen`, `known limit: a State hidden`, `known limit: of another package`)

#### Scenario: A helper given an argument
- **WHEN** the shard's template passes its argument on to a component of the package whose block calls a component with a `State`
- **THEN** that block stops with `declares state inside a shard` (`TestHiddenStateUnderShardUnseen`: `a helper given an argument`)

### Requirement: Disposal of a body
A render again SHALL stop every effect, listener and trigger of the markup it
replaces before it binds the new markup, and the `ui.After` timers of its
effects and of the triggers `visible`, `size` and `interval`, except that
the awaiting function, the streams and the timers of an `Effect` in a keyed
row that the browser renders one by one, bound anew and keeping its element,
SHALL go on (`browser-runtime`). A row rendered alone that is unchanged or moved SHALL
keep them. A handler's run and its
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
SHALL stop as a row with state and no key. The key MAY read the component's
parameters and its locals declared by a `{{ x := EXPR }}` at its top level
before that element, assigned nowhere else, whose EXPR reads only parameters,
constants and such locals; a key that reads another local SHALL stop the
block with `calls C, whose row's key reads X, a local the generator cannot
express by the component's parameters: write the key from the parameter`. A
block in a shard SHALL stop at every call of a component that declares state.

#### Scenario: Reversed component rows
- **WHEN** rows call `@counted(id)` whose `<li id>` declares `State` and the rows are reversed
- **THEN** each row keeps its count

#### Scenario: A key from the component's locals
- **WHEN** rows call `@localKeyRow(it, editing)`, which declares `{{ id := it.ID }}`, `{{ key := "row-" + id }}` and keys its `<li>` by `key`, with `State` inside, and the rows are reversed
- **THEN** the block builds and each row keeps its state (`internal/coherence/blocks` `TestSiblingSteps`, case `LocalKeyRows`)

#### Scenario: A key from a local read through another
- **WHEN** rows call `ChainKeyState(p)`, which declares `{{ id := p.ID }}` and `{{ k := "row-" + id }}` and keys its `<li>` by `k`
- **THEN** the block builds (`internal/templgen` `TestRowKeys`)

#### Scenario: A key from a local made from state
- **WHEN** rows call `StateKeyState(p)`, which declares `{{ seed := State(ctx, p.ID) }}` and `{{ k := seed.Get() }}` and keys its `<li>` by `k`
- **THEN** the block stops with `calls StateKeyState, whose row's key reads k, a local the generator cannot express by the component's parameters: write the key from the parameter` (`internal/templgen` `TestRowKeys`)

#### Scenario: A key from a local assigned twice
- **WHEN** rows call `TwiceKeyState(p)`, which declares `{{ k := p.ID }}`, assigns `{{ k = k + "!" }}` and keys its `<li>` by `k`
- **THEN** the block stops with the same message naming `k` (`internal/templgen` `TestRowKeys`)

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

### Requirement: A block calls the components of its package
A block SHALL call a component of any file of its package and build as if
the component were written in the block's own file: the component's markers
and blocks stay entries of its own file's table, its function is copied into
the table of the file that calls it, and the browser SHALL write the markup
the server writes. A component that calls a component of a third file SHALL
build the same way. A signal given to such a component as an argument SHALL
be read and written there by the browser as on the server.

#### Scenario: Plain values across three files
- **WHEN** a block calls `otherLabel(s)` and `otherPair(s, "b")`, which calls `thirdLabel` of a third file
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: Keyed rows with state and a handler
- **WHEN** a block's rows are `@otherRow(x)`, a component of another file with state of its own and a handler
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: A signal handed to a component
- **WHEN** a block passes its signal `name` to `otherSignal(name)` of another file, whose handler writes it and whose text reads it
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: As if in one file
- **WHEN** the components of `list.templ`, `rows.templ` and `label.templ` are written into one file instead
- **THEN** that file's table is the tables of `rows.templ` and `list.templ` joined, and its view is `list.templ`'s, references aside

#### Scenario: Names and Contacts
- **WHEN** the block `Names` of `list.templ` ranges `names` calling `row`, of `rows.templ`, which calls `label`, of `label.templ`
- **THEN** the golden output of the package equals the generator's, and a second generation is identical

### Requirement: A callee of another file that stops is named
A block that calls a component of another file whose body would stop a
block SHALL stop, and the warning SHALL read `calls X, whose body STOP (at
FILE:L:C)` with STOP the callee's own stop and the place that of the
construct in the callee's file. A stop reached through several components
SHALL name each in turn. A call of a component written in Go SHALL stop with
`calls X, a component written in Go`. A procedure given to a component
SHALL stop the block, as the translator takes a procedure only to call it.
A stopped block SHALL be rendered once by the server, with no block comment.

#### Scenario: A callee that writes a class
- **WHEN** a block calls `elsewhere` of `other.templ`, whose body writes `class={ "elsewhere" }`
- **THEN** the warning reads `calls elsewhere, whose body writes class={ ... } (at other.templ:4:5)`

#### Scenario: A callee that reads ctx
- **WHEN** a block calls `greet` of `rows.templ`, which reads `viewer(ctx)`
- **THEN** the warning names `greet`, its own stop and `rows.templ:17:7`

#### Scenario: A component written in Go
- **WHEN** a block calls `written()`, a Go function that returns a `templ.Component`
- **THEN** the warning reads `calls written, a component written in Go (at stops.templ:314:4)`

#### Scenario: A stopped block stays on the server
- **WHEN** a block calls a component of another file that reads `ctx`, or gives it a procedure
- **THEN** the server's page holds no block comment

### Requirement: Recursion across files stops
A block that calls a component that calls itself through components of any
files SHALL stop, naming each component of the cycle: `calls A, whose body
calls B, whose body calls A, which calls itself`. The place SHALL be the
call that closes the cycle.

#### Scenario: A cycle through two files
- **WHEN** a block calls `ping` of `rows.templ`, which calls `pong` of `list.templ`, which calls `ping`
- **THEN** the warning reads `calls ping, whose body calls pong, whose body calls ping, which calls itself (at list.templ:38:4)`

#### Scenario: Recursion in one file
- **WHEN** a block calls `rec`, which calls itself
- **THEN** the warning reads `calls rec, which calls itself`

### Requirement: The publicity check follows the components of every file
The check of "A block publishes only what it reads" SHALL count a field
selector in a component the block calls, and in a package function that
component calls, in any file of the package.

#### Scenario: A component of another file shows only the name
- **WHEN** a block ranges `people`, not state, and passes each to `personName`, of another file, which shows only `p.Name`
- **THEN** generation warns that the block reads `people`, whose field `Person.Email` the block does not show, and the page holds no email

#### Scenario: A component of another file shows every field
- **WHEN** the same block passes each person to `personCard`, which shows `p.Name` and `p.Email`
- **THEN** the block builds

### Requirement: Results do not depend on the order of the files
The generated output of a package SHALL not depend on the order in which its
files are read, and a warning SHALL name the same stop and place whichever
file a component is written in.

#### Scenario: A file renamed to sort last
- **WHEN** `list.templ` is renamed `zlist.templ`
- **THEN** the tables, the view and the warnings of every file are the same, the file's name aside

### Requirement: A block calls the components of other packages of its module
A block SHALL call `pkg.Component(args)`, a component of another package of
the block's module (the framework's own packages count when the module is the
framework's), without children, not generic, and build with the form the
component's package built: the component's markers and blocks stay entries of
its own package's table, its function is copied into the table of the file
that calls it, and the browser SHALL write the markup the server writes. The
file of a block that renders a component of another package SHALL register
the tables it uses by table entry, each with a fingerprint of its source. A
block SHALL NOT render a component that renders a block of its own; the
component's page view alone does.

#### Scenario: Plain values and state across packages
- **WHEN** a block calls `kit.Label(s)` and `kit.Counter(s)`, a component with state and a handler, of another package
- **THEN** the block builds and the browser's markup equals the server's

#### Scenario: Keyed rows of a component of another package
- **WHEN** a block's keyed rows are `@kit.Row(n)` and the page's file generated after `kit`
- **THEN** the block builds, the form of `Row` is copied into the page's table, and the file registers `kit`'s table as used with its fingerprint

#### Scenario: A component that is static
- **WHEN** a block calls `kit.Badge("new")`, which refers to no table
- **THEN** the block builds and uses no table of `kit`

### Requirement: A component of another package that stops keeps the block on the server
A component of another module (another `go.mod`, the framework's packages
outside the framework's own module, `templ.Raw`), one written in Go and a
generic one SHALL stop the block, warning `calls X, a component of another
module`, `calls X, a component written in Go` or `calls X, a generic
component`. A callee of another package whose own body stops SHALL stop the
block, and the warning SHALL name the callee, its stop and the place of the
stop from the module's root: `calls kit.Greet, whose body STOP (at
PATH/kit.templ:L:C)`.

#### Scenario: A callee that reads ctx
- **WHEN** a block calls `kit.Greet`, which reads `viewer(ctx)`
- **THEN** generation warns `calls kit.Greet, whose body has an expression the browser cannot run: ... (at internal/templgen/testdata/foreign/kit/kit.templ:30:7)` and the block is rendered once on the server

#### Scenario: A component written in Go
- **WHEN** a block calls `kit.GoBadge`, a component written in Go
- **THEN** generation warns `calls kit.GoBadge, a component written in Go (at page.templ:44:4)` and the block stays on the server

#### Scenario: A component of another module
- **WHEN** a block calls `templ.Raw`
- **THEN** generation warns `calls templ.Raw, a component of another module`

### Requirement: Handles passed to a component
A procedure, a stream or a resource named as an argument of a component of
the block's own package or of another package SHALL be passed as the
component's handle, a capture of the block, which the component calls in its
handlers and reads with `Get`, `Pending` or `Failed`; any other argument is
translated as an expression.

#### Scenario: A procedure given to a component of another package
- **WHEN** a block calls `kit.Fav(Rename, out)`, which calls the procedure in its handler
- **THEN** the block builds and the browser's markup equals the server's

### Requirement: The publicity check follows structs into other packages
A struct that a block hands to a component of another package SHALL count its
fields as read by the callee's own reads, by name (`PKGPATH.Type.Field`), the
types of one package's check not being those of another's. A field read by
no component or function the block reaches SHALL keep the block on the
server with the warning of "A block publishes only what it reads"; a function
of another package reads nothing.

#### Scenario: A callee that reads every field
- **WHEN** a block passes each `kit.Person` of its rows to `kit.Card`, which shows the name and the email
- **THEN** the block builds, and the browser's markup equals the server's

#### Scenario: A callee that shows one field
- **WHEN** a block shows `kit.PersonName(p)`, which shows the name only, for each person of a slice whose type has an `Email`
- **THEN** generation warns that the block reads `people`, whose field `Person.Email` it does not show, and the page holds no email and no block comment

### Requirement: A package outside the run is generated in memory
A run that does not generate the package of a component a block calls SHALL
generate that package in memory, as a run over both packages does, and
compare its files with those on disk; the result SHALL be what a run over
both gives. When a file on disk differs from what the package's templates
generate, the run SHALL fail the file with `calls NAME: FILE is not what its
template generates now: generate both packages in one run, as templstack
generate ./...`, because the program compiles the files on disk. A package
that does not generate SHALL stop the block with `calls X, whose package does
not generate: ERROR`.

The refusal of a file that differs SHALL be raised only where the block renders a
call of that package. Looking through the calls written in a block for a `State`
or an `Effect` in a component value SHALL raise none, so a block that stops before
it renders a component of that package SHALL only warn.

#### Scenario: Only the package of the page
- **WHEN** `templstack generate` runs over `page` alone, whose `kit` is generated on disk
- **THEN** the page's file and warnings equal those of a run over `kit` and `page`

#### Scenario: A package whose files are stale
- **WHEN** `kit_templ.go` on disk was generated before `kit.templ` changed and only the page's package is generated
- **THEN** the run fails with the refusal naming `kit_templ.go`

#### Scenario: The files of a package on disk
- **WHEN** `kit` is generated
- **THEN** `kit_templ.go` and `forms_templstack.go` equal the pinned files

#### Scenario: A block that stops before the stale package
- **WHEN** a block passes a component of a package with stale files to a shard's `Lazy`, so that it stops as a block that places a shard, and another block renders that component through `ui.NotFound`, as a call or a local
- **THEN** the first only warns that it places a shard, and the second fails with the refusal naming `kit_templ.go` (`internal/templgen` `TestForeignStaleValue`)

### Requirement: Forms fingerprints checked at start-up
Each generated package that is not a command SHALL register, in
`forms_templstack.go`, the fingerprint of the browser forms of its
components that build, by qualified name, through `RegisterForms`. A file
that copied the form of a component of another package SHALL register, with
`RegisterUses`, the fingerprint it copied, and the program SHALL panic at
start-up, when the component's fingerprint is another or none, with
`ui/gen: RegisterUses: the blocks and views of FILE were generated against
PKGPATH.Component as it was then, and PKGPATH.Component has changed or is not
generated: generate both packages in one run (templstack generate ./...)`,
FILE being the file of the caller. The fingerprint SHALL change with the
markup of a component the file copied, and SHALL NOT change with that of a
component no block or view copied, or with the body of a component that has no
form.

The file SHALL start with templ's header. A hand-written file of that name,
without the header, where the generator writes one SHALL be refused, not
overwritten; elsewhere it SHALL stay, and a generated or an empty one SHALL be
removed. An empty file, and one whose header line ends in CR LF, as a checkout
may leave it, SHALL count as generated: where the generator writes one it
SHALL be written over, not refused, and a stale one with CR LF SHALL be
removed. The file was named `templstack_forms_templ.go` before, a name templ's
own command deletes as the output of a missing template: a run SHALL remove a
file of the old name that starts with templ's header and has no template, in
every package it walks, and SHALL read neither it nor a generated
`forms_templstack.go` in its type checks, so one run moves an application to
the new name.

#### Scenario: A component whose markup changed
- **WHEN** `kit.Badge`'s markup changes and `kit` alone is generated again
- **THEN** the fingerprint of `kit.Badge` differs from the one `page`'s file registered, and the start-up check refuses it

#### Scenario: A component copied by a stopped block, or with no form
- **WHEN** the markup of `kit.PersonName`, copied by a stopped block, or the body of `kit.Greet`, which has no form, changes and `kit` alone is generated again
- **THEN** no fingerprint `page` registered is refused

#### Scenario: Everything generated again
- **WHEN** both packages are generated again in one run
- **THEN** every fingerprint passes

#### Scenario: The start-up check
- **WHEN** `RegisterUses` registers a form whose fingerprint differs from the one `RegisterForms` registered, or whose component registered none
- **THEN** it panics with `ui/gen: RegisterUses: ... generate both packages in one run (templstack generate ./...)`; a form as copied, and a change of another component, pass

#### Scenario: An application generated with the old name
- **WHEN** each package with forms holds `templstack_forms_templ.go` with templ's header, one of them naming code the program no longer has, a package without templates holds one too, another holds a hand-written file of that name, and `templstack generate` runs once
- **THEN** it succeeds, every generated old file is gone, `forms_templstack.go` stands in each package with forms, the hand-written file is unchanged, the tree builds, and a second run changes no byte (`cmd/templstack` `TestOldFormsFileRemoved`)

#### Scenario: A hand-written forms_templstack.go
- **WHEN** a package with forms holds a hand-written `forms_templstack.go`, another package without templates holds one, and a third holds a generated one
- **THEN** the run refuses the first at `forms_templstack.go:1:1: the generator writes forms_templstack.go here, ...`, keeps the second and removes the third, as it removes an empty one in a package without forms (`cmd/templstack` `TestFormsFileName`)

#### Scenario: A file checked out with CR LF, or left empty
- **WHEN** the generated files of a tree, `forms_templstack.go` of a package among them, have their line breaks turned into CR LF, or are emptied, and the tree is generated again
- **THEN** no file is refused as hand-written and each is written as before (`internal/templgen` `TestOwnFilesWithCRLFOrEmpty`)

### Requirement: Statements in a body
A `{{ }}` statement that is not one declaration in a block's body, or in a
page's view, SHALL be translated by `transpile.Statements` to a function of its
captures that returns the final values of the locals it writes, which the
builder assigns. A statement SHALL write only locals of the template: those
it declares and those declared before it at template level in the same
component, block or view; the locals it declares SHALL be the builder's,
scoped as Go scopes them, `let` when a statement assigns them after their
declaration, else `const`. A statement inside a loop's body or a branch SHALL
write the JavaScript block of that body, and a row's own variable MAY be
assigned in its body. A statement that writes no local, as `{{ _ = x }}`, SHALL
write nothing. The browser SHALL write the markup the server writes.

#### Scenario: Assignments across branches
- **WHEN** a block declares `n := len(s)` and `label`, assigns `label` in `if` and `else if` branches, then writes `n = n * 2`, `n++`, a `var tail string` with a `for` and an `if` inside `{{ }}`, a `switch` inside `{{ }}`, and a row's own `w = w + "!"`
- **THEN** the block builds and the browser's markup equals the server's for every input of the coherence suite (`Statements`)

#### Scenario: Statements that build
- **WHEN** the package `statements` is generated
- **THEN** `Counts`, `Across`, `Loops`, `Field`, `Inits` and `Counted` build, and only the blocks of `Stops` warn

#### Scenario: A statement with several values
- **WHEN** a block's `{{ }}` is `a, b := 1, 2`
- **THEN** generation warns `has a {{ }} statement the browser cannot run: a, b := 1, 2 assigns several values in one statement: write one assignment per statement`

#### Scenario: A statement that writes what a template may not
- **WHEN** a statement writes `p.Name`, a local the block does not own, a parameter, or calls `shown.Set(false)`
- **THEN** the warnings say `writes the field p.Name: a template writes only whole locals; declare a local with the new value`, `writes outer, which this template does not own: declare a local`, `writes parameter s: declare a local, as x := s, and write it` and `calls shown.Set for its effect: a template cannot run a call for its effect, since a render has none; compute a value with it, or call it in a handler or an effect`

#### Scenario: A field read in a statement
- **WHEN** a block assigns `name = p.Name` in a statement for each person of a slice whose type has only `Name`, and shows `name`
- **THEN** the block builds, and `Name` counts as read

### Requirement: Initializers of if and switch
The initial statement of an `if`, of an `else if` and of a `switch` SHALL be
translated as a statement of the body and written inside a JavaScript block
around the node's chain, so that its locals are scoped as Go scopes them: the
initializer of an `else if` opens one more scope, and a local shadows the
block's own of the same name only inside the chain.

#### Scenario: Scopes of a chain
- **WHEN** a block declares `x := "outer"`, writes `if x := n * 2; x > 10 {...} else if y := x + 1; y < 0 {...} else {...}`, shows `x` after the chain, and writes `switch k := n % 3; k`
- **THEN** the block builds, the `x` after the chain is the block's, and the browser's markup equals the server's (`Initializers`)

#### Scenario: An initializer with several values
- **WHEN** a block's `if` has the initializer `a, b := 1, 2`
- **THEN** generation warns `has an initializer the browser cannot run: a, b := 1, 2 assigns several values in one statement: write one assignment per statement`

### Requirement: Loops that are not a range over a slice
A `for range n`, `for i := range n`, `for cond { }` and the three-clause `for`
SHALL build; the initial statement of a three-clause `for` SHALL be written in a
JavaScript block around the loop and its post statement in the loop's header
after the body, and each iteration's handler SHALL capture its own
variables, as Go gives them. Such a loop SHALL never be a list of rows: when
what it reads changes, the whole block renders again, and its rows need no
key; a row a visitor can focus in a loop without one SHALL warn as a row of a
slice does. A `range` over a map,
a string, a channel or a function SHALL stop the block, with `has a for loop
the browser cannot run: ` and the translator's message, which says what to
write instead.

#### Scenario: Four loops
- **WHEN** a block loops `for range n`, `for i := range n`, `for i := 0; i < n; i++` with a handler that sets `picked` to `i`, and `for k > 0` with `{{ k-- }}`, for `n` of 0, 1, 3 and -2
- **THEN** the block builds, each handler captures its own `i`, and the browser's markup equals the server's (`Loops`)

#### Scenario: Not a list of rows
- **WHEN** the package `statements` is generated and its `Counted` is read
- **THEN** its loops write `for (let i2 = 0n; i2 < s2; i2++)`, the three-clause and the condition forms, with no row list, and a button with a handler in the three-clause loop warns `this loop's rows have no data-templstack-key or id: when the list changes, rows are matched by position, so typed text and focus may move to another item`

#### Scenario: A range over a map
- **WHEN** a block ranges over a `map[string]int`
- **THEN** generation warns `has a for loop the browser cannot run: range loop over map[string]int is not supported in a reactive expression: a map's order differs between runs; range a slice in the order wanted`

### Requirement: class with a list of items
`class={ items }` SHALL build when each item is a `string`, a `[]string`,
`templ.KV(name, on)` with a string name and a bool flag, or `templ.Classes`
of those, nested to any depth, with no spread. The browser SHALL write the
attribute as templ does, through `b.cls` over `[name, on]` pairs: always
`class="..."`, also when empty, the last flag of a name winning, each name
that is on written once at its first place, names escaped. The attribute name
SHALL be written `class` in lower case. Any other item SHALL stop the block
with its type and what to write instead, and `style={ ... }` SHALL stop it
with what to write instead.

#### Scenario: Items of every kind
- **WHEN** a block writes `class={ s }`, `class={ "btn", s, templ.KV("active", on.Get()), names, templ.KV(s, !on.Get()) }`, a nested `templ.Classes`, and an empty `class={ }`
- **THEN** the block builds and the browser's markup equals the server's for every `s` and every list (`Classes`)

#### Scenario: A named string type
- **WHEN** an item is `t` of the type `tone`, based on string
- **THEN** generation warns `writes class item t of type classes.tone: templ writes it as --templ-css-class-unknown-type; convert it, string(t)`

#### Scenario: A CSS class and a KeyValue that is no call
- **WHEN** an item is `templ.Class("x")`, or a variable of type `templ.KeyValue[string, bool]`
- **THEN** the warnings say `writes class item templ.Class("x") of type templ.CSSClass: use a class of the stylesheet` and `writes class item kv of type templ.KeyValue[string, bool]: write a string, a []string, templ.KV(string, bool) or templ.Classes of those, each in the list`

#### Scenario: A map
- **WHEN** an item is `map[string]bool{...}`, in the block or in a component of another file it calls
- **THEN** generation warns `writes class item map[string]bool{…} of type map[string]bool: write templ.KV(name, on) per class`, naming the callee's place for a callee

#### Scenario: The attribute written as Class
- **WHEN** a block writes `Class={ ... }`
- **THEN** generation warns `writes Class={ ... }: write the name class in lower case`

#### Scenario: style
- **WHEN** a block writes `style={ ... }`
- **THEN** generation warns `writes style={ ... }, which is removed: write { Style("STATIC", "property", value)... } (reactive or not), a constant style="…", or a class`

### Requirement: Keep in a block
A block SHALL build with `Keep` in its body; a page's view SHALL not (see
`page-views`). When a block renders again in the browser, a row (or element)
whose render did not change SHALL be left untouched, and one that changed
SHALL be morphed in place, the same element, taking the render's attributes:
those the render lacks SHALL be removed. An element marked
`{ Keep("class", "data-x")... }` SHALL keep each listed attribute with the
value, or the absence, it has on the page, the whole value: what the new
render adds to it is not shown. An element marked `{ Keep()... }` SHALL be
kept whole: it SHALL NOT be morphed, what a script added in it stays and the
render's changes to it are not shown. A row with a new key SHALL be a new
element; a row that leaves and returns, and an element of a branch that
leaves and returns, SHALL be new elements; the marks of a keyed row SHALL
follow it when rows reorder, while rows without a key keep them by position.
When the whole region renders again the listed attributes SHALL be kept and
the others of every row replaced. An element marked with `Keep` and no
`data-templstack-key` or `id`, or an empty one, SHALL NOT be kept: it follows
its render, and in development mode the console says so once. The
development check of the block's markup SHALL ignore the keep attribute.

#### Scenario: Keep in a block
- **WHEN** a block's element carries `{ Keep()... }`
- **THEN** the block builds (`Markers`)

#### Scenario: Another row changes
- **WHEN** a script marked a row and another row of the block changes
- **THEN** the marked row is the same element and every mark stays

#### Scenario: The row's own content changes
- **WHEN** a marked row of `Keep("class", "data-progress")` changes its text
- **THEN** the row is the same element with the new text, the listed attributes stay and the other attributes a script wrote are removed

#### Scenario: A class the render adds
- **WHEN** the render gives a row marked `Keep("class")` another class
- **THEN** the row keeps the page's whole class value

#### Scenario: A row Keep does not mark
- **WHEN** a script marked a row that carries no `Keep` and the row changes
- **THEN** the row has the render's attributes alone

#### Scenario: Rows reorder
- **WHEN** marked rows are reordered, also changed at once
- **THEN** each element, with its marks, follows its key, and a changed one is morphed in place

#### Scenario: A new key
- **WHEN** a row's key changes
- **THEN** its element is new and the marks are lost

#### Scenario: The whole region again
- **WHEN** the region renders again whole, as another list is shown and back
- **THEN** the keyed rows keep their elements and the listed attributes, the unlisted attributes of every row are replaced, and an unmarked row loses every attribute a script set

#### Scenario: Keep whole on a row
- **WHEN** every row of a block carries `Keep()` and a row's text and class change
- **THEN** the row stays as it is, what a script added in it stays, and no row follows its render

#### Scenario: Keep whole on a container
- **WHEN** a block's container carries `Keep()` and a state it shows changes
- **THEN** its content a script added stays, its own content does not change, and the rest of the block does

#### Scenario: Without a key or an id
- **WHEN** a row marked `Keep` has no `data-templstack-key` and no `id`
- **THEN** it follows its render like any row, and development mode reports once `templstack: block c.3: an element with data-templstack-keep has no data-templstack-key or id, or an empty one; it is not kept`

#### Scenario: Rows without a key
- **WHEN** rows without a key lose the first row's data
- **THEN** the first element stays with its marks and shows the next row's content

#### Scenario: A row removed and added again
- **WHEN** a row leaves the list and returns
- **THEN** its element is new and the marks are lost

#### Scenario: An if branch
- **WHEN** an element of a branch changes content while the branch stays, then the branch ends and returns
- **THEN** the element is morphed in place with its marks kept while it stays, and is a new one after it returns

#### Scenario: The development check
- **WHEN** blocks with `Keep` on rows, whole or listed, and in an if are checked against the server
- **THEN** no difference is reported, the render is parsed once, and a real difference beside the mark is still reported

#### Scenario: Coherence
- **WHEN** keyed rows with `Keep("class", "data-progress")` and a container with `Keep()` change their texts, reorder, lose and gain rows
- **THEN** after each step the browser's markup equals the server's, the mark's token included (the case `KeepRows`)

### Requirement: Children of a component call
A block or a page's view that calls a component of the module with children
SHALL build: the children SHALL be written with the caller's builder, as a
function handed to the callee as its last parameter when the callee's tree
writes `{ children... }`, so the children keep the caller's locals, captures
and markers and render where, and as often as, the callee writes them,
zero times included. A callee that never writes its children SHALL not have
them built, and what they read SHALL stop nothing and be published nowhere.
Children inside children, forwarded children, a call with children in a keyed
row and a component of another package SHALL build. A callee's `{ children...
}` SHALL be written as the call of that parameter.

#### Scenario: Children with state
- **WHEN** a block calls `@card(s) { {{ m := State(ctx, 2) }} <i>{ m.Get() } { s }</i> }`
- **THEN** the browser renders what the server renders, byte for byte, with the server's state identities

#### Scenario: Children rendered a number of times
- **WHEN** a component writes its children `n` times and is called with `n` of 0, 1, 2 and 3
- **THEN** the browser renders what the server renders for each

#### Scenario: Children forwarded
- **WHEN** a component forwards its children to a second component's
- **THEN** the browser renders what the server renders

#### Scenario: Children in rows
- **WHEN** a keyed row calls a component with children
- **THEN** the browser renders what the server renders

#### Scenario: Children of a callee that never writes them
- **WHEN** a block calls `@plain(s) { <p>never</p> }`, `plain` never writing `{ children... }`
- **THEN** no warning is made for the children, and what they read does not stop the block

#### Scenario: Children of another package
- **WHEN** a block calls `@kit.Panel(s) { ... }`, `Panel` of another package of the module writing its children
- **THEN** the browser renders what the server renders

### Requirement: Component values
A value of type `templ.Component` that is a call of a template of the module
made as a value, `templ.NopComponent`, or a parameter or a local of the
template that holds one of these, SHALL build as a function of the builder:
passed to a component, declared with `{{ v := icon(s) }}` and rendered with
`@v`. The arguments of a call made as a value SHALL be evaluated where the
value is made, as Go evaluates them, and its render SHALL happen where the
value is rendered, without children. A component value of another package
SHALL build too. Otherwise the block SHALL stop: a component value from
outside the block or the view (`passes c, a templ.Component from outside
the block or the view: make the component value inside it`), one written in
Go (`calls goIcon, a component written in Go`), and one rendered with children (`calls ic with
children`).

A call rendered with `@` whose callee is no declared function, of the page's
package or of another (a function variable, a conversion to a component type
such as `templ.ComponentFunc(f)`, a function in a struct's field), SHALL stop
the block or view as `passes a templ.Component`: the generator cannot see into
such a value. It SHALL NOT fail the generator.

#### Scenario: Made, passed, declared and rendered
- **WHEN** a block makes `{{ m := mark(s) }}`, passes it and `mark("lit")` to a component that renders its value twice, and renders `@m`, `@templ.NopComponent` and `@holder(kit.Badge(s), "kit")`
- **THEN** the browser renders what the server renders

#### Scenario: A value from outside
- **WHEN** a block renders `@c`, `c` a parameter of the template around it of type `templ.Component`
- **THEN** the block stops with `passes c, a templ.Component from outside the block or the view: make the component value inside it`

#### Scenario: A component written in Go
- **WHEN** a block passes `goIcon()`, a function that returns a `templ.Component`
- **THEN** the block stops with `calls goIcon, a component written in Go`

#### Scenario: A value with children
- **WHEN** a block renders `@ic { <b>c</b> }`, `ic` a component value
- **THEN** the block stops with `calls ic with children`

#### Scenario: Children written by hand
- **WHEN** a block writes `{{ kids := templ.GetChildren(ctx) }}` or `@templ.GetChildren(ctx)`
- **THEN** the block stops with `calls templ.GetChildren: write { children... } where the children go`

#### Scenario: The template's own children
- **WHEN** a block or a page writes `{ children... }` of the template around it
- **THEN** the block stops with `renders { children... }`

#### Scenario: A call of no declared function
- **WHEN** a block writes `@made()` or `@kit.Made()` of a function variable, `@wrap("x")`, `@kit.Wrap("x")` or `@templ.ComponentFunc(nil)`, or `@kit.Box.Make()` of a function in a field
- **THEN** each stops the block with `passes a templ.Component` and its place, `@kit.GoComp()` of a Go function stops with `calls kit.GoComp, a component written in Go`, and `@kit.Plain()` of a template builds (`internal/templgen` `TestBlockCallOfAValue`)

### Requirement: Element references and derived values
`Ref` SHALL be declared in a block or a page's view where the server declares
it, taking its identity from the one counter `State`, `Ref` and `Derived`
share, in call order, so a view counts them as the server does and a block
adopts the identities its end comment lists. `{ r.Attr()... }` SHALL be
written where it is spread, or passed on to a component that spreads it; a
second placement of one ref in a render SHALL throw, as the server's `Attr`
panics. `Derived(ctx, expr)` SHALL be declared with its expression's key
and captures. A `Derived` that reads no state SHALL stop the block (`declares a
derived value that reads no state: write {{ x := expr }}`) and generation
SHALL warn that it stays a constant.

#### Scenario: Refs in a block, a row and a component
- **WHEN** a block declares refs before and after state, places one declared outside it, forwards one to a component, acts on them from handlers, declares one in each keyed row and calls a component that declares one twice
- **THEN** the browser renders what the server renders, with the server's identities in `data-ts-ref`

#### Scenario: Derived values
- **WHEN** a block declares derived values outside and inside it, between states, and reads them in text, an attribute, a condition and children
- **THEN** the browser renders what the server renders, and a derived value the view rendered recomputes as the server's does

#### Scenario: A ref placed twice
- **WHEN** one ref's `Attr` is placed twice in one render
- **THEN** the render throws

#### Scenario: A derived value that reads no state
- **WHEN** a block declares `{{ d := Derived(ctx, 5) }}`
- **THEN** the block stops with `declares a derived value that reads no state: write {{ x := expr }}` and generation warns `this derived value reads no state, so it never changes; it stays a constant`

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

### Requirement: The stops that name their rewrite
A block SHALL stop at a type switch with `has a type switch: switch on a
value`, at a `fallthrough` with `has a fallthrough: list the values in one
case, or repeat the markup`, and at `{ v }` of a value whose type has a
`String` or `Error` method, which templ writes by calling it, with `writes {
v }, which templ writes with T.String: write { v.String() }, or format it in
the resource`; `{ v.String() }` of a type of the module SHALL build.

#### Scenario: A type switch
- **WHEN** a block holds `switch v := any(n.Get()).(type)`
- **THEN** the block stops with `has a type switch: switch on a value`

#### Scenario: Fallthrough
- **WHEN** a block's `case 1:` ends with `fallthrough`
- **THEN** the block stops with `has a fallthrough: list the values in one case, or repeat the markup`

#### Scenario: A value with a String method
- **WHEN** a block writes `{ lvl }`, `lvl` a `level` with a `String` method
- **THEN** the block stops with `writes { lvl }, which templ writes with blockstops.level.String: write { lvl.String() }, or format it in the resource`

#### Scenario: The call written
- **WHEN** a block writes `{ l.String() }`
- **THEN** the browser renders what the server renders for each level

### Requirement: Field bindings, the leave guard and the leave triggers in a block
A block SHALL build with `BindField(s, field, options...)` and `BindAt(s, key, field, options...)` spread on a control, in the forms the generator's rewrite chose (the field form, the content form of an element's own value, checked state, textarea or select, and `details`), with `Lazy` or `Debounce`, in keyed rows too, and with a field named by a local. It SHALL build with `ConfirmLeave(condition, message)` whose message the translator translates from constants, parameters and locals, and with `on.Leave` (with or without `on.BeforeFetch`), `on.Flash` and `on.Failure`. The browser SHALL render each as the server does: the same markup, payloads aside, and the same signal identities. A block with a `ConfirmLeave` whose message the translator cannot translate SHALL stop with `uses ConfirmLeave with a message the browser cannot compute (REASON): write the message from constants and parameters, or compute it in the resource`.

#### Scenario: Field bindings
- **WHEN** a block binds the controls of a struct state (text, number with `Debounce`, checkbox, `Lazy`, own value, textarea, select, content-editable, `details`, a field named by a local)
- **THEN** the browser's render of the block equals the server's markup, payloads aside, with the same identities (case `FieldBinds`)

#### Scenario: Fields of keyed rows
- **WHEN** a block binds the fields of rows keyed by an `int` and by a `string`, and a key no row has
- **THEN** the browser's render equals the server's (case `FieldBindRows`)

#### Scenario: The leave guard
- **WHEN** a block spreads `ConfirmLeave` with a condition over state, constant and computed messages, in keyed rows
- **THEN** the browser's render equals the server's (case `Guards`)

#### Scenario: The leave, flash and failure triggers
- **WHEN** a block spreads `on.Leave`, `on.Leave(..., on.BeforeFetch)`, `on.Flash` and `on.Failure`
- **THEN** the browser's render equals the server's (case `Triggers`)

#### Scenario: A message the browser cannot compute
- **WHEN** a block writes `ConfirmLeave(n.Get() > 30, fmt.Sprint("x"))`
- **THEN** generation warns that the structure is rendered once, with the stop `uses ConfirmLeave with a message the browser cannot compute (calling fmt.Sprint is not supported in a reactive expression): write the message from constants and parameters, or compute it in the resource`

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
`forms_templstack.go` of that package SHALL call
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

### Requirement: ui.Styles and ui.Scripts stop a block or a view
`ui.Styles` and `ui.Scripts` in a block, in a page's view or in a component they
call SHALL stop it, with `calls ui.Scripts, which belongs to the head of a
layout or of the framework's document` (`ui.Styles` likewise); any other
component of package `ui` the browser cannot render (such as `ui.Script`) SHALL
stop it with `calls ui.Script, a component of package ui the browser cannot
render`. The stop SHALL be of its own class in `-explain=all`: `uiHead` and
`uiComponent`, not `head`.

#### Scenario: ui.Scripts in a block
- **WHEN** a block calls `@ui.Scripts()`
- **THEN** the block stays on the server and generation warns that its body calls ui.Scripts, which belongs to the head of a layout or of the framework's document

### Requirement: A shard is a handle of a component's form
A component that reads a shard (`ui.NewShard0` to `ui.NewShard3`) declared as a
package variable of its own package, unexported or not, SHALL take it as a
hidden parameter of its browser form, as it takes a procedure or a resource,
and `Refresh` in a handler, `Pending()` and `Failed()` SHALL be read from it. A
shard passed to a component as an argument (`busy(results)`, a parameter of type
`ui.Shard1[...]`) SHALL be a handle the callee reads in turn. A block or a view
SHALL pass a shard of its own package by the name its declaration gives
(`var results = ui.NewShard1("pkg.results", Results)`, or `rows = ui.NewShard1(...)`
assigned once in a `func init`), not by its variable: the file's `init`, which
registers a view, may run before the `init` that assigns a shard whose component
refers to it. On the wire a shard SHALL be its name, and the browser SHALL reach
every instance of the shard on the page by it, the islands a view placed
included. A component of another package that reads
its own package's unexported shard SHALL be passed it by the registry its
package's forms file fills (`RegisterHandles`), which holds the shard's name for
the same reason. A block or a view that holds a shard whose declaration the generator
cannot read (one made by a function) SHALL stop with `holds the shard X, whose
declaration the generator cannot read: declare it in its package as var X =
ui.NewShardN("name", Component, options), or assign it so once in a func init`.

#### Scenario: Handles in a block
- **WHEN** a block reads `panelShard.Pending()` and `Failed()`, calls `panelShard.Refresh()` and `laterShard.Refresh()` in a handler, passes `panelShard` to `shardBusy` and calls `shardSpinner`, which reads it as a hidden handle
- **THEN** the block builds and its markup and signals equal the server's (`internal/coherence/blocks` `TestBlocksCoherence`, cases `ShardHandles`)

#### Scenario: A block inside a view
- **WHEN** the page `Blocked` has a block that reads `results.Failed()`
- **THEN** the page has a view with no stop (`internal/templgen` `TestShardHandles`)

#### Scenario: A shard made by a function
- **WHEN** a page reads `wrapped.Failed()`, `wrapped` being `makeShard()`
- **THEN** its view stops with the message above, at the place of the read (`internal/templgen` `TestShardHandles`)

### Requirement: Function values as component arguments
A block or a view SHALL accept, as the argument of a component's parameter of a
function type (`link func(page int) string`), a function of the module named by
itself, a function literal, or a function parameter of the component around the
call passed on (`transpile.FuncValue` translates it). The caller SHALL pass the
translated function applied to its captures, and the component's form SHALL call
its parameter as a local, in a loop too. A capture of a literal SHALL be a value
of the browser's own render (the page's values and state): a function value
SHALL never cross the wire, so one that a block would capture (a block of the
callee reading the parameter), a view's parameter or handle would carry, or a
marker's expression would hold SHALL stop the block or the view with `capturing
link of type func(page int) string is not supported in a reactive expression; a
function reaches the browser only where the browser renders the template
(docs/pageviews.md): elsewhere pass its result, as link(p), computed where the
server renders`. A call that stops this way in a component of another package
SHALL name it (`calls kit.Toggled, whose body has an expression the browser
cannot run: ...`).

#### Scenario: A function in a block and in a view
- **WHEN** a block passes `pageLink`, a literal over a local and a literal over the URL state to `Pager`, and a literal that `Framed` passes on to `Pager`, which calls it in a loop
- **THEN** the block builds, the browser's markup equals the server's with and without the URL state, and the view of the page that does the same has no stop (`internal/coherence/blocks` `TestBlocksCoherence`, cases `FuncArgs`; `internal/coherence/pages` `TestPagesCoherence`, pages `/funcargs` and `/funcargs?page=4`; `internal/templgen` `TestFuncArgs`)

#### Scenario: A function a block would capture
- **WHEN** a page calls `kit.Toggled(pageLink)`, whose block reads `link(1)` under a state
- **THEN** the page's view stops with the message above, naming `kit.Toggled` and the place in the callee (`internal/templgen` `TestFuncArgs`)

### Requirement: A component reads another package's exported handle
A component that reads an exported procedure, stream, form, resource or shard of
another package (`kit.Rename`, `kit.Feed`) SHALL take it as a hidden parameter
of its form, as a handle of its own package. Every caller, a block or a view of
any package, SHALL pass it by its variable through an import of that package of
the generated code's own (`templstackh0`, written only where the code names it;
a file that does not import the package imports it): an exported variable is
visible everywhere and set by its package's `init` before the caller's. The
package of the component SHALL list such a handle, by its qualified name, in the
registry its forms file fills (`RegisterHandles`), shards among them. A caller
behind a middleware that guards code of the callee's package SHALL stay refused
as for any handle.

#### Scenario: A view of another package, and of the component's own
- **WHEN** `Home` calls `page.Renamer` and `page.Watcher`, which read `kit.Rename` and `kit.Feed`, and `page.Local`, in a file of `page` that does not import `kit`, calls `Renamer`
- **THEN** the view of `Home` is registered with `templstackh0.Rename, templstackh0.Feed` and that of `Local` with `templstackh0.Rename`, each with an import of `kit` of the generated file's own, and every package's generated Go type-checks (`internal/templgen` `TestForeignHandles`)

#### Scenario: Rendered in the browser
- **WHEN** the case page `/foreignhandles` renders on the server and its view in the browser
- **THEN** each page region, with the state identities, equals the server's (`internal/coherence/pages` `TestPagesCoherence`, page `/foreignhandles`)

#### Scenario: A guarded callee
- **WHEN** a page of `public` calls `reader.Busy`, whose package is behind the middleware of `admin`
- **THEN** its view stops with `calls reader.Busy, whose expressions are behind the middleware of ...admin, which is not the code group of the page's view` (`internal/templgen` `TestForeignHandles`)

### Requirement: A struct of components written at a call builds
A component's parameter of a struct type that holds components among its fields
SHALL take a struct literal written at the call of a block or a view
(`@Modal(ModalOptions{Title: "t", Actions: Buttons(), Footer: templ.NopComponent})`),
every component field given, in any order, a component call or
`templ.NopComponent`, the value fields translated as the translator makes a
struct; a value field left out SHALL be filled with its zero (`transpile.ZeroValue`:
`0n`, `""`, `({X: 0n, Tags: []})` for a struct, a map refused). The callee SHALL
render a component field (`@o.Actions`), pass it or the whole struct on, and read
its value fields. Such a struct SHALL never cross the wire: it SHALL be rendered
only where it was built. A block or a view SHALL stop at a call that leaves a
component field out (`builds kit.ModalOptions without Actions, a component it
holds: give every component field at the call`), at a struct built in a variable
and passed (the translator's refusal of the composite literal with the field
`ModalOptions.Actions of type templ.Component`) and at a callee that compares a
part with `nil` (`calls kit.Checked, whose body has an expression the browser
cannot run: capturing o.Actions of type templ.Component is not supported in a
reactive expression; read a field of it, or pass a value, a signal, a form, a
procedure, a shard or an element reference`). A struct holding components passed
other than as a literal at the call, one with an embedded or unexported field,
and one with a value field of a type the browser cannot hold SHALL stop with
`passes opts, a struct holding components, which the browser builds only at the
call: write the struct literal in the call, as kit.ModalOptions{...}`, `passes a
T, a struct holding components with an embedded or unexported field: give the
component a struct of exported fields` and `builds T, whose field F has a type
the browser cannot hold: give the component a struct of values and components`.
A `templ.Component` in a field of any other struct SHALL stop as before.

#### Scenario: Options built at the calls
- **WHEN** a page and a block build `kit.ModalOptions` at their calls of `kit.Modal`, with component calls and `templ.NopComponent`, which `Modal` renders as `@o.Actions`, passes to `frame` and passes on whole to `footer`
- **THEN** the page's view and the block build, and the browser's markup equals the server's (`internal/templgen` `TestStructComponents`; `internal/coherence/blocks` `TestBlocksCoherence`, cases `StructComponents`; `internal/coherence/pages` `TestPagesCoherence`, page `/structs`)

#### Scenario: The stops
- **WHEN** a page leaves `Actions` out, builds the options in a variable, or calls `kit.Checked`, which compares `o.Actions` with `nil`
- **THEN** each page's view stops with its message above (`internal/templgen` `TestStructComponents`)

#### Scenario: The zero of a value type
- **WHEN** `ZeroValue` is asked for `int`, `string`, a struct of an `int` and a `[]string`, and a map
- **THEN** it returns `0n`, `""` and `({X: 0n, Tags: []})`, and refuses the map (`internal/transpile` `TestZeroValue`)

### Requirement: A file's URL in a block, a view or a component
A block, a page's view or a component's form SHALL write `SET.URL("name")`, in
an attribute or in text, as `$.file(ID)` (`The URL of a file of a set`) when the
set is a package variable of the package or of another and the name is a
constant. The generated file that writes the call SHALL register the pair from an
`init` of its own, `templstackui.RegisterFile("ID", assets.Static, "logo.png",
"PKGPATH/app.templ:18:23")`, once per identity, for each file its browser code
names: its expression table, its pages' views, and the forms of its components,
which other files and packages copy: a component of another package that writes
the call SHALL register it in its own file, and a page that calls it SHALL copy
its form with the same identity. A form that stops (one that reads `ctx`)
registers nothing, since no browser code names the file. A block or a view whose
name is not a constant SHALL stop with the translator's message and the rewrite;
a set that is not a package variable keeps the translator's refusal.

#### Scenario: A view and a block
- **WHEN** `Home`'s view names `assets.Static.URL("logo.png")` and `static.URL("app.css")` and calls `kit.Card`, whose form names `kit`'s `card.png`, and `Toggle`'s block names the first and `static.URL("doc.pdf")`
- **THEN** both build with `$.file(ID)`, `app_templ.go` registers the four files, `kit`'s file registers `kit`'s, and the generated Go type-checks (`internal/templgen` `TestFileURLs`)

#### Scenario: A name that is not constant
- **WHEN** a view names `assets.Static.URL(name)` and a block `static.URL(name)`, `name` a local, and a block calls `set.URL("logo.png")`, `set` a parameter, and a component that reads `ctx` names a file
- **THEN** the first two stop with the rewrite, the third with the translator's refusal, the fourth registers nothing (`internal/templgen` `TestFileURLs`)

#### Scenario: Rendered in the browser
- **WHEN** blocks name files of the package's set and of another, with names the address escapes (`a b.css`, `ü/x&y.svg`), and the page `/files` does the same in its view
- **THEN** the browser's markup equals the server's byte for byte, the addresses being those the server's `URL` gives (`internal/coherence/blocks` `TestFilesCoherence`; `internal/coherence/pages` `TestPagesCoherence`, page `/files`)

#### Scenario: The example
- **WHEN** `examples/files`'s page names `assets.Static.URL("...")`
- **THEN** its verdict is `SSR+CSR` (`cmd/templstack` `TestExamplesExplainAll`)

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

### Requirement: The blocks coherence suite covers the URL rule, styles and hostile text
The blocks coherence suite SHALL render, in the browser and on the server, the
cases `URLNames` and `StyleText` and the hostile cases, and each block's markup
SHALL equal the server's byte for byte and its signals those its markers name.
`URLNames` writes each text into attributes that hold a URL by each part of the rule
(the list of names after the `data-` or namespace prefix is cut, or a name that
holds `src`, `uri` or `url`, in any case; `cite`, `poster`, `xmlns:`) and into ones
that do not; `StyleText` writes it as the value of a property and of a custom
property. The texts SHALL include a safe scheme in upper and mixed case
(`HTTPS://Example.com/a?b=c`, `MailTo:a@b.c`), a colon after a slash (`a/b:c`), and,
one character of a style's value each, a function (`url(x)`), a second declaration
(`red;blue`), an escape, a star, a slash, a priority, a list and a quote, so that a
renderer that lets one through, that compares a scheme by case, or that lacks one
part of the URL rule SHALL fail. The hostile cases (`view/hostile`) SHALL write constant
text, comments, names, attribute values and Go constants that would end a JavaScript
string, a template literal, a comment or a script element, locals named as
JavaScript's reserved words, every spelling of a URL attribute, and row keys from
data (the separator and the prefixes of the browser's slots, an empty key, a key
twice, keys in the children of a call); the table of the cases SHALL be
JavaScript the browser parses. Every hostile case SHALL build (none is rendered once
by the server, which would compare nothing) and its generated files SHALL be
current, with no character outside a string escape in the table's text that would
end a line or a string of it.

#### Scenario: URL names and style values
- **WHEN** `URLNames` and `StyleText` are rendered for each text of the suite
- **THEN** the browser's markup and signals equal the server's (`internal/coherence/blocks` `TestBlocksCoherence`: cases `URLNames`, `StyleText`)

#### Scenario: Hostile cases
- **WHEN** the cases `Static`, `Constants`, `Contexts`, `Names`, `Keys` and `RowsInChildren` are rendered for each hostile text and key list
- **THEN** each block has one region whose browser markup equals the server's and whose signals match (`internal/coherence/blocks` `TestHostileCoherence`)

#### Scenario: The cases build and are current
- **WHEN** `view/hostile` is generated
- **THEN** it has no warning, every generated file equals the one on disk (`run templstack generate internal/coherence/blocks/view/hostile` otherwise), and the table holds no character outside a string escape that is below U+0020 (except a tab) or above U+007E (`internal/coherence/blocks` `TestHostileCasesBuildAndAreCurrent`)

### Requirement: A switch follows its tag and its cases
A `switch` SHALL be a block whenever its tag OR ANY of its `case` expressions
reads state: a `State`, a derived value, or a resource read the browser
follows. A tagless `switch`, a `switch` on a tag that reads no state with a
`case` that does, and a `switch` in the row of a list SHALL each be a block.
A tag the translator cannot compare as Go does, a state itself or a slice against `nil`,
SHALL stop the block with the translator's message, and an initializer, with
the tag it declares or the explicit tag `true`, SHALL open a block of its own
around the switch. The browser SHALL pick the first `case` that matches, in Go's order, and each
case SHALL keep the state it declares, which starts again when the case
returns.

#### Scenario: A tagless switch over state
- **WHEN** a template writes `switch { case v.Get().Phase == "listening": ... case v.Get().Phase == "matched": ... default: ... }` with `v` a derived value, or `switch { case Count.Get(ctx) > 0 && phase.Get() == "listening": ... }` over a followed read
- **THEN** the switch is a block that follows the state and the read (`internal/templgen` `TestGolden`, `testdata/golden/switchblocks`: `Tagless`, `Followed`; `internal/coherence/blocks` `TestSiblingSteps`, case `SwitchDerived`; `internal/coherence/pages` `TestPageSiblingSteps`, page `/switches`)

#### Scenario: A state in a later case only
- **WHEN** a tagless `switch` reads no state in its first `case limit < 0` and reads a state in its second, `case n.Get() > limit`
- **THEN** the switch is a block (`internal/templgen` `TestGolden`, `switchblocks`: `Some`)

#### Scenario: A plain tag with a state case
- **WHEN** a template writes `switch kind { case cur.Get(): ... case "b": ... }` with `kind` a parameter and `cur` a state
- **THEN** the switch is a block, and the browser shows the case of the new state after each change (`internal/templgen` `TestGolden`, `switchblocks`: `Kind`; `internal/coherence/blocks` `TestSiblingSteps`, case `SwitchKind`)

#### Scenario: A tag that reads state
- **WHEN** a template writes `switch v.Get().Phase { case "listening": ... case "matched", "done": ... default: ... }`
- **THEN** the switch is a block (`internal/templgen` `TestGolden`, `switchblocks`: `Tagged`)

#### Scenario: A switch in a row
- **WHEN** each row of a list that reads no state holds `switch { case picked.Get() == id: ... default: ... }`
- **THEN** the switch is a block of the row (`internal/templgen` `TestGolden`, `switchblocks`: `Rows`)

#### Scenario: The state of a case
- **WHEN** the first two cases of a tagless switch over `phase` each bind a state to an input, and `phase` moves from `listening` to `matched`, then to `done`, `idle` and back to `listening`
- **THEN** the markup the browser renders equals the server's after each step, the state of `matched` stays for `done` (one case list), and the state of a case that left starts again when it returns (`internal/coherence/blocks` `TestSiblingSteps`, case `SwitchState`; `internal/coherence/pages` `TestPageSiblingSteps`, page `/switches`)

#### Scenario: A struct tag
- **WHEN** a template writes `switch v.Get() { case first: ... }` with `v` a state that holds a struct and `first` a struct of the same type
- **THEN** the cases compare field by field, as Go's `==` does (`transpile.Equal`), and a state with equal fields in another struct selects the case (`internal/templgen` `TestGolden`, `switchblocks`: `Whole`; `internal/coherence/blocks` `TestSiblingSteps`, case `SwitchWhole`)

#### Scenario: A fallthrough
- **WHEN** a case of a `switch` that reads state ends with `fallthrough`
- **THEN** generation warns `reads state but is rendered once on the server` with the stop `has a fallthrough: list the values in one case, or repeat the markup`, and the switch renders once (`internal/templgen` `TestWarnings`, `switchblocks`)

#### Scenario: A tag of type any
- **WHEN** a template writes `switch x { case v.Get().Count: ... }` with `x` a parameter of type `any`
- **THEN** generation warns `reads state but is rendered once on the server` with the stop `has an expression the browser cannot run: capturing x of type any is not supported in a reactive expression`, and the switch renders once (`internal/templgen` `TestWarnings`, `switchblocks`)

#### Scenario: A tag that is a state, or a slice against nil
- **WHEN** a block's `switch` has a state itself as its tag (`switch a { case b: }`), a state declared in a block as its tag, or a slice read from state as its tag with `case nil`
- **THEN** generation warns `reads state but is rendered once on the server` with the stop `operator == on rx.Signal[int] is not supported in a reactive expression` for the first two and `nil is not supported in a reactive expression` for the third, each with the place of the tag, and the switch renders once (`internal/templgen` `TestSwitchForms`, pages `Nil`, `Signals`, `Local`)

#### Scenario: An initializer
- **WHEN** a `switch h := half(n.Get()); h` has cases `0` and `1, 2`, and a `switch h := half(n.Get()); true` has the cases `h < 0, h > 10`
- **THEN** both are blocks: the initializer opens a block of its own around the switch, in which the variable is declared before the tag is read (`internal/templgen` `TestSwitchForms`, pages `Tagged`, `Explicit`)

### Requirement: Value helpers in a declaration
A `{{ x := F(...) }}` of a block or a view whose `F` is `If`, `Format`,
`Append`, `With`, `Without`, `ParseInt` or `ParseDecimal` of package `rx`
SHALL declare a plain value, as any expression's: these compute a value from
their arguments, which the browser computes as the server does, and declare
no state. Over state it SHALL declare the value of the first render, as
`{{ x := s.Get() }}` does. It SHALL do so in a component of the page's package
and of another package alike, and it SHALL NOT stop the view with
`declares F`.

#### Scenario: Declared with a helper
- **WHEN** a component called by a page declares `{{ verb := If(edit, "Atualizar", "Criar") }}`, `{{ count := Format(n) }}`, `{{ items := Append([]int{1}, n) }}` and `{{ parsed := ParseInt("12") }}`, another package's component declares one with `If`, and a page declares `{{ label := If(open.Get(), "open", "closed") }}` over state
- **THEN** the views build and their golden shows each as a plain value (`internal/templgen` `TestValueHelpers`)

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

### Requirement: A range that assigns earlier variables stops a block
A range loop that assigns variables declared before it, `for i, x = range xs`
or `for i = range n`, with a key or a value other than `_`, SHALL stop the
block or view, with `has a for loop the browser cannot run: its range assigns
variables declared before the loop, with =: declare the loop's own, with :=`:
the browser's loop declares its own variables, so the earlier ones would keep
their first values. A range that declares its variables, and one that assigns
only blanks, SHALL build.

#### Scenario: Assigning ranges and declaring ranges
- **WHEN** a block writes `for i, x = range xs`, `for _, x = range xs`, `for i = range xs` or `for i = range 3` with `i` and `x` declared before, then `for i, x := range xs` and `for _, _ = range xs`
- **THEN** the first four stop the block with that message and the last two build without a warning (`internal/templgen` `TestBlockRangeAssigns`)

### Requirement: templ.KV with the results of one call stops a block
A class item `templ.KV(f())` of a block or view, whose two arguments one call
supplies, SHALL stop it with the stop of a class item it does not take, and the
generator SHALL NOT fail. A marker, `State` or `LiveState` so called is an
error of generation (capability `templ-integration`, "A marker's arguments are
written in its call").

#### Scenario: templ.KV fed by one call
- **WHEN** a block writes `class={ templ.KV(pair()) }`
- **THEN** the block stops with `writes class item templ.KV(pair()) of type templ.KeyValue[string, bool]` (`internal/templgen` `TestBlockResultsAsArguments`)

### Requirement: A block takes a binding's option only from rx.Lazy and rx.Debounce
In a block or view, the option of `Bind`, `BindAt` or `BindField` SHALL be
written for the browser only when it is `rx.Lazy` itself or a call of
`rx.Debounce` with a constant, under any name `rx` is imported by, in
parentheses or not. Any other expression SHALL stop it with `uses a binding
option the browser cannot write`, of the class `marker`: a function or a
variable that returns or holds an option, also one named `Lazy`, a slice
`opts...`, and `rx.Debounce` of a value that is no constant. The generator
reads the expression, not the value, which the server takes at render. Options
that the server refuses at every render are errors of generation before that
(capability `templ-integration`, "Binding options").

#### Scenario: Options that build
- **WHEN** a block writes `Bind(s)`, `Bind(s, rx.Lazy)`, `Bind(s, rx.Debounce(300*time.Millisecond))` or `BindField(f, "Name", rx.Debounce(time.Second))`
- **THEN** it builds, the options of its bindings being `""`, `lazy`, `debounce:300` and `debounce:1000` (`internal/templgen` `TestBlockBindOptions`)

#### Scenario: Forms of rx.Lazy and rx.Debounce
- **WHEN** a block writes them through a renamed or a dot import of `rx`, in parentheses, or with a constant of its package, of another package, or a typed constant expression
- **THEN** it builds with the same text (`internal/templgen` `TestBlockBindOptionForms`)

#### Scenario: Options that stop
- **WHEN** a block writes `Bind(s, pick(5))`, `Bind(s, Lazy)` with `var Lazy = rx.Debounce(...)`, `BindField(f, "Name", pick(5))`, `Bind(s, kit.Lazy)` or `Bind(s, kit.Wait(300*time.Millisecond))`
- **THEN** each stops the block with `uses a binding option the browser cannot write` and its place (`internal/templgen` `TestBlockBindOptions`, `TestBlockBindOptionForms`)

### Requirement: A declared shadow root stops a block or view
An element `template`, in any case, that has the attribute `shadowrootmode`, in
any case, or may have it, SHALL stop the block or view that holds it, with a
stop of the class `shadowRoot`: a browser attaches a declared shadow root only
while it parses a document, and what a block renders is not parsed so. It may
have the attribute through a conditional or an expression attribute, and
through a spread of `Attr`, `Attrs` or a `templ.Attributes` literal that names
it, of a `Join` of such, or of a parameter or a local, whose names are unknown
there. So SHALL constant HTML of `templ.Raw`, also a constant part of a
concatenation, that holds the tag of such a `template`, its attributes read as
an HTML tokenizer reads them. Any other `<template>` SHALL build. HTML that
`templ.Raw` computes is not seen: the browser leaves its `template` inert.

#### Scenario: A template that has or may have it
- **WHEN** a block or a page's view holds `<template shadowrootmode="open">`, also without a value or in upper case, with `shadowrootmode` as a bool, expression or conditional attribute, or spreading it through `Attr`, `Attrs`, a literal, a parameter or a `Join` of one
- **THEN** it stops with `writes a <template> that has, or through a spread may have, shadowrootmode`, of the class `shadowRoot` (`internal/templgen` `TestDeclaredShadowRootStops`)

#### Scenario: Any other template
- **WHEN** a block or a view holds a plain `<template>`, one with other attributes or `shadowroot="open"`, or one spreading other names or a handler
- **THEN** it builds (`TestDeclaredShadowRootStops`)

#### Scenario: Constant raw HTML
- **WHEN** a block or a view renders `templ.Raw` of a constant that holds `<template shadowrootmode=open>`, also in upper case, unfinished, the second template or joined to a value
- **THEN** it stops with the class `shadowRoot`, while a constant with the word in another element, in an attribute's value or in a longer name builds (`TestDeclaredShadowRootStops`)

### Requirement: A computed attribute name stops a block
An attribute whose name an expression computes, `{ name }="x"`, `{ name }`,
`{ name }={ v }` or `{ name }?={ on }`, SHALL stop the block or view, with
`computes an attribute name`: the browser would write the name as it stands in
the template, braces included.

#### Scenario: Computed names in a block
- **WHEN** a block over state holds an element with one of the four forms
- **THEN** the block stops with `computes an attribute name` and its place (`internal/templgen` `TestBlockComputedAttributeNames`)

### Requirement: A constant row key is read as the document reads it
The character references of a row's constant key, of `data-templstack-key` or
`id`, SHALL be decoded in the key the block gives the row, as the browser reads
the attribute: `id="a&amp;b"` is the key `a&b`. A key written raw would differ
from its element's, and the block would not take the server's rows over.

#### Scenario: A key with a reference
- **WHEN** a row of a block has `id="a&amp;b"`, `data-templstack-key="a&#38;b"`, `data-templstack-key="a&copy=b"` or a plain key
- **THEN** the block names the row `a&b`, `a&b`, `a&copy=b` and the plain key (`internal/templgen` `TestBlockConstantRowKeyDecoded`)
