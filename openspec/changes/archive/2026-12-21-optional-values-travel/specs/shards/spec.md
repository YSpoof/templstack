## MODIFIED Requirements

### Requirement: Shard state of a type that does not travel
State created inside a shard of a type the codec does not carry (`int64`,
`time.Time`, a map, a pointer that is no optional value (`*bool`, `*int`,
`*float64` and `*string` are), an interface, a struct with an unexported,
embedded or tagged field) SHALL fail the shard's first render with an error
that names the signal, the type and the shard instance, whether or not a
marker captures it, as it could never keep its value.

#### Scenario: Type that does not travel
- **WHEN** a shard's component creates `State(ctx, map[string]int{})`, read by Go code only
- **THEN** the page render fails with `rx.State: signal 1:0 of type map[string]int in shard instance 1: type map[string]int is not a value of the reactive vocabulary; a shard request sends this signal back and could not carry it`

## ADDED Requirements

### Requirement: Optional values in a shard's request
A shard request SHALL carry optional values as `null` or the scalar, in a plain
argument (a struct field or a slice element), in a signal argument and in a
signal of the scope, and the server SHALL decode each by its type: `null` where
no optional value is, and a value of another type or out of range where one is,
SHALL be a 400 and the shard SHALL NOT run. A signal of an optional value
created in a shard SHALL be restored from `null` or a value of the type sent for
it, each a pointer of its own; a forged one, a float or `null` where the type is
`int`, SHALL be recorded as an error that names the signal and leave the signal
at its initial value.

#### Scenario: Optional arguments and signals
- **WHEN** a shard that takes a struct of a string, `[]string`, a `*bool` and `[]*int`, and a signal of a `*int`, is requested with the struct `{"Title":"a","Tags":["x"],"News":true,"Seats":[null,"2"]}` and the signal `null`, and with `{"Title":"","Tags":[],"News":null,"Seats":[]}`, the signal `"3"` and the scope's `{"1:1":["?b",null]}`
- **THEN** both answer 200 (`ui` `TestShardOptionalValues`)

#### Scenario: Forged optional values
- **WHEN** the request holds `null` for a string field, for a string element and for the struct, `"true"` for an optional bool, `"1.5"` for an optional int element, `true` for an optional int signal, a signal of type `i` where `?i` is expected, `null` for a scoped `i` and `"x"` for a scoped `?b`
- **THEN** each answers 400 and the shard does not run (`ui` `TestShardOptionalValues`)

#### Scenario: Restored signals
- **WHEN** a signal of a `*int` is restored from `?i` with `null`, `"-3"` and `"1.5"`, and from `i` with `null`, and the `-3` is restored twice
- **THEN** the first is nil, the second `-3` as a pointer of its own each time, the other two are not restored and `RestoreError` names signal `1:2` (`internal/render` `TestRestoredOptional`)
