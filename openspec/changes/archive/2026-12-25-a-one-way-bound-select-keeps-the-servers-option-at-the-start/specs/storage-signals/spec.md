## MODIFIED Requirements

### Requirement: Read when the page is bound
The browser SHALL read every storage signal when the first binding that
reads it is bound, before deferred or lazy shards load. Every
binding that reads one SHALL write on its first run, text, attributes,
classes and styles alike, save a value that none of the options of a
`select` holds: that SHALL NOT be written into the `select` as the page starts,
so an option the browser restored or the visitor chose stays, while the
binding's `value` attribute is written (`browser-runtime`, "Form field bindings
start from the signal"). After each page is bound the runtime SHALL
set `data-templstack-stored` on `<html>`.

#### Scenario: No flash after bind
- **WHEN** the stored value differs from `initial` and the page is bound
- **THEN** every binding reading the signal already shows the stored value, and `<html>` carries `data-templstack-stored`

#### Scenario: Deferred shard
- **WHEN** a shard placed with `Defer` takes the signal as an argument
- **THEN** its first request carries the stored value

#### Scenario: A stored value no option holds
- **WHEN** a select's `value` is bound one way to a storage signal whose stored value `z` none of its options holds, and the page is bound
- **THEN** the select keeps the option the server's page shows and its `value` attribute holds `z` (`browser` `boundSelect.test.mjs`, "as the page starts, a select bound one way whose options hold none of the value is left alone"; `browser/e2e` `TestBoundSelectKeepsItsSignalInTheBrowser`, cases `oneWayStored`, `oneWayStoredMarked`)
