## ADDED Requirements

### Requirement: A key's error names what breaks the rule
A constant key of `LocalStorage`, `SessionStorage` or `Memory`, or of a
handle, outside the storage key rule SHALL be a generation error that states
the rule and then the part the key breaks: `it is empty`, `it is N bytes
long`, `it starts with "C"` for a first character that is no ASCII letter, `it
holds "C"` for a character outside the set, or `it starts with "templstack"`
in the key's own case. A handle's key that is no constant string SHALL be a
generation error saying so.

#### Scenario: Direct calls
- **WHEN** `Memory` is declared with the keys `""`, `"a b"`, a key of 65 bytes and `"Templstack:x"`, and `LocalStorage` with `"templstack:favs"`
- **THEN** each error is `the key "…" of NAME is not an ASCII letter followed by ASCII letters, digits, ., _, - and :, at most 64 bytes, not starting with templstack: ` and the part (`internal/templgen` `TestMemoryKeyRuleConstants`, `TestMemoryKeyRule`, `TestErrors/storage`)

#### Scenario: Handles
- **WHEN** handles are declared with a variable key, and with the keys `""`, 65 bytes, `"1storedkey"`, `"storedkey: x"` and `"TemplStack:x"`
- **THEN** each use reports `the key of the handle at PLACE is not a constant string: declare the handle with a constant key`, or `the key "…" of the handle at PLACE is not ` the rule `: ` and the part (`TestErrors/storedkey`)
