## ADDED Requirements

### Requirement: Translating template-level statements
`transpile.Statements` SHALL translate a list of statements written at the
level of a template to one arrow function of its captures that runs them and
returns the final values of `JS.Out`, in order: `(c0, c1) => { ...; return
[x, y]; }`. `Out` SHALL list the locals the statements declare at their top
level and those declared before them that they assign, in order of first
appearance. A variable declared before the list SHALL be assigned only when
the caller's `owns` predicate says the template owns it (one declared at
template level in the same component, and in a block inside the block); it
is then a capture whose final value `Out` lists. The list SHALL accept
declarations (`:=`, `var`, with the zero value of a scalar type, `const`),
assignment and update (`=`, `op=`, `++`, `--`) of owned locals and of its own
locals, `if` with `else`, an expression `switch`, `for` and `range` loops,
a struct value assigned whole, reads of state, and calls of functions of the
package inside expressions, whose definitions SHALL come before the
statements. It SHALL fail with every error found, joined, and give a zero
`JS`, and fail at once for no type information.

#### Scenario: Declarations
- **WHEN** the list `a := p + 1; var b int; b = a * 2; const c = 3; var d = "x" + strconv.Itoa(c)` is translated
- **THEN** the source is `(p) => { let a = $.add(p, 1n); let b = 0n; b = $.mul(a, 2n); let d = ("x" + $.itoa(3n)); b; d; return [a, b, d]; }`, `Out` is `a`, `b`, `d` and the capture is `p`

#### Scenario: Owned updates
- **WHEN** the list `n += p; n++; n--; label = label + "!"` updates the template's `n` and `label`
- **THEN** the captures are `n`, `p`, `label` and `Out` is `n`, `label`

#### Scenario: If, else if and else
- **WHEN** the list assigns `label` in an `if`, an `else if` and an `else`
- **THEN** the translation is one `if ... else if ... else` and `Out` is `label`

#### Scenario: Scoped variables
- **WHEN** an `if` declares `y` and assigns the owned `x` and `n` from it
- **THEN** `y` is not in `Out` and `x` and `n` are, in order of first appearance

#### Scenario: Order of Out
- **WHEN** a list assigns `n` and then declares `m := n`
- **THEN** `Out` is `n`, `m`

#### Scenario: A struct assigned whole
- **WHEN** a list assigns `it = item{Name: "a", Count: p}`
- **THEN** the source is `(it, p) => { it = ({Name: "a", Count: p}); return [it]; }`

#### Scenario: Reading state
- **WHEN** a list declares `v := s.Get() + 1`
- **THEN** the source reads `s.get()` and `v` is in `Out`

#### Scenario: A call of a function of the package
- **WHEN** a list declares `v := effect(p)` and `name := it.Name`
- **THEN** the definition of `effect` comes before the statements in the source

#### Scenario: Nil arguments and testdata
- **WHEN** `Statements` is given every block of the testdata packages, with no owned locals, or no type information
- **THEN** it does not panic and fails for no type information

### Requirement: Initializers are scoped to their node
The initializer of an `if` or `switch` SHALL be translated as a list whose
`Out` are the variables it declares, which the caller scopes to the node as
Go does. The initializer of a three-clause `for`, whose variables the caller
declares with `let` in the loop's header, SHALL be translated the same way,
and its post statement SHALL be translated as a list that owns them.

#### Scenario: An if initializer
- **WHEN** a list `if v := p * 2; v > 3 { r = v }` is translated
- **THEN** `v` lives in a block around the `if` and `Out` holds `r` only

#### Scenario: A switch initializer and tag
- **WHEN** a list `switch q := p % 3; { ... }`, or a `switch` on a tag with `case 1, 2`, is translated
- **THEN** the initializer shares the block of a `switch (true)` and the tag is evaluated once

#### Scenario: Run in Go and in JavaScript
- **WHEN** `IfInit`, `SwitchInit` and `SwitchTag` run in Go and, translated, in Node
- **THEN** their results are equal for every row

### Requirement: Loops in a template's statements
`for` with three clauses SHALL translate with `let` in the header, so that
each iteration has its own variable as in Go 1.22, and with its post
statement in the header; its condition SHALL be evaluated before every
iteration. `for cond`, `for range n` and `for i := range n` over an `int`
SHALL translate, `n` evaluated once; a range over a slice SHALL declare its
index and value per iteration. A change of an iteration variable in the
body SHALL not change the loop of a range. An `int` SHALL be a BigInt that
wraps at 64 bits, so loops that overflow give Go's result. A range over an
`int` SHALL also be accepted inside a function literal, with the same
translation as in a list.

