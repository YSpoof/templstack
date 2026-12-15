## MODIFIED Requirements

### Requirement: Statements in function literals
The body of a function literal SHALL accept: variable declaration with `:=`
or `var`, assignment with `=`, `+=`, `-=`, `*=`, `/=`, `%=`, `++` and `--`,
`if` with optional initializer and `else`, `for` in its three forms (no
clauses, condition only, and initializer, condition and post statement),
the expression `switch`, `break`, `continue`, `return`, nested blocks and
call statements. A `var` without a value SHALL start at the type's zero
value.

#### Scenario: Loop with early exit
- **WHEN** a function literal sums `i` for `i := 0; i < n; i++`, skips odd `i` with `continue` and stops with `break` above 100, and is called with `n = 10`
- **THEN** both sides return `20`

#### Scenario: Zero value
- **WHEN** a function literal declares `var s string` and `var f float64` and returns `len(s)` plus a comparison `f == 0`
- **THEN** both sides see the empty string and `0`

#### Scenario: Shadowing with self reference
- **WHEN** a function literal declares `x := 1` and, in a nested block, `x := x + 1`, then returns the outer `x`
- **THEN** both sides return `1`

#### Scenario: Function literal made inside a loop
- **WHEN** a function literal returns, from inside the second iteration of `for i := 0; i < 3; i++`, a nested literal that reads `i`, and that literal is called afterwards
- **THEN** both sides see `1`

### Requirement: Everything else is rejected
Any type, operator, statement, call or name outside this specification SHALL
be rejected before any JavaScript is produced. This includes arrays, maps,
pointers, interfaces, channels, embedded fields, struct tags, other numeric
types, non-constant bit operators, slice changes, the type switch,
`fallthrough`, `defer`, `go`, labels, `goto`, multiple assignment, multiple
results, and calls not named in this specification. The message for
`fallthrough` and for a type switch SHALL give the rewrite.

#### Scenario: Unsupported type
- **WHEN** the expression is `len(items)` with `items` of type `map[string]int`
- **THEN** the expression is rejected

#### Scenario: Unsupported call
- **WHEN** the expression is `strings.ToUpper(name)`
- **THEN** the expression is rejected

#### Scenario: Unsupported statement
- **WHEN** a function literal contains a `defer` statement
- **THEN** the expression is rejected

#### Scenario: Fallthrough
- **WHEN** a case of a `switch` ends with `fallthrough`
- **THEN** the expression is rejected, and the message names `fallthrough` and suggests repeating the statements or one case with several values

#### Scenario: Type switch
- **WHEN** a function literal contains `switch v.(type)`
- **THEN** the expression is rejected, and the message names the type switch and suggests a switch on a value

## ADDED Requirements

### Requirement: Switch statement
A function literal and the body of a called package function SHALL accept
the expression `switch`, with or without a tag and with or without an init
statement the body accepts as a statement. The tag and each case value SHALL
compare as `==` does in an expression, with the same refusals.

#### Scenario: Switch with default in the middle
- **WHEN** a function literal switches on a string `s` with `case "a", "b"`, then `default`, then `case "ab"`, each returning its own number, and is called with every boundary string
- **THEN** both sides return the same number for each input, and `"ab"` picks its case, not `default`

#### Scenario: Tagless switch
- **WHEN** a function literal returns the first non-empty of two strings, or `"none"`, through `switch { case a != "": ...; case b != "": ...; default: ... }`
- **THEN** both sides return the same string for every input

#### Scenario: Switch in a package function
- **WHEN** an expression calls a package function that returns from the cases of a `switch` on an `int`
- **THEN** both sides return the same value

### Requirement: Switch runs as in Go
As in Go, the tag SHALL be evaluated once; the cases SHALL be tried in
source order, the values of a case left to right, and evaluation SHALL stop
at the first match; `default` SHALL run only when no case matches, wherever
it stands; no case SHALL fall through to the next. `break` in a case SHALL
end the switch, also inside a `for`, and `continue` SHALL continue the loop.

#### Scenario: Case values evaluated until the first match
- **WHEN** the tag and the case values are calls of local functions that count their calls, and the second value matches
- **THEN** both sides call the tag function once and the case functions up to the match only

#### Scenario: Break and continue inside a loop
- **WHEN** a `for` loop holds a `switch` whose cases use `break` and `continue`
- **THEN** `break` ends the switch and the loop runs on, `continue` starts the next iteration, and both sides return the same value
