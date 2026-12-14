## ADDED Requirements

### Requirement: Called functions travel with the expression
The output of an expression that calls package functions SHALL define each
function it reaches, directly or through other functions, once, inside its
own source, before the value is returned. Every expression SHALL carry its
own copy. A called function's parameters and locals SHALL NOT become
captures. The output of an expression that calls none SHALL be unchanged.

#### Scenario: One definition per expression
- **WHEN** `lineTotal(a, b) + lineTotal(c, d)` is translated
- **THEN** the output defines `lineTotal` once and calls it twice

#### Scenario: Chain of functions
- **WHEN** an expression calls `total`, which calls `lineTotal`
- **THEN** the output defines both functions and runs without any other name

#### Scenario: Locals are not captures
- **WHEN** `lineTotal(price.Get(), 3)` is translated, where `lineTotal` declares the local `p`
- **THEN** the capture list holds only `price`

#### Scenario: Expression without calls
- **WHEN** an expression that calls no package function is translated
- **THEN** its output is byte-identical to the output before this change

### Requirement: Rejections in a called function are reported at the call
A rejection found in the body of a called function SHALL be reported at the
position of the call in the expression, with a message that names the
function, the rejected construct and the construct's position in the
function's file, or in its template when the file is generated from one.

#### Scenario: Function in another file
- **WHEN** a template calls `lineTotal`, declared in `money.go`, whose body reads a package variable
- **THEN** generation fails at the call in the template, and the message names `lineTotal`, the variable and `money.go` with its line

#### Scenario: Function in another template
- **WHEN** a template calls `lineTotal`, declared in another template of the package, whose body reads a package variable
- **THEN** generation fails at the call, and the message names `lineTotal` and the line of the other template

#### Scenario: Two expressions calling one rejected function
- **WHEN** two expressions of a template call the same rejected function
- **THEN** generation reports an error at each call

## MODIFIED Requirements

### Requirement: Translation of a type-checked expression
The translator SHALL accept one Go expression together with the type
information and the syntax of the package that contains it, and return
JavaScript source for it. It SHALL NOT need the expression to be compiled or
run. For the same input it SHALL always return the same output.

#### Scenario: Expression inside a larger file
- **WHEN** the translator is given an expression node from a type-checked Go file
- **THEN** it returns JavaScript source for that expression only

#### Scenario: Repeatable output
- **WHEN** the same expression is translated twice
- **THEN** both outputs are byte-for-byte equal

#### Scenario: Function declared in another file of the package
- **WHEN** an expression calls a function declared in another file of the same package
- **THEN** the translator reads that function's body from the package's syntax and translates it

### Requirement: Self-contained output
Translated code SHALL refer to nothing but its own parameters, its own local
names, the functions it defines and one fixed name for the browser helper
module. It SHALL be valid in a JavaScript module in strict mode and SHALL NOT
use `eval` or `new Function`. The helper module SHALL have no dependencies
and need no build step.

#### Scenario: Helper module supplied by the caller
- **WHEN** a caller binds the fixed helper name to the browser helper module and evaluates the output
- **THEN** the output runs without any other global name defined by the framework

#### Scenario: Called function inside the output
- **WHEN** the translation of an expression that calls a package function is evaluated with only the helper name bound
- **THEN** it runs and returns the Go result
