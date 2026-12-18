## MODIFIED Requirements

### Requirement: An optional string parameter in a view
The last parameter of a page of type `*string` (nil when the address leaves its
segment out) SHALL travel to the view as `null` or its string. In the view,
`p == nil`, `p != nil`, `*p` and passing `p` or `nil` to a component or a
function that takes a `*string` SHALL run as on the server, a link among them
(`links.Docs(p)`, `links.Docs(nil)`), in the page and in its blocks; `*p` of nil
SHALL panic as Go does, so the navigation goes to the server. A page whose
parameter is a typed one (`UnmarshalText`), also optional, an optional `*int` or
any other type SHALL keep its place on the server with a stop that says what a
view takes. For a navigation, the browser SHALL read the parameter from the
address on both patterns of the route: `null` for the one without its segment,
the string, escaped as the server reads it, for the one with it; a value the
server refuses SHALL leave the navigation to the server, and only the last
parameter MAY be left out.

#### Scenario: The parameter types
- **WHEN** the page check judges a page without parameters and pages that take `float64`, a named string type `Slug`, `*int`, `*string` and `*Code` whose pointer has `UnmarshalText`
- **THEN** only the plain page and the one that takes `*string` have a view; the others stop with `parameter x has type float64; a view takes string, int, []string or *string`, `parameter s has type Slug; a view takes string, int, []string or *string`, `parameter n is optional (*int): a view's optional parameter has type *string` and `parameter c has type *Code, whose UnmarshalText runs only on the server` (`internal/templgen` `TestPageParamTypes`)

#### Scenario: The view of a page with an optional parameter
- **WHEN** a page branches on `lang == nil`, shows `*lang`, and passes `lang` and `nil` to a component that shows it when it is not nil
- **THEN** it has a view whose source and reads are pinned, and its generated Go differs from the server-only build only by the view's lines (`internal/templgen` `TestPageViewSources`, `testdata/pageviews/views.js.golden`; `TestPageViewsChangeOnlyTheirLines`, `views.diff.golden`)

#### Scenario: Both patterns of the route
- **WHEN** the browser reads `/docs` and `/docs/en` for the pattern `/docs` and `/docs/{}`, `/docs/caf%C3%A9%20%3F%23` and `/docs/pt-BR/`, and `/{}/x` and `/{}/x/{}` for a page of a string and an optional one
- **THEN** the values are `[null]`, `["en"]`, `["café ?#"]`, `["pt-BR"]`, `["a", null]` and `["a", "b"]` (`browser` `navigateView.params.test.mjs`: `an optional string, last, is read from the route's two patterns: absent null, present read as a string`)

#### Scenario: What the browser refuses
- **WHEN** the address holds `a%2Fb`, `%2E`, `%2E%2E`, `a%5Cb`, `a%00b` or `%FF` for the optional segment, or the pattern `/docs` has no optional last parameter, or the optional one is not last, or two are optional
- **THEN** the browser reads nothing and the server decides (`browser` `navigateView.params.test.mjs`: `an optional string, last, is read from the route's two patterns: absent null, present read as a string`)

#### Scenario: Server and view agree
- **WHEN** the case page `Optional` renders at `/optional`, `/optional/en`, `/optional/a%3Cb%3E%26%22'%3F%23%25%2B%20`, `/optional/caf%C3%A9%F0%9F%98%80`, `/optional/javascript:alert(1)` and `/optional/...`
- **THEN** the view writes the server's markup, identities and reads (`internal/coherence/pages` `TestPagesCoherence`)

#### Scenario: A nil dereference falls back to the server
- **WHEN** a view dereferences its nil optional string (`$.deref(null)`) while a navigation renders it, and again when the server's answer for the address is a 500
- **THEN** `$.deref` panics with `runtime error: invalid memory address or nil pointer dereference` and gives a string as it is; the browser makes one server navigation of the same address, the route is marked (a later navigation is a `GET` with no data request), the page shows the server's answer, and for the 500 it loads the address as a document (`browser` `navigate.viewDeref.test.mjs`: all three tests)

