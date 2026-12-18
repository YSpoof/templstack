# Proposal

## Why

A migration of a large application met four refusals the generator and the
runtime made without a reason: a custom property written in camel case
(`--cardId`), a shard another package of the module exports, a row's key
computed through a local of its component, and an `-explain=all` that left
the components inside a stopped call's arguments and children unlisted.

## What Changes

- A style's custom property name is `--` followed by ASCII letters of
  either case, digits, hyphens and underscores, written and set with its
  case kept, in the Go render, the generator and the browser, by the one
  shared table.
- A view places a shard that another package of the module exports
  (`Component`, `Defer`, `Lazy`), reading its declaration there; a
  declaration it cannot read stops the view with a message that names the
  package.
- A row's key may read the locals a component declares at its top level
  from parameters and constants; a local from state or assigned twice stops
  the block with its own message.
- `-explain=all` follows the arguments and children of a call that stops,
  also those of a `//templstack:server` component.

## Capabilities

### Modified Capabilities

- `client-reactivity`: "Style property names".
- `page-views`: "A shard declared in init is read among the init's
  statements", "Explain lists every stop".
- `reactive-structure`: "State in a component of a row".

## Impact

`internal/render/css.go`, `rx/ref/toggle.go`, `browser/bind.js`,
`browser/style.js`, `internal/templgen/blockisland.go`, `shardinit.go`,
`rowkeylocals.go`, `blockcalls.go`.
