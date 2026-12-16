## MODIFIED Requirements

### Requirement: Middleware of the wrong form
The middleware directive SHALL take no word or the word `publiccode`. Any
other word, a function of another form, a method, a function with type
parameters, and an unexported function below the root SHALL be errors at
generation, at the function, saying the expected form.

#### Scenario: Wrong form
- **WHEN** `//templstack:middleware` marks `func RequireAdmin(w http.ResponseWriter, r *http.Request)`
- **THEN** generation fails at the function, saying it must be `func(next http.Handler) http.Handler`

#### Scenario: Directive with arguments
- **WHEN** a function has `//templstack:middleware admin` above it
- **THEN** generation fails at the directive

## ADDED Requirements

### Requirement: Public-code middleware
A middleware marked `//templstack:middleware publiccode` SHALL run as one
without the word, and its directory SHALL be registered with
`gen.PublicCodeChain`. The word SHALL be refused below a middleware that
guards code.

#### Scenario: Public-code root
- **WHEN** the root holds `//templstack:middleware publiccode` above `func resolveVisitor(next http.Handler) http.Handler`
- **THEN** generation succeeds, and the root's chain is `gen.PublicCodeChain(nil, PKG, resolveVisitor)`

#### Scenario: Below a guard
- **WHEN** `guard` has middleware and `guard/inner` holds `//templstack:middleware publiccode`
- **THEN** generation fails at the function of `guard/inner`, naming the middleware of `guard`

#### Scenario: Below a public-code middleware
- **WHEN** the root's and `news`'s middleware are both marked `publiccode`
- **THEN** generation succeeds