#### Scenario: A handler and a function value that capture it
- **WHEN** a page whose parameter `lang` is a `*string` has a handler `func() { shown.Set(*lang) }` and passes a component a function value that reads `lang == nil` and `*lang`
- **THEN** each page has a view; the handler is written with the capture type `?t` and `$.deref(lang)`, and the function value is the page's capture `c0` applied to the function (`internal/templgen` `TestOptionalStringCaptures`, pages `Greet` and `Links`; `TestOptionalStringFixtureTypeChecks`)

#### Scenario: Nil to a keyed row
- **WHEN** a block's rows call a keyed component `row(name, nil)` whose second parameter is a `*string`
- **THEN** the page has a view, and the row and the function that gives its key both take `null` for the `nil` (`internal/templgen` `TestOptionalStringCaptures`, page `Rows`)

### Requirement: The unread-fields warning counts what the page renders
The warning that a view lists the read of a resource whose fields the page
never reads SHALL count the reads of what the page renders, not of what its
file reads: a field read only by a component marked `//templstack:server`, by a
component the page does not render, or by a Go function such a component calls
SHALL be named as read nowhere. A field a method the page calls reads, or a
component of another file the page renders reads, SHALL count as read. A
struct the page or a component it renders passes to a component counts the
fields that component reads, through the components it renders, when the
generator can read it (of the page's package or of another package of the
module); passed to anything else (a Go function, a component value, a component
of another module, a component marked `//templstack:server`, a shard
placement) it counts every field; a call of `rx`, `on` or `templ` counts
nothing. A field no one reads SHALL still be named. The
reads of a component a view lists count that component's function the same
way. The texts SHALL say `read nowhere by the page`, and `by that component` for
a component's.

#### Scenario: Five pages of one file set
- **WHEN** `GoFunc`, `Marked`, `Method`, `Shown` and `Whole` of `testdata/viewfields` list the reads of `rc`, `ra`, `rb`, `person` and `rd`
- **THEN** the warnings name `field C.Email` (read only by a Go function of a component the page does not render), `field A.Email` (by a marked component), `field B.Email` (a method reads `Name`), `fields Person.Email, Person.Secret`, and `field D.Email` (a component of another file reads `Name`), each as `the resource R is read by the view of page P, so its whole result reaches the browser on a navigation: ... read nowhere by the page; return a view type that holds only what the page shows` (`internal/templgen` `TestViewReadsCountThePageOnly`)

#### Scenario: Structs passed to components
- **WHEN** `Locals` passes the followed `local` whole to `label`, a component of its package that shows `Label`, and `Top` renders `topCard`, which passes the read of `top`, a `Card`, to `kit.ItemCard` (shows `Title`, and `Kind` through `Badge`)
- **THEN** the warnings name `field Local.Note` as read nowhere by the page, and `fields Card.ID, Card.Extra` as read nowhere by that component, and name no field of `Card` that `kit.ItemCard` or `kit.Badge` reads (`internal/templgen` `TestPassedReadsCountTheCallee`, pages `Locals`, `Top`)

#### Scenario: A struct handed whole to a callee the generator cannot read
- **WHEN** a page hands a resource's result to a Go function of another package, to a component value and to a component of a package that does not generate, and a control page reads its title and hands it to nobody
- **THEN** the first three warn of no unread field, and the control warns `field Control.Body is read nowhere in this file` (`internal/templgen` `TestPassedWholeToUnreadableCallees`)

#### Scenario: A struct handed whole to a component of another module
- **WHEN** a page hands `widgets.Item` whole to `widgets.Card`, a component written in Go of another module, and another page reads only the title of its own `Local`
- **THEN** the first page warns of no field and the second warns `field Local.Body is read nowhere in this file` (`internal/templgen` `TestPassedWholeToAnotherModule`)
