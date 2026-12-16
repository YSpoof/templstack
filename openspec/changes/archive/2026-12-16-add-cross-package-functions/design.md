# Design

## Context

Package functions are translated from the page package's own syntax
(`internal/transpile/funcs.go`): `declOf` finds a declaration among the
package's files, `define` writes `const name = (...) => body;` inline in
each expression. Imported packages are checked by `internal/gosrc` with
`IgnoreFuncBodies` and without `Info`, so no body of another package is at
hand.

## Goals / Non-Goals

**Goals:** a helper package of the application's module, called from pages
of several packages, under the rules of a local function; no change to the
output of any existing page; positions an author can open.

**Non-Goals:** a shared JavaScript module per helper; other modules (their
source and version are not the application's); the framework's own
packages; methods and function values.

## Decisions

1. **`Loader.Source(pkg)`** parses the package's directory again, with the
   files `Provide` gave, and checks it with bodies and a full `Info`; its
   imports go through the loader's importer, so every imported type keeps
   the identity the page sees. It is memoized per directory and dropped by
   `Provide` with the cached import. It runs only for a package a translated
   call reaches, and the implicit pass gives the resolver only to a plain
   expression that reads state: one that reads none, or in a shard only
   signal arguments, stays server-rendered as before, so no existing page
   changes and no package is read for nothing. Handlers and explicit
   reactive constructs always get it. Rejected: keeping bodies for every
   import (cost on every check).
2. **`transpile.Sources(resolve)`** gives the translator a function from a
   package to its `Info` and files. The callee of another package is mapped
   to the re-checked package's object by name, so a function reached
   directly and through another has one identity for the recursion chain
   and the set of defined functions. While a body is translated the
   translator's `info` and `files` are the callee's package's.
3. **The resolver** lives in `internal/templgen`: a package whose import
   path is under the module's path, checked first, and whose directory's
   nearest `go.mod` is the page package's (`gosrc.Loader.Dir`): a nested
   module is built at its required version, a vendored copy is another
   module; and that is not one of the framework's packages. Otherwise the
   call gets today's message. The
   framework's packages are `github.com/yspoof/templstack` and its packages,
   except those under `examples/` and `testdata` directories, which are
   applications and fixtures.
4. **Naming:** `fresh(pkgName + "$" + Fn)`; `$` cannot appear in a Go name.
5. **Places:** `places()` prints a file outside the page's directory
   relative to the module's root.

## Risks / Trade-offs

- A helper's own named types have a second identity in the re-checked
  package. The translator works on underlying types, so the output does not
  depend on it.
- A helper reached by many expressions is copied into each, as a local one
  is; output grows with use, not with the number of helpers.
- Everything a call reaches, unexported functions and constants of any
  package included, is public in the page's JavaScript.
- The loader still resolves a nested module's import path to the source
  beside it for type-checking; only translation refuses it.