#### Scenario: Three clauses
- **WHEN** `for i := 0; i < p; i++ { s += i }` is translated
- **THEN** the source is `for (let i = 0n; (i < p); i = $.add(i, 1n)) { s = $.add(s, i); }`

#### Scenario: A condition only
- **WHEN** `for k > 1 { k /= 2 }` is translated
- **THEN** the source is `for (; (k > 1n);) { k = $.div(k, 2n); }`

#### Scenario: Ranging an int
- **WHEN** `for i := range p { s += i }` and `for range 3 { s++ }` are translated
- **THEN** each is a loop over a counter of its own that holds the operand once, and `i` is declared per iteration

#### Scenario: Ranging a slice
- **WHEN** `for i, name := range names { all += strconv.Itoa(i) + name }` is translated
- **THEN** the loop holds `names` once and declares `i` and `name` per iteration

#### Scenario: The bound is evaluated once
- **WHEN** a loop `for i := range m { m = 0; s += i }` runs in Go and in Node
- **THEN** both give the same result for every row

#### Scenario: A condition each time
- **WHEN** `for i := 0; i < m; i++` changes `m` in its body
- **THEN** Go and Node give the same result

#### Scenario: A changed loop variable
- **WHEN** a three-clause loop changes `i` in its body and the post statement increments it
- **THEN** the next iteration sees the change, in Go and in Node

#### Scenario: Handlers keep their iteration's variable
- **WHEN** a loop creates one handler per iteration, called after the loop, over a three-clause loop and over `range n`
- **THEN** each handler keeps the value of its own iteration, in Go and in Node, and writing the post statement at the end of the body instead gives another result for some row

#### Scenario: Wrapping at 64 bits
- **WHEN** a loop squares an `int` three times, for `math.MaxInt64`, `math.MinInt64` and `1<<40`
- **THEN** Go and Node give the same result

#### Scenario: A panic
- **WHEN** a loop divides by a divisor that reaches zero
- **THEN** Go and Node both fail, and the outcome is `panic`

#### Scenario: Break and continue of its own loops
- **WHEN** a list uses `break` and `continue` inside its own `for`, or `break` in its own `switch`
- **THEN** it translates and Go and Node give the same result

### Requirement: The operand of a template's range node
`transpile.Range` SHALL translate the operand of a `range` loop of a
template, whose body the caller writes: a slice, or an `int` over which the
loop counts from 0 to n-1. The operand SHALL be written as an arrow function
of its captures; the caller SHALL evaluate it once. A range assigning to
existing variables (`for i = range ...`) SHALL be refused with `range loop
assigning to existing variables`. `Range` SHALL fail, and not panic, for no
type information or no statement.

#### Scenario: A slice
- **WHEN** the operand of `for i, name := range names` is translated
- **THEN** the source is `(names) => names`

#### Scenario: An int
- **WHEN** the operand of `for i := range p + 1` is translated
- **THEN** the source is `(p) => $.add(p, 1n)`

#### Scenario: Assigning to existing variables
- **WHEN** `for i = range names` is translated
- **THEN** the error says `range loop assigning to existing variables`

### Requirement: Operands of a range that are refused
A range over a map, a string, a channel, a function iterator or a sized or
unsigned integer SHALL be refused, by `Statements`, by `Range` and inside a
function literal, with what to write instead: a map, because its order
differs between runs; a string, because Go ranges over runes and JavaScript
over UTF-16 units (range `strings.Split(s, "")`); a channel, because a render
cannot wait on one (load the values in a resource); a function iterator,
because it runs Go code the browser does not have (collect its values into a
slice); a sized integer, which has no JavaScript form (use `int` and
convert at the boundary).

#### Scenario: A map
- **WHEN** `for k := range m` has a map operand
- **THEN** the error contains `a map's order differs between runs`

#### Scenario: A string
- **WHEN** `for _, r := range s` has a string operand
- **THEN** the error contains `Go ranges over a string's runes, JavaScript over its UTF-16 units`

#### Scenario: A channel
- **WHEN** `for v := range c` has a channel operand
- **THEN** the error contains `range loop over chan int is not supported`

