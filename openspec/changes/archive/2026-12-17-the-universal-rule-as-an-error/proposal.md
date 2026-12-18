# Proposal

## Why

A page's view renders in the browser what the server renders, but only for the
pages whose view the generator can build: a page that stops (it reads a package
variable, the request through `ctx`, assigns in a `{{ }}` statement, calls a
component that does any of these) or is written in Go silently stayed on the
server. The application learned of it only through `templstack generate
-explain`. The repository's goal is that every page renders alike on both sides
(the universal rule); a page that does not must say so, with the mark
`//templstack:server`, instead of being left behind unnoticed.

## What Changes

- A page of a route tree in the default mode that stops, or is written in Go,
  and carries no `//templstack:server` (on itself or above its package clause)
  is a violation of the universal rule. Marked pages, `ssr=false` and
  `csr=false` pages are exempt; a page whose only stops are defects of the view
  builder warns instead.
- `templstack generate` reports each violation as an error: one line at the
  page, one per stop (at most three), then, once the run is over, a summary by
  class, the components that keep the most pages on the server and the way out.
  The exit status is 1 and the violating tree is not written.
- The rule is enforced when the repository's switch is on (`universalRule`
  in `cmd/templstack/violations.go`); the switch is on: the repository's
  examples and fixtures are universal or marked. The specification describes the enforced behaviour. Off, the
  violations are counted (`-explain`) and marked (`-mark`) only, and the stale
  mark warnings are not written.
- `//templstack:server` takes words after it, its reason. A mark that keeps on
  the server a page the browser renders as the server does warns: with the
  reason `todo:` and with no reason as stale, with another reason not at all.
- `templstack generate -mark` writes `//templstack:server todo: CLASSES` above
  each violating page and generates again; a marked page generates what the
  stopped page generated, but for the comment.
- A package mark that keeps a page written in Go, which has no mark of its own,
  is not stale: the generator cannot check that page.
- A row's own state is classed `rowState`, before the broader `declared`.
- `-explain` counts the pages marked `//templstack:server` and the pages that
  are not universal; `-explain=all` and its JSON carry the reason.
- Collecting the stops of a stopped or a marked page changes no generated
  byte.

## Capabilities

### New Capabilities

- `universal-rule`: what a violation is, the error's form, the marks and their
  reasons, the stale-mark warnings, `generate -mark`, and the explanation's
  counts.

### Modified Capabilities

- `routing`: `//templstack:server` takes a reason; its misplacement message.
- `page-views`: `-explain` and `-explain=all` count and show the marked pages
  and their reasons.

## Out of scope

Blocks that stop in a marked page, a layout, an error page or a shard stay
warnings. Layouts and error pages are exempt. A mark on a component gets no
stale check. Turning the switch on for the repository's examples.
