## ADDED Requirements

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
literal, a local or a parameter of the template) SHALL be attribute text, made
where Go makes the value and written where it is spread, passed on to a
component or declared. A block SHALL stop at a map or attributes from outside
the block or the view (`uses m, attributes from outside the block or the
view: a map does not travel; write the templ.Attributes literal inside it`), a
key that is not a constant (`spreads templ.Attributes with the key k: write
each key as a constant attribute name`), a key in the event, style, `srcset`,
`srcdoc` or animation context (`spreads templ.Attributes with the key
"onclick", an attribute in the event context: use a handler of package on`),
a value of another type (`spreads templ.Attributes with the key "data-l" of
type level, which templ skips or the browser cannot write: give it a string,
an int, a float64, a bool, a templ.SafeURL or templ.KV(string, bool)`) and
any other spread (`spreads templ.Attributes`, as `Join`).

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
- **WHEN** a block spreads `Join(templ.Attributes{"a": "b"})`
- **THEN** the block stops with `spreads templ.Attributes`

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
written (`calls kit.Boxed[int], whose body reads ...`).

#### Scenario: Calls that build
- **WHEN** a block calls `@tag("a", 1)`, `@tag[string]("b", "x")`, `@kit.Tag("c", 1)`, `@kit.Tag[string]("d", "x")` and a component that passes its value on
- **THEN** the block is built, with no warning, and its browser render equals the server's for `Generics`

#### Scenario: A body that reads the value
- **WHEN** a block calls `@boxed(1)`, `@boxed[int](1)`, `@kit.Boxed(1)` or `@kit.Boxed[int](1)`, whose body writes `fmt.Sprint(v)`
- **THEN** each call stops with the type parameter's text and the place of the body, the calls of another package naming `kit.Boxed` or `kit.Boxed[int]`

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
