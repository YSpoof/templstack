## 1. One compression at a time

- [x] 1.1 One lock and one reused compressor for every compression; each module compressed once under parallel first requests, answered as a serial run answers it (`ui` `TestCompressionsRunOneAtATime`)
- [x] 1.2 The reused compressor writes what a fresh one does and keeps no spare capacity (`ui` `TestCompressedAsAFreshWriterDoes`); one writer serves all modules (`ui` `TestCompressionsShareAWriter`)

## 2. Modules from the embedded bytes

- [x] 2.1 No uncompressed copy of the modules stays on the heap (`ui` `TestAssetsKeepNoCopyOfTheModules`, not run under the race detector)
- [x] 2.2 Every module answered as its bytes held in memory are: whole, `HEAD`, ranges, validators (`ui` `TestEmbeddedAssetsAnswerAsHeldBytes`)

## 3. Docs

- [x] 3.1 `docs/reference.md` (memory use of the framework's files): no test, read against the code
