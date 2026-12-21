# Tasks

## 1. A root named main is guarded in either order

- [x] 1.1 The chain registered as `main` guards a procedure, a form, a resource and an expression table created by the root's code named by its import path, when the chain registers before the tree (`ui` `TestMainRootChainEitherOrder`, the case `chainFirst`, the rows `procedure`, `form`, `resource` and `table`)
- [x] 1.2 The same when the tree registers before the chain, including the item created before the root's path is recorded (`ui` `TestMainRootChainEitherOrder`, the case `treeFirst`)
- [x] 1.3 An item created by code of a package below the root with no chain of its own, and one created by frames naming both `main` and the import path, are behind the root's chain in both orders (`ui` `TestMainRootChainEitherOrder`, the rows `x.below` and `both`)
- [x] 1.4 The root's expression table is in the code module of `main` and not in `exprs.js`, in both orders (`ui` `TestMainRootChainEitherOrder`)
- [x] 1.5 The root `main` of `examples/gate` guards its resources, its procedure and its public page's code module (`examples/gate` `TestResourcesRefuseAnonymous`, `TestPublicPageModes`)

## 2. Docs

- [x] 2.1 `docs/middleware.md`, the paragraph on attribution ("A test binary names a root package `main` by its import path"), says the same: no test, read against the code
