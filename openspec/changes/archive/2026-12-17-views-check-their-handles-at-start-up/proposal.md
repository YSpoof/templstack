# Proposal

## Why

A generated `init` registered a page's view with its handles, procedures,
resources, streams and forms, read from the package's variables at that moment.
A handle whose declaration reads another variable that an `init` assigns
(`ui.Refreshes(&list)`, `list` set in a later file's `init`, or in a file whose
name sorts after the generated one) was read before that assignment: the view
named a shard that did not exist yet, or a handle that was never created passed
unnoticed. The same held for the registry of the handles of other packages
(`RegisterHandles`), which stored the values.

## What Changes

- `gen.RegisterView(key, source, reads, names, handles)` takes the handles'
  variables as written (`names`) and a function that returns them; nothing is
  read in `init`. The payload of the handles and the names of the forms among
  them are computed once, at the view's first use.
- `RegisterHandles` records a pointer to each handle's variable, and
  `gen.Handle` reads the variable at each call.
- `ui.Assets()` checks every registered view once every package's `init` ran,
  when a tree's `Handler` builds its parts, and panics naming the view and the
  handle: one never created (a procedure, a stream, a shard, a resource or a
  form of no name), or one the wire format cannot write.
- The pages coherence suite's identity rule changes: every identity the server
  lists is the view's, and an identity only the view takes is one nothing the
  view wrote shows; a counter one apart in either direction is still caught.

## Capabilities

### Modified Capabilities

- `page-views`: a view's handles are read at first use and checked at
  start-up; the pages coherence suite's identity rule.

## Out of scope

A check when the code is generated. A server event is no handle: the generator
writes its name in the view.
