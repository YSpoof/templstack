# Design

## Context

See proposal.md for the motivation. Today the procedure object a handler
captures is made per owner (`browser/procedure.js` `procedure`), and the
owner of a handler inside a shard is the shard's content owner, which
`replace` (`browser/runtime.js`) disposes before the morph. The call's
`halted` check then rejects the awaiting handler with `disposed`, which
`reportFailure` swallows: the abandon. A second call through the same object
is refused at once. `ui.After` timers are held by the binding's owner
(`browser/device.js` `timersOf`), so they go with the content too.

Signals of a shard's scope already keep their object across renders
(`browser/wire.js` `declareSignal`: an existing identity is reused and the
server's value set into it; a new object only when the type changed or it is
or was a storage declaration). Refs resolve by identity at each method call
(`browser/refs.js`). So a continuation is mostly right already; only three
things are owner-bound by construction: the call's abort, the `ui.After`
holder, and refs (for correctness).

## Goals / Non-Goals

**Goals:** a handler's run belongs to its page; its `ui.After` timers too;
refs of a run reach their own element or nothing. Effects, restarting
triggers and streams keep today's rule. No wire, marker, generator or
server change.

**Non-Goals:** keyed shard state. Shard state identities follow render
order: a continuation in an unkeyed row that shifted writes the state now at
its old identity. Documented, with the remedy (key the rows, keep a row's
state in a `BindAt` row).

## Decisions

- A run's life. Handlers and the triggers `mount`, `flash`, `failure` are
  bound with `life` = the page's owner (`ctx.page`); everything else keeps
  `life` = its owner. The procedure object is per owner and life; a call's
  abort follows its life; failure and flash announcements, quiet owners and
  lasting (leave) calls keep using the owner. Alternative rejected:
  rebinding captures by identity (signals and refs resolve by identity
  already; a suspended async function cannot be rebound).
- `ui.After` holders of a continuing run are made with the page as owner.
  A holder registers its cleanup with its owner only while a timer is
  pending and forgets it once none is, so a long-lived page keeps nothing of
  bindings whose timers ran.
- Refs are pinned: each owner remembers the element its render bound per
  identity; a ref decoded under that owner acts on that element while it is
  in the page (a keyed row moved keeps it, though its identity now names
  another row's element) and does nothing once it is gone. A flash or
  failure handler, which has an owner of its own, pins to its render's
  owner. An identity the render did not bind (a page ref used from a
  shard's handler) resolves live, as before.
- No guard for unkeyed rows: the hazardous case is a kept, connected element
  repurposed by position, which no element check detects, and identities
  carry no row scope. Documented instead.
- A reactive block re-rendered in the browser binds its content under a
  child owner of the shard or page with `ctx.page` passed through, so its
  handlers take the same path with no extra code.

## Risks / Trade-offs

- Code written against the abandon now runs its continuation (closes a
  dialog, writes a flag) → documented as a behaviour change; examples and
  tests checked.
- Same-site `ui.After` replacement no longer spans renders: the old and new
  binding each keep a timer → accepted; documented.
- A suspended run holds its old render's closure until its call settles →
  bounded by the request's life: no client timeout on procedure fetches, the
  server's write timeout and the page's release (abort) bound it.
