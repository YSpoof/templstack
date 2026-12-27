## Why

Low findings of the audit, built. The browser's row name wrote `Items.1000.Price`
where the server panics. A named element of the markup could turn the recovery
reload off. A value or type written with character references was compared as
written (a box with `value="R&amp;D"` came back unchecked). A password path of
the build target was registered without anything withheld. An empty generated
file a crash left broke the run or `go build`.

## What Changes

- **BREAKING**: a form's `Name` in the browser panics for a row index outside 0
  to 999, as the server's does; applications regenerate. Whether the path is a
  row's field is still checked by the generator (constants) and the server only.
- `recover.js` reads the document's members from its prototypes.
- A constant attribute value and an input's `type` are read as the browser
  decodes them.
- A password path of the build target is registered and its input type's values
  withheld wherever the input stands, with one note that names `ui.Sensitive`.
- An empty generated file is written over, or removed where none is written.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `forms`: MODIFIED "Row names in templates", "What a hand-written input
  registers and withholds", "The notes about hand-written password inputs say
  first what a visitor sees"; ADDED "A constant value and input type are read as
  the browser decodes them", "A password path of the build target withholds its
  values".
- `expression-translation`: MODIFIED "The server's Go holds no value of a
  build-target constant".
- `browser-runtime`: MODIFIED "A runtime that fails to load reloads once".
- `templ-integration`: MODIFIED "Stale generated files", "Stray
  generated-looking files are ordinary Go".
- `routing`: MODIFIED "Links file written with the tree", "A hand-written file
  at a name the generator writes is refused".
- `styles`: MODIFIED "Stale stylesheet files removed".
- `reactive-structure`: MODIFIED "Forms fingerprints checked at start-up".

## Impact

`browser/expr.js`, `browser/recover.js`, `internal/transpile`,
`internal/templgen`, `cmd/templstack`. Generated files that call a form's `Name`
in the browser change.
