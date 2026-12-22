## ADDED Requirements

### Requirement: A snapshot of an optional value
A snapshot of an optional value (`*string`, `*bool`, `*int`, `*float64`, whose
descriptors are `?t`, `?b`, `?i` and `?f`, capability `typed-values`,
requirement "Optional values travel") SHALL write its entries with the
optional descriptor and the value `null` or the scalar, under the binding
`["s", key]`, and the value of the entry SHALL decode back equal: nil stays
nil, a set value stays set. The runtime SHALL store a nil optional as
`[descriptor, null]`, never dropping it nor turning it into `""`, `0` or
`false`, and a set one as the scalar's wire form; each store SHALL replace the
record of the entry. It SHALL restore each as stored, nil included, over a
signal that is still at its initial value only. An entry whose descriptor
differs from the declared one, or whose value does not decode as the declared
type, SHALL be ignored alone, without an error, the page's other keys being
restored. A signal declared with a plain kind (`string`, `bool`, `int`,
`float64`) SHALL take no `null`, and the stored descriptor decides: a record
of the plain kind is not read by the optional declaration, nor the reverse.

#### Scenario: Entries of optional values
- **WHEN** a snapshot "n" of a nil `*string`, of one set to `a b`, of a nil `*bool` and one set to `true`, of a nil `*int` and one set to `-3`, of a nil `*float64` and one set to `1.5` is declared, and its entry written
- **THEN** the entry is `[0,"DESCRIPTOR",VALUE,["s","n"]]` with the descriptors `?t`, `?b`, `?i`, `?f` and the values `null`, `"a b"`, `null`, `true`, `null`, `"-3"`, `null`, `"1.5"`, and the value decodes to one equal to the initial (`rx` `TestSnapshotOptionalValues`)

#### Scenario: The descriptors differ from the plain ones
- **WHEN** the descriptors of `*string`, `*bool`, `*int`, `*float64`, `string`, `bool`, `int` and `float64` are compared, and `"1.5"` is decoded as `*int`, `null` as `int`, `"x"` as `*bool` and `true` as `*string`
- **THEN** no two descriptors are equal, and each decoding is refused (`rx` `TestSnapshotOptionalValues`)

#### Scenario: Null is stored and restored
- **WHEN** a signal of each optional kind, initially set, is set to `null` and its entry stored, and the page is declared again and restored from it; and when a signal initially `null` is stored and restored
- **THEN** the record holds `{"v":[DESCRIPTOR,null]}`, and the restored signal is `null` in both, with nothing logged (`browser/test/snapshot.optional.test.mjs`: `?t: null is stored and restored as null`, `?b: ...`, `?i: ...`, `?f: ...`, and `...: a nil initial stays null across a restore of null`)

#### Scenario: A set value is stored and restored
- **WHEN** a signal of each optional kind, initially `null`, is set to `a`, `true`, `3` (a BigInt) and `1.5`, stored and restored
- **THEN** the record holds `"a"`, `true`, `"3"` and `"1.5"` with the descriptor, and the restored signal equals the value, with nothing logged (`browser/test/snapshot.optional.test.mjs`: `?t: a set value is stored and restored`, `?b: ...`, `?i: ...`, `?f: ...`)

#### Scenario: Stores of one entry replace each other
- **WHEN** one entry is stored set, then `null`, then set again, each time restored by a fresh page
- **THEN** each restore shows the last stored value (`browser/test/snapshot.optional.test.mjs`: `?t: set then null, and null then set, across stores of one entry`, `?b: ...`, `?i: ...`, `?f: ...`)

#### Scenario: A value moved off its initial
- **WHEN** a record holds `null` for an optional signal and the signal was set by the visitor before the restore
- **THEN** the value the visitor set is kept (`browser/test/snapshot.optional.test.mjs`: `?t: a value moved off its initial is not overwritten, null or not`, `?b: ...`, `?i: ...`, `?f: ...`)

#### Scenario: An entry of another descriptor or form
- **WHEN** a record holds for an optional signal an entry of another descriptor (`["t","a"]` or `["?i","3"]` for `?t`; `["?t","true"]` for `?b`; `["i","3"]` or `["?f","3"]` for `?i`; `["f","1.5"]` for `?f`), or of its own descriptor with a value that does not decode (`["?t",5]`, `["?b","true"]`, `["?i","1.5"]`, `["?i","03"]`, `["?f",1.5]`), and for a plain signal an entry of an optional descriptor (`["?t","a"]`, `["?i",null]`) or a plain one that does not decode (`["t",5]`, `["i","1.5"]`), and another key `w` is stored with `["t","kept"]`
- **THEN** the signal keeps its initial value, `w` is restored to `kept`, and nothing is logged (`browser/test/snapshot.optional.test.mjs`: `?t: a record entry of another descriptor or form is left out alone`, and the same title for `?b`, `?i`, `?f`, `t`, `i`, `b` and `f`)

#### Scenario: A plain declaration takes no null
- **WHEN** a signal of the plain kind `t`, `b`, `i` or `f` finds the entry `[KIND,null]` in its record
- **THEN** it keeps its initial value and nothing is logged (`browser/test/snapshot.optional.test.mjs`: `t: a plain declaration is not restored from null`, `b: ...`, `i: ...`, `f: ...`)

#### Scenario: The plain kind and the optional one
- **WHEN** a record is stored by a page that declares the key as `t` and read by one that declares `?t`, and a record stored by the latter is read by the former
- **THEN** neither restores, each keeps its initial value, and nothing is logged (`browser/test/snapshot.optional.test.mjs`: `a record of the plain kind is not read by the optional declaration, nor the reverse`)
