## MODIFIED Requirements

### Requirement: Calls of package functions
A reactive expression, a handler and a called function SHALL be allowed to
call a function declared at package level in the same package, by name, and
an exported function of another package of the same module, by its
qualified name. Both sides SHALL run the same function body and give the
same outcome. The call SHALL be reactive only through its arguments.

#### Scenario: Shared total
- **WHEN** `lineTotal(price.Get(), qty.Get())` is evaluated with `func lineTotal(cents, milli int) int { return (cents*milli + 500) / 1000 }`, `price = 1999` and `qty = 1500`
- **THEN** both sides return `2999`

#### Scenario: Function calling another function
- **WHEN** an expression calls `total(lines)`, and `total` calls `lineTotal` for each line in a range loop
- **THEN** both sides return the same `int`

#### Scenario: Panic inside the function
- **WHEN** an expression calls `perUnit(a, n)` with `func perUnit(a, n int) int { return a / n }` and `n = 0`
- **THEN** both sides panic with `runtime error: integer divide by zero`

#### Scenario: Same function in two expressions
- **WHEN** one template has two expressions that call `lineTotal`
- **THEN** both are accepted, and the page shows the Go result of each in the browser after a change of their signals

## ADDED Requirements

### Requirement: Functions of other packages of the module
A function of another package SHALL be callable when that package belongs
to the module whose `go.mod` holds the page package, the function is
exported, declared at package level and not a method. It SHALL follow every
rule of a function of the expression's own package, and it MAY call
functions of its own package and of any other package of the module.

#### Scenario: Input mask of a helper package
- **WHEN** an expression calls `masks.CPF(raw.Get())`, with `masks` a package of the page's module whose `CPF` calls `Digits` of its own package
- **THEN** both sides return the same masked text

#### Scenario: Helper calling a third package
- **WHEN** an expression calls `masks.Phone(s)`, and `Phone` calls `text.Group` of a third package of the module
- **THEN** the expression is accepted and both sides return the same text

#### Scenario: Two page packages share one helper
- **WHEN** two page packages of one module each bind an input through `masks.CPF`
- **THEN** typing digits shows the same masked value on both pages

### Requirement: Calls that stay refused across packages
A call of a function of the standard library other than the mapped ones, of
a package of another module, workspace and nested modules included, or of a
package of the framework other than the mapped calls SHALL be rejected as before,
with the same message. A generic, variadic or recursive function of another
package SHALL be rejected as a local one is.

#### Scenario: Another module
- **WHEN** an expression calls `uuid.NewString()` of a module the application requires
- **THEN** the expression is rejected with `calling uuid.NewString is not supported in a reactive expression`

#### Scenario: Nested module
- **WHEN** an expression calls `inner.Shout(s)`, with `inner` in a directory below the page's module that holds its own `go.mod`
- **THEN** the expression is rejected with `calling inner.Shout is not supported in a reactive expression`

#### Scenario: Recursion in a helper package
- **WHEN** an expression calls `masks.Even`, which calls `masks.Odd`, which calls `masks.Even`
- **THEN** the expression is rejected as recursive, naming both functions qualified

#### Scenario: Package variable of a helper
- **WHEN** an expression calls `masks.Table`, whose body reads a package variable of `masks`
- **THEN** the expression is rejected, naming `masks.Table` and the variable

### Requirement: Functions of other packages only where code runs in the browser
A function of another package SHALL be translated only for a handler, an
explicit reactive construct, or a plain expression that reads state. A plain
expression that reads no state, or in a shard only signal arguments, SHALL be
rendered by the server as before, and its package SHALL NOT be read again.

#### Scenario: Shard reading only its argument
- **WHEN** `templ Cart(total Signal[int])` shows `{ money.Format(total.Get()) }`, with `money` a package of the module
- **THEN** the generated file is the one generated before functions of other packages could be called: the server renders the text

#### Scenario: Text without state
- **WHEN** a page shows `{ money.Title(lang) }` with `lang` a plain parameter
- **THEN** the server renders it and the package `money` is not checked again with its bodies
