# Spec Delta

## ADDED Requirements

### Requirement: Debug module loaded only in development
The runtime SHALL load `debug.js` only for a `data-ts-debug` marker with the
page's token on a page that announces development mode, and SHALL ignore
the marker otherwise.

#### Scenario: Forged marker on a production page
- **WHEN** a page without development mode carries `data-ts-debug` with or without the token
- **THEN** `debug.js` is not loaded and the element stays empty

### Requirement: Debug list content
The list SHALL show one line per signal and derived value the page holds,
`ID TYPE = VALUE`, in identity order, with values as text, and SHALL be
rewritten when a value changes; identities added later, and entries
replaced under a known identity, SHALL appear within a second.

#### Scenario: Value as text
- **WHEN** a string signal holds `<b>x</b>`
- **THEN** the list shows the quoted text `"<b>x</b>"` and no element is created
