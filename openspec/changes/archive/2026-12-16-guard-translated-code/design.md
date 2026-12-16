# Design

## Context

Build handover: `.templstack/design-guarded-code.md` (option A). Today a tree's
`exprs.js` (`ui/treeserve.go` `exprsOf`) holds every table the tree serves, and
`ui/assets.go` serves it without middleware. Procedures, shards and forms are
already attributed to the chain of the package that created them
(`ui/middleware.go` `guardItem`, `chainFor`), and a placed shard is checked
against the chain the request ran (`checkPlacement`).

## Goals / Non-Goals

**Goals:** a visitor refused by a group's chain gets none of its code; the
browser binds nothing before the code an answer names is loaded; programs
without middleware are byte-identical.

**Non-Goals:** client pages (views, the handover's section "Client pages");
moving shards and forms to the partial-pass rule; hiding `pages.js` patterns.

## Decisions

- **Unit: one module per middleware group**: the innermost chain link with
  middleware of its own (`groupOf`). One authorization per module, one key per
  module. Alternatives (per file, per package, only blocks) in the handover.
- **Attribution**: `registerScript` calls `guardItem` as procedures do; a table
  registered again keeps its first record, as `trees.add` does for tables. The
  template file's name for messages comes from the caller's stack frame
  (`runtime.Frame.File` of the generated `init`), so the generated files and
  `gen.RegisterScript` stay unchanged.
- **Cache invalidation**: `addChain` bumps an atomic `chainsVersion`, read by
  the tree's code cache next to `trees.version`. Not `trees.version` itself:
  `addChain` holds `guards`, and the code cache reads chains after `trees.mu`,
  so taking `trees.mu` there would invert the lock order.
- **Serving**: `serveChain` (no redirect translation: an import refuses a
  redirect or HTML anyway). Method checked before the chain, as files are.
  `Cache-Control: private, no-cache`, a chain's `no-store` kept; never
  `immutable`, so a shared browser profile cannot read it from the HTTP cache
  without the chain.
- **Rule**: `compose` records in the request's context the middleware passed
  so far (`passedKey`) before each middleware and the whole list in the
  innermost handler. `scriptServedHere` fails when the group's flattened chain
  is not a prefix of it, else records the module in the render
  (`rc.UseCode`). The hook keeps its signature: `rx/ref` is unchanged.
- **Table member `m`**: sorted, deduplicated names; `tableComment` writes the
  comment also with only `m`. `ShownTable` includes it, so a shard answer's
  digest covers what it loads.
- **Preload links**: `Scripts` writes, in a page render outside navigation, a
  comment placeholder made of the reversed token; `renderPage` replaces it
  after `finishHead` with the links. Comments do not count in the head digest,
  so `finishHead` is unchanged.
- **Runtime**: `browser/code.js` keeps one loader per document (the table
  object every `ctx.table` shares, merged into); `codeNames(nodes, token)` in
  `signalTable.js` reads `m` of the render's table without taking it;
  `parseTable` checks `m`. Start-up loads `exprs.js` and the modules in
  parallel; navigation loads after parsing and before the swap (`parseReady`,
  for prepare and refresh); a shard answer parses once more to read its table
  and loads before the hold, the view transition and the replace, checking
  supersession after the wait.
- **Prefetch**: the fetched pages hold text, not parsed documents, so a
  prefetched page's code loads when the page is used, before the swap: one
  more round trip on the first entry into a section per document, not
  hidden by the prefetch (handover asked to verify; it stores text).
- **BUILD**: each tree's `treeFile` gains a content hash of its modules,
  hashed only when not empty, so BUILD is unchanged without middleware.

## Risks / Trade-offs

- [Existing programs render a guarded component outside its chain] → message
  names file, package and fix; every example and integration program is run.
- [Middleware runs for code fetches; a path allowlist in the root middleware
  leaves the sign-in page unbound] → documented; examples decide by visitor.
- [A module name is a hash of a package path: a guess of a package path can be
  confirmed (404 against the chain's answer)] → accepted, as `pages.js`
  patterns are public; documented.
- [A shard answer is parsed twice] → small; one reader of the table.

## Migration Plan

Release note: the render failure and its fix; middleware sees
`/_templstack/runtime-HASH/code-ID.js` requests.