#### Scenario: A function iterator
- **WHEN** `for v := range seq` has a function operand
- **THEN** the error contains `a function iterator`

#### Scenario: A sized integer in a function literal
- **WHEN** a function literal ranges over an `int64`
- **THEN** the error reads `range loop over int64 is not supported in a reactive expression; use int` followed by the conversion advice

#### Scenario: Refused by Range
- **WHEN** the header of a loop over a map is given to `Range`
- **THEN** it returns the same error

### Requirement: A template's statements run no effects
A template-level statement SHALL NOT run a call for its effect, SHALL NOT
take two values from one expression, and SHALL NOT assign several values
in one statement; each SHALL be refused with its own message.

#### Scenario: Two values from one expression
- **WHEN** a list holds `a, err := strconv.Atoi(s)`, `v, ok := m["k"]` or `var a, err = strconv.Atoi(s)`
- **THEN** the error reads `a, err := strconv.Atoi(s) takes two values from one expression, which a template cannot: load the data in a resource, whose errors are cx.Fail`, with the statement's own text

#### Scenario: Several values in one statement
- **WHEN** a list holds `a, b := p, 2`
- **THEN** the error reads `a, b := p, 2 assigns several values in one statement: write one assignment per statement`

#### Scenario: A call for its effect
- **WHEN** a list holds the statement `effect(p)` or `s.Set(1)`
- **THEN** the error reads `calls effect for its effect: a template cannot run a call for its effect`, or `calls s.Set for its effect`

### Requirement: A template writes only its own whole locals
A template-level statement SHALL write only a local of its own or one the
template owns, as a whole. A write to a field, an element, a package
variable, a parameter, a state or a variable outside the template SHALL be
refused naming the variable and what to write instead.

#### Scenario: A field
- **WHEN** a list holds `it.Name = "x"` or `it.Count++`
- **THEN** the error reads `writes the field it.Name: a template writes only whole locals`, or names `it.Count`

#### Scenario: An element
- **WHEN** a list holds `xs[0] = 2`
- **THEN** the error reads `writes the element xs[0]: a template writes only whole locals`

#### Scenario: A package variable
- **WHEN** a list holds `counter = 1`
- **THEN** the error reads `writes package variable counter, which every render shares: declare a local`

#### Scenario: A parameter
- **WHEN** a list holds `p++` for a parameter `p`
- **THEN** the error reads `writes parameter p: declare a local`

#### Scenario: A variable outside the template
- **WHEN** a list holds `capturedN = 1` for a variable the template does not own
- **THEN** the error reads `writes capturedN, which this template does not own: declare a local`

#### Scenario: A state
- **WHEN** a list holds `s = t` for a state `s`
- **THEN** the error reads `replaces the state s: a template cannot; call its Set in a handler or an effect`

### Requirement: A template runs every statement
A template-level statement SHALL NOT `return`, `goto`, use a label, `defer`
or start a goroutine with `go`, and SHALL NOT `break` or `continue` a loop or
switch of the template itself outside the list, since a render runs every
statement of its `{{ }}`. Each SHALL be refused with its own message. A
`break` or `continue` of a loop or switch inside the list SHALL be allowed. A
function literal among other statements SHALL be refused: a handler is
declared alone, as `{{ h := func() { … } }}`.

#### Scenario: Return
- **WHEN** a list holds `if p > 0 { return }`
- **THEN** the error reads `return at template level: a render runs every statement of its {{ }}; use if and else`

#### Scenario: A label
- **WHEN** a list holds a labeled loop with `break again`
- **THEN** the error reads `label at template level`

#### Scenario: Defer
- **WHEN** a list holds `defer effect(1)`
- **THEN** the error reads `defer at template level: a render starts no goroutine and defers nothing`

#### Scenario: Go
- **WHEN** a list holds `go effect(1)`
- **THEN** the error reads `go at template level`

#### Scenario: A break of the template's own loop
- **WHEN** a list holds `break` and the enclosing loop is the template's own `for`, outside the list
- **THEN** the error reads `break of a loop or switch outside its {{ }}: a template cannot end its own loops`

#### Scenario: A break inside the list
- **WHEN** a list holds `for { switch n { case 1: break }; break }`
- **THEN** it translates, and `Out` is empty

#### Scenario: A function literal among statements
- **WHEN** a list holds `h := func() int { return 1 }`
- **THEN** the error reads `a function literal among other statements of a template: declare a handler alone`
