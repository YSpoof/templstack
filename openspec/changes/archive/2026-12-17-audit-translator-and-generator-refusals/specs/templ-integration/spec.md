## ADDED Requirements

### Requirement: A marker's option is one item
An option of a handler marker or of a trigger marker SHALL be one item of the
marker's comma-separated list: an option whose text holds a comma
(`keys:a,notEditable` that `on.Keys` keeps when its names are no keys,
`prevent,stop`, `debounce:5,keys:a`) SHALL be an error of `HandlerOptionsText`
and of `TriggerField`, so the second item is never an option the checks skip. A
trigger's name SHALL name a trigger: a name that is no trigger's, or one that
carries its options (`visible/once`), SHALL be an error; so SHALL an option text
with a comma beside an empty item (`debounce:5,`, `beforeFetch,`, `,once`).

#### Scenario: Options with a comma
- **WHEN** `HandlerOptionsText("e", ...)` is given `keys:a,notEditable`, `keys:ctrl+s,notEditable`, `prevent,stop` or `debounce:5,keys:a`, and `TriggerField` is given `size` with `debounce:5,`, `leave` with `beforeFetch,`, `visible` with `,once`, or the name `visible/once`
- **THEN** each is an error (`internal/render` `TestOneOptionIsOneItem`)
