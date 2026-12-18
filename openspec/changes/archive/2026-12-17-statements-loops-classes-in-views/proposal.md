# Proposal

## Why

`template-statements-and-loops` gave the translator entries for the
statements a template writes at its own level, but the generator did not use
them: a block or a page's view that held a `{{ }}` statement other than a
declaration, a loop other than a range over a slice, an initializer on an
`if` or a `switch`, or a `class={ ... }` stayed on the server. Such
constructs are everyday templ.

## What Changes

- `{{ }}` statements in a block's body or a page's view go through
  `transpile.Statements`; the locals they declare or assign are the
  builder's, scoped as Go scopes them, and are `let` when a statement
  assigns them after the declaration, else `const`.
- The initializers of `if`, `else if` and `switch` nodes are written inside
  a JavaScript block around their chain, scoping their locals as Go does.
- `for range n`, `for i := range n`, `for cond` and the three-clause `for`
  build; they are never a list of rows: when what they read changes, the
  whole block renders again. The operand of a range is evaluated once.
- `class={ ... }` of strings, `[]string`, `templ.KV(string, bool)` and
  `templ.Classes(...)` builds through `b.cls`, which writes the whole
  attribute as templ does; any other item stops the block with what to write
  instead; `style={ ... }` stays a stop with what to write instead.
- `Keep` builds in a page's view as in a block: the kept element is the same node after a server navigation and after one the browser renders.
- The analyses see statements: a field read in a statement counts as read by
  the publicity check; a page's read whose argument is a local that a
  statement assigns after its declaration has no known arguments before
  rendering, so its view navigates through the server.
- `templstack generate -explain` says that a page of a slash tree has a view
  whose navigation goes through the server, naming the slash.

## Capabilities

### Modified Capabilities

- `reactive-structure`: added requirements for statements, initializers,
  loops and `class`; the stops with their messages.
- `page-views`: statements and loops in a view, `Keep`, the reads that
  statements assign, the verdict of a slash tree's page.

## Out of scope

Type switches, `fallthrough`, a range over a map, string, channel or function,
a `style={ ... }` written as templ writes it, a statement's call for its
effect, and statements outside a block or a page's view.
