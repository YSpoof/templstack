## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: The page check
The generator SHALL give a page a view only when the page has a page
region, parameters of type `string`, `int`, `[]string` or, last, `*string`, no
`//templstack:server`, and a body that follows the rules of a block plus
page-level state, blocks of its own and reads of resources, procedures and
forms, and, at page level outside every block, calls of `ui.Head`, `Query`,
`QueryFlag`, `LocalStorage`, `SessionStorage` and `Snapshot`, and shards
placed with `Component`, `Defer` or `Lazy`; otherwise it SHALL name the
first construct that stops it.

#### Scenario: A qualifying page
- **WHEN** a page with a layout reads a resource of its package in a `for` and declares `State`
- **THEN** the page has a view

#### Scenario: Live state counts as state
- **WHEN** a qualifying page declares `LiveState` instead of `State`
- **THEN** the page still has a view

#### Scenario: A resource of another package
- **WHEN** a page reads `shared.Items.Get(ctx)`, a resource of another package
- **THEN** the page has a view, as with an alias of it in its own package

#### Scenario: Each stop has its text
- **WHEN** a page has no layout, takes a `*int`, reads a package variable, writes a checkbox of a `bool` field without a value, or multiplies floating-point values
- **THEN** its verdict is `SSR:` with that construct's text and place

#### Scenario: A defect of the builder
- **WHEN** the view builder panics on a page
- **THEN** that page stops with `the view builder failed here (a defect: please report)` and generation goes on

#### Scenario: Decisions in a template
- **WHEN** a page or a block calls `ui.Fail`, `ui.Redirect` or `ui.Moved`
- **THEN** the stop says `calls ui.Fail: decide in the resource, with cx.Fail(status) or cx.Redirect(to), and read it; ui.NotFound(c) may stay in a template; or mark the page //templstack:server`, naming the function
