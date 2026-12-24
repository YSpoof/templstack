## 1. Where the warnings are not said

- [x] 1.1 A `csr=false` page gets none of the three; a page with the runtime, a layout and an error page get them, as does a `csr=false` page another page of the package places (`internal/templgen` `TestReadOnceOnPages`)
- [x] 1.2 An unexported component that a `csr=false` page places, and only such functions do, gets none; one also placed elsewhere, placed by no such page (in a cycle too), used as a value or exported keeps them (`internal/templgen` `TestReadOnceInComponents`)
- [x] 1.3 The generated route handler's call of a page is no use of it (`cmd/templstack` `TestNoReadOnceWarningWithoutRuntime`); a hand-written file of its name counts (`internal/templgen` `TestReadOnceHandWrittenRouteFile`)
- [x] 1.4 A method component, a shard's component and one shared with a layout or an error page keep them; a generic component is one function (`internal/templgen` `TestReadOnceSharedComponents`)

## 2. The text

- [x] 2.1 In a component, a layout and a `csr=false` page placed elsewhere each warning ends with its clause; a page with the runtime and an error page keep the old text (`internal/templgen` `TestReadOnceOnPages`, `TestReadOnceInComponents`)
- [x] 2.2 The pinned texts carry the clause (`internal/templgen` `TestFormReadAsArgument`, `TestWarnings`, `TestComponentReads`, `TestStaleDeclarations`)

## 3. Docs

- [x] 3.1 `docs/forms.md`, `docs/reactivity.md`, `docs/resources.md` and `docs/pageviews.md` (the comments and attributes a `csr=false` page's bytes keep): no test, read against the code
