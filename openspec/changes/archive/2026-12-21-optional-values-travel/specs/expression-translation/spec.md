## RENAMED Requirements

- FROM: `### Requirement: Optional strings`
- TO: `### Requirement: Optional values`

## MODIFIED Requirements

### Requirement: Optional values
A `*bool`, `*int`, `*float64` and `*string` (unnamed) SHALL be an optional value,
held by translated code as `null` or its scalar, wherever a value is held: a
struct field, a slice element, a signal's content, a capture, a parameter, a
result and a local. The translator SHALL describe a capture of one as `?b`,
`?i`, `?f` or `?t` and one inside a struct, a slice or a signal by the
descriptor of that value (capability `typed-values`, requirement "Optional
values travel"); compare it with `nil` on either side (`==` and `!=`); translate
`nil` given where an optional value is expected (an assignment, an argument,
a result, a struct field, a zero value as `var q *string`, `make([]*int, n)`, a
field a struct literal leaves out, a literal `nil` for a procedure's argument and for
the argument of a resource's `Get`) as `null`; translate `*p` as a dereference
that panics for `null` with `runtime error: invalid memory address or nil
pointer dereference` as Go does; translate `switch p { case nil: ... }`, in a
statement, as a comparison with `null`; and let a function take, return and pass
one on. Pointer identity SHALL never show, so it SHALL refuse: comparing two
optional values, with `==`, `!=` or a `case` that names another (`comparing two
optional strings is not supported in a reactive expression: Go compares the
pointers; compare each with nil, then their values`, with `bools` or `ints` for
those); `==` and `!=` on a struct that holds one, also nested (`comparing two
rejected.Choice values, which hold optional values, is not supported in a
reactive expression: Go compares the pointers inside; compare the fields`);
assigning through one, `*p = x`, `*p++` and `*p += 1` (`assigning to *lang is
not supported in a reactive expression`); `**p` (`pointer dereference is not
supported in a reactive expression`); `&x` and `&s.F` (`taking the address of a
value is not supported in a reactive expression: the browser holds no pointers;
pass the value`); `new(v)` (`calling new is not supported in a reactive
expression`); a call of a method with a pointer receiver (`the method Level.Up
has a pointer receiver: ...`); reading a field of a pointer to a struct (`reading
spot.X through a pointer is not supported`); a named pointer type
(`a named pointer type does not travel; use *bool`); and a `*float32`. A pointer
to a sized integer SHALL follow the rule of its scalar (requirement
"Only int travels"): a value of translated code only,
refused as a capture, never on the wire.

#### Scenario: Programs run
- **WHEN** functions give a value after a nil check or a default, compare with nil on both sides, dereference without a check, pass the value and `nil` on, hold it in variables whose zero value is nil, and return one, each with nil, `""`, `en` and `pt-BR é😀`
- **THEN** Go and Node give the same result, or the same panic for nil (`internal/transpile` `TestOptionalRun`)

#### Scenario: Every scalar, at depth
- **WHEN** functions read, copy, rebuild, assign, dereference (`*c.News`, `*c.Count + 1`) and show the fields of a struct of a `*bool`, `*int`, `*float64` and `*string` (all nil; `false`, `0`, `0.0`, `""`; `true`, `-1`, `1.5`, `x`; the largest `int`), walk and rebuild slices of `*int` (nil, `[nil]`, `[0, nil, -1, max]`), read a slice of `*float64` and pass a `*bool` to a function and back, as Go and Node
- **THEN** each gives the same result in both, or the same panic for nil (`internal/transpile` `TestOptionalValuesRun`: `ChoiceRead`, `ChoiceBack`, `ChoiceZero`, `ChoiceAssign`, `ChoiceDeref`, `ChoiceDerefInt`, `ChoiceText`, `OptionalBoolPass`, `OptionalInts`, `OptionalIntsBack`, `OptionalFloats`)

#### Scenario: A switch with case nil
- **WHEN** a function switches on a `*bool` with `case nil` and a `default`, on a `*int` with `case nil` alone, and on nothing with `case c.Rate == nil` then `case *c.Rate > 1`, for the choices above
- **THEN** Go and Node give the same result (`internal/transpile` `TestOptionalValuesRun`: `ChoiceSwitch`)

#### Scenario: The descriptor
- **WHEN** a `*string` capture, nil or not, is described
- **THEN** its descriptor is `?t` (`rx/ref` `TestCaptureTypeOptionalString`)

#### Scenario: Captured values
- **WHEN** a handler captures a `*bool`, a `*int`, a `*float64`, a `*bool` field of a struct, a `[]*int`, a signal of `*bool` and a signal of `[]` of a struct of the four optional scalars, and another `Set`s a signal of `*bool` to `nil`
- **THEN** the types are `?b`, `?i`, `?f`, `?b`, `[?i]`, `s?b` and `s[{News:?b,Count:?i,Rate:?f,Note:?t}]` with the codes `oooocss`, and the set writes `.set(null)` (`internal/transpile` `TestOptionalValuesCaptured`)

#### Scenario: An optional of a sized integer
- **WHEN** an expression captures a `*int64`, with and without the browser's locals
- **THEN** the first is refused with `capturing wide of type *int64`, and the second has the capture code `n` (`internal/transpile` `TestOptionalValuesCaptured`)

#### Scenario: Refused uses
- **WHEN** an expression compares two optional strings, bools or ints with `==` or `!=`, a `switch` has a `case` that names another optional bool, two structs that hold an optional value or a struct that holds one in a struct are compared, `*lang = "x"`, `*agree = true`, `*optCount++` and `*optCount += 1` are written, `&s` and `&choice.News` are taken, `**deep`, `spot.X` of a `*Spot`, `new(v)`, `level.Up()` of a pointer receiver, `wrapped != nil` of a named pointer type, a `*float32` and `rx.Signal[*string]{}`
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`, `testdata/rejected/optional.go`)

#### Scenario: A handler that captures one
- **WHEN** a handler `func() { shown.Set(*lang) }` captures a signal and the optional string `lang`
- **THEN** its source is `(shown, lang) => () => { shown.set($.deref(lang)); }`, its capture codes are `so` and its types `st` and `?t`, with and without the browser's locals (`internal/transpile` `TestOptionalStringCaptured`)

#### Scenario: A function value that captures one
- **WHEN** a function value returns `"/" + n` for a nil `lang` and `"/" + *lang + "/" + n` otherwise, and Node runs it with `null`, `"en"` and `""`
- **THEN** its capture code is `o` and its type `?t`, and the results are `/2`, `/en/2` and `//2`, those of Go (`internal/transpile` `TestOptionalStringInFuncValue`)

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
pointers of type []**int`, a variadic parameter of a type that does not travel as
any parameter (a pointer to a pointer); `variadic function literal`; and `calling variadic function add is
not supported` for a variadic shared function, called or passed as a handler.

#### Scenario: The calls run
- **WHEN** functions and methods with a variadic parameter are called with no, one and many values, a slice, a nil slice and `nil...`, pass their values on, index them out of range, and a method is called as a method expression
- **THEN** Go and Node give the same results and the same panics (`internal/transpile` `TestVariadicsRun`)

#### Scenario: The refusals
- **WHEN** a function appends to its variadic parameter, takes `...**int`, a function literal takes `...int`, and a shared function is variadic
- **THEN** each is rejected with its message above (`internal/transpile` `TestRejected`, `TestSharedRejected`)

## ADDED Requirements

### Requirement: A resource read takes nil for an optional argument
A call `r.Get(ctx, nil, 1)` of a resource whose argument is an optional value SHALL
translate with `null` for the literal `nil`, as any argument of that type.

#### Scenario: A literal nil argument
- **WHEN** an expression adds `picks.Get(ctx, nil, 1)` and `picks.Get(ctx, nil, 2)` of a resource of a `*bool` and an `int`
- **THEN** it is `(picks) => $.add(picks.get(null, 1n), picks.get(null, 2n))`, reactive (`internal/transpile` `TestResourceSources`: the case `resourceNil`)
