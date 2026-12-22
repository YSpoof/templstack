## MODIFIED Requirements

### Requirement: Shard parameters
A shard parameter SHALL be a scalar or a struct of the typed values, passed
as a plain value, or a `Signal[T]` of any type that travels. A slice SHALL be
passed only inside a signal, and a derived value SHALL NOT be a parameter.
The browser SHALL send a plain value back unchanged with every request. A
parameter that is an optional value (`*string`, `*bool`, `*int`, `*float64`)
SHALL take the literal `nil` in the call as it takes a nil pointer of its type:
its argument word is `null`, byte for byte the word of the call with the typed
nil, a value that is set travels as its scalar, and the shard's request with
the word answers the content of the placement.

#### Scenario: Scalar argument kept
- **WHEN** a shard was placed with the scalar argument `10` and a signal
- **THEN** every later render receives `10`

#### Scenario: Struct argument
- **WHEN** a shard was placed with a struct argument
- **THEN** every later render receives an equal struct, decoded strictly

#### Scenario: A literal nil for an optional parameter
- **WHEN** a shard of the parameters `*string` and `*int` is placed with `nil, nil`, with `nil` and a pointer to `3`, and with a pointer to `"a"` and `nil`, and each time with the typed nil variables in their place, and the shard is then requested with the placement's instance and argument word
- **THEN** the words are `[null,null]`, `[null,"3"]` and `["a",null]`, equal to those of the typed calls, the placed content (`<p>true true</p>`, `<p>true false</p>`, `<p>false true</p>`) is equal to the typed call's, and the request answers 200 with that content (`ui` `TestShardLiteralNil`)

#### Scenario: A literal nil for an optional bool and float
- **WHEN** a shard of the parameters `*bool` and `*float64` is placed with `nil, nil`, with `nil` and a pointer to `1.5`, and with a pointer to `true` and `nil`, and each time with the typed nil variables in their place, and the shard is then requested with the placement's instance and argument word
- **THEN** the words are `[null,null]`, `[null,"1.5"]` and `[true,null]`, equal to those of the typed calls, and the request answers 200 with the placed content (`ui` `TestShardLiteralNil`)
