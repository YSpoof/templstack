## MODIFIED Requirements

### Requirement: Numbers written by other scripts
When reading storage, a bare JSON number SHALL be accepted where an `int` or an
`*int` is declared if it is a safe integer, and where a `float64` or a
`*float64` is declared if it is finite, at any depth of slices and structs; any
other number there SHALL read as `initial`. Writes SHALL keep the wire's
strings, in which NaN is the text `"NaN"`, read as NaN; every other type SHALL
stay strict, and values that travel between server and browser SHALL NOT
change.

#### Scenario: Integer written by another script
- **WHEN** the key of an `int` signal with initial `0` holds `1` and a handler then sets `0`
- **THEN** the signal holds `1` until the handler runs, and the key is removed after it

#### Scenario: Fraction for an int
- **WHEN** the key of an `int` signal holds `1.5` or `9007199254740993`
- **THEN** the signal holds `initial`

#### Scenario: Nested numbers
- **WHEN** the key of a `[]int` signal holds `[1,2]`, or a struct's `float64` field holds `1.5`
- **THEN** the signal holds those numbers

#### Scenario: Number for a string
- **WHEN** the key of a `string` signal holds `1`
- **THEN** the signal holds `initial`

#### Scenario: Numbers for pointers
- **WHEN** the key of an `*int` signal holds `5`, or a struct's `*int` and `*float64` fields hold `5` and `0.5`
- **THEN** the signal holds those numbers, and an `*int` key holding `5.5` reads `initial` (`browser/test/storageState.test.mjs`: `numbers read for int (safe integers) and float64 (finite) at any depth; everything else stays strict`)

#### Scenario: The text of NaN
- **WHEN** the key of a `float64` signal holds the text `"NaN"`
- **THEN** the signal holds NaN (the same test)
