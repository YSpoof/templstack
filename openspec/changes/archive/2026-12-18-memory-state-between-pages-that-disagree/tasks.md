# Tasks

- [x] 1.1 A value equal to the setting page's initial is kept: another page of another initial shows it; a value never set leaves each page its own initial: `browser/test/memoryKept.test.mjs` (the first two tests)
- [x] 1.2 A declaration of another type reads its own initial, and its first `Set` replaces the entry: `memoryKept.test.mjs` (the third test)
- [x] 1.3 A value longer than the storage limit survives a region swap and a body swap, and reports nothing: `memoryKept.test.mjs` (the last test), `browser/test/memoryState.more.test.mjs` (the limit test)
- [x] 1.4 A struct, a slice and a Derived over Memory follow a region swap and a body swap; a Derived in a view follows across view navigations: `memoryState.more.test.mjs`
- [x] 1.5 Two windows do not share a value: `memoryState.more.test.mjs`
- [x] 1.6 A signal only a page declares keeps its value when the browser navigates away and back, by region and by body: `memoryState.more.test.mjs`
- [x] 1.7 The development check after a view navigation reports a real difference in a region that reads no Memory: `memoryState.more.test.mjs`
- [x] 2.1 Declarations of one key in a render agree by value (struct fields, slice elements, nil and empty slice), disagree on another field, element or type; types outside the reactive vocabulary and an empty key panic: `rx` `TestMemoryDeclarationsAgree` (`rx/storagememory_test.go`)
- [x] 2.2 The constant-key rule at generation: the empty key, a named constant, a constant expression, 65 bytes, another case of `templstack` are errors; 64 bytes, `"lead:"+id` and a variable are not: `internal/templgen` `TestMemoryKeyRuleConstants` (`memorykeysmore_test.go`)
- [x] 2.3 A csr=false page refuses Memory, also in a component and with its handler, as the storage kinds: `internal/templgen` `TestNoRuntimeRefusedMemory` (`memorynojs_test.go`)
- [x] 3.1 `docs/storedstate.md`; `openspec validate --all --strict`
