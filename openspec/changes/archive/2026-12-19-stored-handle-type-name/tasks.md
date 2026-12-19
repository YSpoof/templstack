# Tasks

- [x] 1.1 `rx` exports `StoredHandle`, `NewMemoryState`, `NewLocalState` and `NewSessionState`, and no `Stored`, `NewMemory`, `NewLocal` or `NewSession` (`rx` `TestExportedNames`)
- [x] 1.2 A constructor panics under its new name (`rx` `TestStoredConstructorChecks`, `TestStoredConstructorKeyShapes`); a zero `StoredHandle` panics at `Use` (`TestStoredZeroValue`)
- [x] 2.1 The generator reports a declaration of each new name, and of none of the old ones, as a dot-import collision (`internal/templgen` `TestCollisionNames`, `TestErrors/collisionnames`)
- [x] 2.2 The generator reads handles made by the new constructors, and its messages name them and the type (`internal/templgen` `TestSharedStateViews`, `TestStoredHandleReads`, `TestErrors/storedclash`, `TestErrors/storedinitial`, `TestErrors/storedkey`)
- [x] 3.1 The coherence tree declares its handles with the new constructors and generates unchanged otherwise (`internal/coherence`)
- [x] 3.2 `docs/templates.md`, `docs/storedstate.md`, `docs/layouts.md` and `docs/reference.md` name the new names
