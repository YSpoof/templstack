## MODIFIED Requirements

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

#### Scenario: A handler that captures one
- **WHEN** a handler `func() { shown.Set(*lang) }` captures a signal and the optional string `lang`
- **THEN** its source is `(shown, lang) => () => { shown.set($.deref(lang)); }`, its capture codes are `so` and its types `st` and `?t`, with and without the browser's locals (`internal/transpile` `TestOptionalStringCaptured`)

#### Scenario: A function value that captures one
- **WHEN** a function value returns `"/" + n` for a nil `lang` and `"/" + *lang + "/" + n` otherwise, and Node runs it with `null`, `"en"` and `""`
- **THEN** its capture code is `o` and its type `?t`, and the results are `/2`, `/en/2` and `//2`, those of Go (`internal/transpile` `TestOptionalStringInFuncValue`)
