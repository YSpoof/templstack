## Why

The final audits of the generator and of the translator found built forms that
crashed `templstack generate`, or that the browser ran differently from the
server, and a mark that the generator and the route tree read differently.
The fixes are built; this change writes their rules.

## What Changes

- A block or view stops at `@` of a callee that is no declared function and at
  `templ.KV` fed by one call (the generator crashed), and at a computed
  attribute name (it was written braces and all).
- **BREAKING** A block or view stops at a range that assigns variables declared
  before it, at a binding's option that is not `rx.Lazy` or `rx.Debounce` of a
  constant, and at a `<template>` that has or may have `shadowrootmode`.
- A constant row key's character references are decoded.
- A marker, `State`, `LiveState` or a declaration of URL state, a snapshot or a
  storage signal whose arguments one call supplies is an error of generation.
- **BREAKING** Binding options the server refuses at every render are errors of
  generation.
- **BREAKING** A constant whose value depends on the build target is refused
  where the browser would hold it.
- A misspelled `//templstack:static` before a structure is an error; the mark
  may carry a reason and holds across comments.
- **BREAKING** A block that would render a marked structure stops.
- **BREAKING** The constants the generator folds are refused when they depend
  on the build target, and the server's Go holds no value of one.
- The cut of a document reads an `svg` or `math` as markup, so an icon no
  longer hides the rest of the page.
- `ui/uitest` reads the script elements of the runtime the page runs.
- An empty or CR LF `forms_templstack.go` counts as generated.
- A `:=` beside a blank in a loop's initializer translates to JavaScript that
  loads.
- **BREAKING** A promoted method whose embedded field does not travel is
  refused, naming the field.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `reactive-structure`: MODIFIED "Component values", "Opt-out", "Forms
  fingerprints checked at start-up"; ADDED the stops of an assigning range,
  `templ.KV` fed by one call, a binding's option, a declared shadow root and a
  computed attribute name, and the decoded constant row key.
- `templ-integration`: MODIFIED "Binding options", "A value read once is not
  warned where the browser renders nothing"; ADDED "A marker's arguments are
  written in its call", "What the generator does with a mark it reads".
- `expression-translation`: MODIFIED "Promoted methods", "Several values in one
  assignment, min and max"; ADDED "A constant of the build target is refused
  where its JavaScript is kept".
- `reactive-expressions`: MODIFIED "Constant expressions".
- `page-rendering`: ADDED "The cut of a document reads an svg or a math as
  markup".
- `test-helpers`: MODIFIED "What a page announces is read from the runtime's
  script elements".

## Impact

`internal/templgen`, `internal/transpile`, `internal/render`. Applications regenerate; one that
used a form now refused writes `:=`, the binding's option inline, each argument
of a call, `int` for the field, a value from a variable for a constant of the
target, or keeps the markup outside the block. No change of the runtime.
