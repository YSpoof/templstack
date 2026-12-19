# Tasks

- [x] 1.1 Literals of one value translate to one text, the fields in the type's order: keyed in other orders, positional, partial, nested, in a slice (`internal/transpile` `TestLiteralSpelling`, `TestCompositeSources` `keyedLiteral`)
- [x] 1.2 Elements that run code keep source order: two through a function called in place, one moved alone (`TestLiteralCallOrder`); the values and panics are Go's (`TestLiteralsRun` `LiteralCalls`, `LiteralOrder`)
- [x] 1.3 A handle and a direct call of one key whose literals list the fields in another order agree (`internal/templgen` `TestStoredAgreementFieldOrder`)
- [x] 1.4 The browser carries a storage signal's initial in its type's order, and a struct island argument in its object's key order, which the translator now makes the type's (`browser/test/blockIsland.order.test.mjs`)
- [x] 2.1 A direct call's key error names the part of the rule it breaks (`TestMemoryKeyRuleConstants`, `TestMemoryKeyRule`, `TestErrors/storage`)
- [x] 2.2 A handle's key error says whether the key is no constant or which part of the rule it breaks (`TestErrors/storedkey`)
- [x] 3.1 Every tree and golden generated again: only the order of keys in object literals changed; the coherence suites, which compare the server's and the browser's bytes, stay green
