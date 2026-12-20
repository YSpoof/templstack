# Proposal

## Why

Three branches merged after the last specification pass, with no change of
their own:

- A page whose `start` throws half way kept the walk's marks held back, so a
  later shard answer's links were never marked; a literal given to `on.*` by
  the name of a local variable counted as a read of a render key, as one
  written inline did not; a back whose effect awaits and then calls `ui.Go`
  was dropped though the Go had begun.
- A ride that took over a change (a wait it ended, a request it aborted, a
  change an earlier ride covered) sent nothing when its entry landed but was
  not shown.
- A constant option `value` with a character reference was read by the
  generator as text, not as the browser reads an attribute, so a legacy
  reference (`&copy=2`) split server mark and control.

## What Changes

- `client-navigation`: "Links to the page on screen": a start that throws half
  way ends its hold on the marks and marks the links of what is bound in a
  `finally`; an error of that marking is logged and the start's own surfaces.
- `url-state`: "Render keys": a literal a call keeps for later (`on.*`, a
  component's) is kept the same by the name of a local variable and makes no
  render key, unless a statement calls it. "Pending writes and navigation": the
  traversal's window is the flush of the waiting write alone; an effect that
  awaits and then calls `ui.Go` takes over and the back is dropped (page and
  address agree); the traversal shows its entry whatever dropping the write
  does.
- `single-flight`: "A ride covers a change of the values it carries": a ride
  covers a change it takes over as one made while it runs, and either shows
  the instance's content for the current values or sends them.
- `client-reactivity`: "An option's value as a bound select reads it": a
  constant `value` is read by the attribute rule for character references.
- `forms`: "The author's selected in a form's select is its initial state":
  the documented limit of a block nested in the select.

## Impact

`browser/runtime.js`, `browser/navigatePage.js`, `browser/shardSend.js`,
`internal/templgen/renderkeys.go`, `internal/templgen/boundselect.go`; docs
`bindings.md`, `formfields.md`. Specs `client-navigation`, `url-state`,
`single-flight`, `client-reactivity`, `forms`. No code in this change.
