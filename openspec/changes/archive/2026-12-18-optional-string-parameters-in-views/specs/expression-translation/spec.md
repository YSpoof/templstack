## ADDED Requirements

### Requirement: Optional strings
A `*string` (a page's optional parameter) SHALL be held by translated code as
`null` or its string. The translator SHALL describe a capture of it as `?t`,
compare it with `nil` on either side (`==` and `!=`), translate `nil` given
where a `*string` is expected, in an assignment, an argument, a result or a
zero value (`var q *string`), as `null`, translate `*p` as a dereference that
panics for `null` with `runtime error: invalid memory address or nil pointer
dereference` as Go does, and let a function take, return and pass one on. It
SHALL refuse: comparing two optional strings (`comparing two optional strings
is not supported in a reactive expression: Go compares the pointers; compare
each with nil, then their values`), assigning through one (`assigning to *lang
is not supported in a reactive expression`), `*p` of any other pointer
(`pointer dereference is not supported in a reactive expression`), `&s` (`taking
the address of a value is not supported in a reactive expression: pointers do
not travel; pass the value`), a `*string` as a struct field, a slice element
(`len of []*string is not supported in a reactive expression`) or a signal's
value, and a struct literal that holds one.

#### Scenario: Programs run
- **WHEN** functions give a value after a nil check or a default, compare with nil on both sides, dereference without a check, pass the value and `nil` on, hold it in variables whose zero value is nil, and return one, each with nil, `""`, `en` and `pt-BR é😀`
- **THEN** Go and Node give the same result, or the same panic for nil (`internal/transpile` `TestOptionalRun`)

#### Scenario: The descriptor
- **WHEN** a `*string` capture, nil or not, is described
- **THEN** its descriptor is `?t` (`rx/ref` `TestCaptureTypeOptionalString`)

#### Scenario: Refused uses
- **WHEN** an expression compares two optional strings with `==` or `!=`, writes `*lang = "x"`, dereferences a `*int`, takes `len` of `[]*string`, builds a struct that holds a `*string`, writes `rx.Signal[*string]{}` or takes `&s`
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`, `testdata/rejected/optional.go`)

### Requirement: Typed links of an optional string
The link function the route generator writes for a page whose last parameter
is an optional `*string` SHALL write it with `templstackOptionalString`, not
generic, nothing for nil and `/` and the escaped string otherwise, so that the
browser translates it. A call of it with a `*string` the view was given, or
with `nil`, SHALL give the URL, or the panic for a value the page refuses
(empty, `.`, `..`, a slash, a backslash, a NUL byte, a URL a more specific
route serves), of the Go function; `&x` SHALL be refused as any address.

#### Scenario: The generated helper
- **WHEN** a tree has `templ Docs(lang *string)`
- **THEN** its link is `Docs(lang *string)`, written `"/docs"+templstackOptionalString("Docs", "lang", lang)` (`internal/routes` `TestGolden`: the `links_templstack.go` goldens)

#### Scenario: The link runs
- **WHEN** `LinkDocs` is called with nil, `en`, `a b?#%é😀`, empty, `.`, `..`, `a/b`, `a\b`, a NUL byte, `intro` beside a route `/docs/intro`, and `...`
- **THEN** Go and Node give the same URL or the same panic (`internal/transpile` `TestLinksRun`, program `LinkDocs`; `TestLinkCopiesCurrent`)

## MODIFIED Requirements

### Requirement: Typed links in an expression
The link functions of a route tree's links file (`links_templstack.go`, with its
generated header) SHALL be translated as functions of another package when each
parameter has the type `string`, `int`, a rest of `string` or an optional
`*string`: `links.UsersUserLikes(user)`, `links.PostsPost(p.ID)`,
`links.Files(parts...)`, `links.Docs(lang)`, a link beside a more specific
route, at the root (where `_templstack` is refused) and in a slash tree, the
helpers they call included. Go and JavaScript SHALL give the same URL, escaped as
a path segment, or the same panic message for the values the page refuses. A link
with a parameter of a type of the application, generic or named, or an optional
one of such a type, SHALL be refused at the call, `calling links.ColorsColor, whose
parameter hex has a type of the application, is not supported in a reactive
expression: the link writes it with MarshalText and checks it with
UnmarshalText, which run on the server only; to link to the page from the
browser, give its parameter the type string or int`; a link with an optional
parameter of another type than `*string` SHALL be refused as any pointer
parameter (`parameter P of links.F of type *int is not supported in a reactive
expression`), and `links.Docs(&x)` as any address.

#### Scenario: Links run
- **WHEN** links of a string, an int and a rest parameter, beside `/files/new`, at the root and in a slash tree, are called with plain values, values to escape (`a b?#%é😀`), empty, `.`, `..`, with a slash, a backslash and a NUL, and `_templstack`
- **THEN** Go and Node give the same URL or the same panic (`internal/transpile` `TestLinksRun`)

#### Scenario: The programs copy the goldens
- **WHEN** the functions of `testdata/run/links.go` are compared with the links files of `internal/routes`' goldens
- **THEN** each is a copy, doc comment included (`internal/transpile` `TestLinkCopiesCurrent`)

#### Scenario: A link of a type of the application
- **WHEN** an expression calls a link taking a type parameter constrained to `encoding.TextMarshaler`, a named type, and an optional one
- **THEN** each is rejected with `calling NAME, whose parameter P has a type of the application` and the message above (`internal/transpile` `TestRejected`, `testdata/rejected/links_templstack.go`)

#### Scenario: An optional link
- **WHEN** the page `links.Home` calls `links.Docs(nil)` and `links.Docs(&portuguese)`
- **THEN** `-explain=all` lists `taking the address of a value is not supported in a reactive expression: pointers do not travel; pass the value` at the second call only (`cmd/templstack` `TestExamplesExplainAll`)
