## ADDED Requirements

### Requirement: A test's call gives nil for an optional parameter
`Call`, `Refresh` and `Stream` SHALL take `nil` for a parameter that is an optional
value (a pointer), as its nil, and a pointer to a value for it as that value;
`nil` for any other parameter SHALL fail the test before the request, naming the
parameter's type.

#### Scenario: Nil and a pointer
- **WHEN** an argument is `nil` for a `*bool`, `nil` for a `bool`, and a pointer to `3` for a `*int`
- **THEN** the first is a nil `*bool`, the second is an error, and the third is the pointer's value `3` (`ui` `TestConvertArgOptionalNil`)
