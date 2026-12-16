# Proposal

## Why

A struct counted as read whole when any argument of any call inside a
handler or effect marker had its type: a state value of the same type, a
builtin's argument or an effect's computed expression let a block publish
fields it never showed.

## What Changes

- Only a value of the block itself handed counts: a capture that is not
  state, or a range variable or local alias bound from one, handed to a call
  that is not a builtin inside a handler or effect function.

## Capabilities

### Modified Capabilities

- `reactive-structure`: "A block publishes only what it reads".
