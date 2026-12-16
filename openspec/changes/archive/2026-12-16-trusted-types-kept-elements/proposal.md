# Proposal

## Why

Writing an inline event handler attribute (`onclick="..."`) is a Trusted
Types sink (TrustedScript), which the runtime's `templstack` policy does not
cover. Under `require-trusted-types-for 'script'` a kept element whose
handler changed (templ's `onclick={ templ.JSFuncCall(...) }` on unkeyed rows
after a delete) made the shard update throw and replace the whole content,
losing focus and typed text, with a violation on every update. A navigation
in place wrote the `html` element's attributes without comparing them, so
`<html onkeydown="...">` threw on every navigation, after the head was
already swapped.

## What Changes

- An element whose response adds or changes an inline handler is not kept:
  the response's element replaces it. One that only loses a handler is kept
  and the attribute removed (no sink).
- A navigation writes only the `html` attributes that differ and never a
  handler; a destination whose `html` element has other handlers loads as a
  document, decided before the swap.

## Capabilities

### New Capabilities

### Modified Capabilities

- `shards`: new requirement "Elements whose inline handler changes".
- `client-navigation`: "Attributes of the html element" writes what differs
  and leaves handlers out; new requirement "Inline handlers of the html
  element".
