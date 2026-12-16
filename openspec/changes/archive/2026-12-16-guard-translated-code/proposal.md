# Proposal

## Why

The translated JavaScript of every page of a route tree (handler bodies,
reactive expressions, the package functions they reach and the constants they
read) is one public file, `exprs.js`: a visitor that a section's middleware
refuses can still download that section's code, its messages, internal paths
and business rules. Middleware should decide who receives a section's code as
it decides who receives its pages, calls and shards.

## What Changes

- The expression tables of a tree are split by middleware group: the innermost
  directory with `//templstack:middleware` at or above the table's package.
  Tables of no group stay in `exprs.js`, public, loaded at start-up as today.
- Each group's tables form one code module,
  `/_templstack/runtime-HASH/code-ID.js` (ID: 24 hexadecimal digits of the
  SHA-256 of the group's package path), served only through that group's whole
  middleware chain, with `Cache-Control: private, no-cache` (a `no-store` the
  middleware set is kept), never listed by the service worker.
- A page or shard answer names the code modules its render used in its signal
  table (`"m":[...]`); a page's head gets a `modulepreload` link per module
  (not in a navigation answer; the head digest is unchanged). The runtime
  loads the modules before it binds: at start-up, before a navigation's swap
  (also a refresh of the page), before a shard answer replaces content.
- **BREAKING**: a render that writes a marker of a guarded table on a request
  that has not passed that table's middleware fails (500, logged, with a
  message naming the template file, the package and the fix), as a guarded
  shard does. A page that a middleware renders to refuse counts the
  middleware before it as passed, so it may use the code of the layouts
  above.
- The build value covers the code modules; the warning for a missing program
  digest also covers a program with code modules.
- Middleware runs for every fetch and revalidation of a code module.
- Programs without route trees and trees without middleware: unchanged.

## Capabilities

### New Capabilities
- `guarded-code`: which code a visitor receives per middleware group, how a
  code module is served, the render rule, and how the browser loads a
  section's code before it binds.

### Modified Capabilities
- `tree-isolation`: a tree's `exprs.js` holds only the tables behind no
  middleware; the build value and its warning cover code modules.
- `routing`: the browser files are outside middleware, except a section's code
  module.

## Impact

- Go: `ui` (new `code.go`; `assets.go`, `treeserve.go`, `tree.go`,
  `middleware.go`, `build.go`, `render.go`), `internal/render` (`table.go`,
  `context.go`).
- Browser: new `code.js`; `signalTable.js` (`m` member, `codeNames`),
  `runtime.js` (boot, shard answers), `navigatePage.js` (navigation and
  refresh).
- Docs: middleware, security, trees, navigation; example `examples/middleware`.
- No new dependency.
