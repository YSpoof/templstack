# Proposal

## Why

- The translator wrote a struct literal's fields in source order:
  `Point{X: 1, Y: 2}` and `Point{Y: 2, X: 1}`, one value, were two texts.
  The generator compares the text of the initial values of a storage key's
  declarations, so two declarations that agree in Go were a generation
  error (`Memory key "…" declared here with another type or initial value`).
- A struct passed to an island as a plain argument is written into the
  island's comment in its object's key order (`browser/blockIsland.js`
  `entryOf`, `encodeArgument`); the server writes the type's field order, so
  a literal written out of order rendered other bytes in the browser.
- A handle's key outside the storage key rule was reported as "not a
  constant string by the storage key rule", also for a constant; the direct
  call's error named the rule, not what broke it.

## What Changes

- A struct literal is written with every field in the order of its type, a
  field left out as its zero value, at any depth: literals of one value are
  one text, as the server encodes it.
- Go runs a literal's elements in source order: when two elements that call
  a function or may panic would change places, the elements are passed in
  source order to a function called in place that builds the object. One
  such element moves alone; the others run nothing that can be seen.
- One message builder for the key of a direct call and of a handle: the
  rule, then the part the key breaks (empty, too long, its first character,
  a character outside the set, the prefix `templstack`); a handle's key
  that is no constant says so.
- No browser file changes: the browser encodes a signal's value by its type
  (`wire.js` `encodeValue`), compares values with sorted keys (`reactive.js`
  `sameValue`, `signalTable.js` `keyOf`) and structs key by key
  (`expr.js` `equal`).

## Capabilities

### New Capabilities

### Modified Capabilities

- `expression-translation`: one requirement added.
- `storage-signals`: one requirement added.

## Impact

Generated views change wherever a literal was written out of its type's
order; every tree and golden is generated again. Messages of the key rule
end with the part the key breaks.
