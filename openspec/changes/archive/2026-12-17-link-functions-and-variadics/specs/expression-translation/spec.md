# Spec Delta

## ADDED Requirements

### Requirement: Variadic functions and methods
A called function or method of the module SHALL be translated when it ends with
a variadic parameter of a value type, `func joined(prefix string, parts
...string) string`, and has one result as any called function has. The body
SHALL see the values as one slice of that type (`len(parts)`, `parts[i]`,
`range parts`, `joined(prefix, parts...)`); a call SHALL give none, one or many
values, or a slice with `...`, which the body receives as it is; no values SHALL
give a nil slice, which behaves as an empty one. A method SHALL be called as
`b.Tag("a", "b")`, as a method expression (`Bag.Tag(b, "c")`) and with a slice,
and a function of structs SHALL take the values. Go and JavaScript SHALL give the
same result and the same panic for an index out of range, nil included. The
refusals SHALL be: `in function grown: append to xs, which holds a slice from
elsewhere`, since the parameter's array may be the caller's; `parameter ps of
pointers of type []*int`, a variadic parameter of a type that does not travel as
any parameter; `variadic function literal`; and `calling variadic function add is
not supported` for a variadic shared function, called or passed as a handler.

#### Scenario: The calls run
- **WHEN** functions and methods with a variadic parameter are called with no, one and many values, a slice, a nil slice and `nil...`, pass their values on, index them out of range, and a method is called as a method expression
- **THEN** Go and Node give the same results and the same panics (`internal/transpile` `TestVariadicsRun`)

#### Scenario: The refusals
- **WHEN** a function appends to its variadic parameter, takes `...*int`, a function literal takes `...int`, and a shared function is variadic
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`, `TestSharedRejected`)

### Requirement: panic of a string
A called function SHALL be translated when it calls `panic` with a value of type
`string`: the browser SHALL throw a `Panic` (`$.panic`) whose message is the
string, the message Go gives, and a panic SHALL keep its place among the effects
of an expression, so that of two calls that panic the first one's panic is the
result in both. A `panic` of a value of any other type SHALL be refused with
`panic of a value of type T is not supported in a reactive expression; panic with
a string, as panic("...")`, since the message would print by fmt's rules or a
`String` or `Error` method. `recover` SHALL stay refused.

#### Scenario: Panics run
- **WHEN** a function panics with a message that names its argument, one call is made before another that would panic too, and texts are refused by a call that panics
- **THEN** Go and Node give the same value or the same panic message, the first of two panics (`internal/transpile` `TestPanicsRun`; `browser/test/exprLinks.test.mjs`, the panic is a `Panic` with the message)

#### Scenario: A panic of an int
- **WHEN** a called function calls `panic(n)` with an `int`
- **THEN** the call is rejected `in function withPanic: panic of a value of type int is not supported in a reactive expression; panic with a string` (`internal/transpile` `TestRejected`)

### Requirement: strings.ContainsAny and strings.TrimPrefix
`strings.ContainsAny(s, chars)` SHALL give `true` when `s` holds a code point of
`chars`, `false` for an empty `chars` and for an empty `s`, over code points of
several widths; `strings.TrimPrefix(s, p)` SHALL remove `p` once when `s` starts
with it, and give `s` for an empty or an absent `p`: both as Go does, in the
browser too.

#### Scenario: Both results
- **WHEN** `ContainsAny` runs over `x😀` with `é`, `😀q`, an empty set and `ab`, and `TrimPrefix` over repeated, absent, whole, empty and wide prefixes
- **THEN** Go and Node give the same results (`internal/transpile` `TestPanicsRun`: `AnyOf`, `Trimmed`; `browser/test/exprLinks.test.mjs`)

### Requirement: Typed links in an expression
The link functions of a route tree's links file (`links_templstack.go`, with its
generated header) SHALL be translated as functions of another package when each
parameter has the type `string`, `int` or a rest of `string`: `links.UsersUserLikes(user)`,
`links.PostsPost(p.ID)`, `links.Files(parts...)`, a link beside a more specific
route, at the root (where `_templstack` is refused) and in a slash tree, the
helpers they call included. Go and JavaScript SHALL give the same URL, escaped as
a path segment, or the same panic message for the values the page refuses. A link
with a parameter of a type of the application, generic or named, or an optional
one of such a type, SHALL be refused at the call, `calling links.ColorsColor, whose
parameter hex has a type of the application, is not supported in a reactive
expression: the link writes it with MarshalText and checks it with
UnmarshalText, which run on the server only; to link to the page from the
browser, give its parameter the type string or int`; a link with an optional
parameter (`*string`) SHALL be refused as any pointer parameter, `parameter lang
of links.Docs of type *string is not supported in a reactive expression`.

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
- **THEN** `-explain=all` lists `parameter lang of links.Docs of type *string is not supported in a reactive expression` at each call (`cmd/templstack` `TestExamplesExplainAll`)
