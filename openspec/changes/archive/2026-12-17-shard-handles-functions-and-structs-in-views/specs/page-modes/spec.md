# Spec Delta

## ADDED Requirements

### Requirement: A csr=false page refuses values it cannot check
A `csr=false` page SHALL refuse every component and every set of attributes
that reaches it without a call, whose origin the generator cannot read: a
component held in a package variable (`@banner`), in a field of a struct
(`@box.Body`), or in a parameter of a component (`@body`), a component being a
value of any type that implements `templ.Component` (the interface,
`templ.ComponentFunc`, and a named type whose `Render` has a pointer receiver
too), and attributes spread
from a variable or a parameter (`{ extra... }`, `{ attrs... }`), each as an error
at the use: `csr=false page: X is a component value the generator cannot check:
call the component by name, or remove csr=false` and `csr=false page: X are
attributes the generator cannot check: write them in the template, or remove
csr=false`. A component called by name, with children, `templ.NopComponent` and
a `templ.Attributes` literal SHALL pass.

#### Scenario: Each value
- **WHEN** a `csr=false` page renders a package variable, a struct field, a component's parameter, and spreads attributes from a package variable and from a parameter
- **THEN** each file has one error, at 7:3, 7:3, 12:4, 7:7 and 11:12, with the message above (`internal/templgen` `TestNoRuntimeValues`)

#### Scenario: Components of a concrete type
- **WHEN** a `csr=false` page renders a package variable of type `templ.ComponentFunc`, a package variable of a named type whose `Render` has a pointer receiver, a field of type `templ.ComponentFunc` of a struct, and spreads a variable of a type of its own that provides attributes
- **THEN** each is an error at its use with the message above, at 12:3 for the function variable, and at 7:3, 14:3 and 21:7 for the others, and a template called by name beside them is no error (`internal/templgen` `TestNoRuntimeFuncValue`, `TestNoRuntimeConcreteValues`)

#### Scenario: What passes
- **WHEN** a `csr=false` page calls components by name, with children, renders `templ.NopComponent` and spreads an attributes literal
- **THEN** it has no error and its stop is the page's `csr=false` stop (`internal/templgen` `TestNoRuntimeValuesRead`)
