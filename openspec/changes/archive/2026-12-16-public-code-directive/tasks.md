## 1. Code requests

- [x] 1.1 `ui.CodeRequest`, sharing `codeAddress` with the handler's routing; tests of every framework path

## 2. Public-code middleware

- [x] 2.1 `link.Middleware.PublicCode`, `gen.PublicCodeChain`, `codeGroupOf` for grouping and the render rule
- [x] 2.2 Fixture tree `ui/internal/codetest/open`: secrecy, no module for the root, byte comparison with the tree without root middleware, what a middleware sees
- [x] 2.3 Generator: the word, the refusal below a guard, `PublicCodeChain` emitted; goldens and error cases

## 3. Docs and example

- [x] 3.1 `docs/middleware.md`: the word, `ui.CodeRequest`, refusals, cache headers, what a middleware sees
- [x] 3.2 `examples/middleware`: root logger marked `publiccode`; test and e2e counts updated
