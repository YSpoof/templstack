# Proposal

## Why

Four shapes that applications write kept a page on the server, or its
navigations, although the browser can render them: a window handler of a server
event (`on.Window(on.Event(toast, ...))`, the handle, not a string, as the name),
a shard or an event the declaration of which is set in a `func init` among other
statements (the shape a declaration takes when its component or a procedure's
options refer to it), a component that reads a resource and that a page renders
at page level (its reads were left out of the page's reads, so every navigation
to the page went through the server), and a server-marked component of another
package, for which the hint named a variable that the caller cannot write.

## What Changes

- A view and a block write a window handler of a server event as the server
  writes it, the marker option `server` among its options; the name is read
  from a constant, or from the handle's declaration. A handle whose name the
  generator cannot read stops with its own message (class `eventName`).
- A shard or an event assigned in a `func init` is read like one assigned in its
  declaration, when the assignment is one of the init's top-level statements and
  its address goes only to the functions of package `ui` that take a
  `ui.Refreshable`. A shard's stop names the part it cannot read: its name, or
  the option.
- The reads of a component that a page renders at page level join the page's
  `reads`, transitively through the components it renders, of its package or of
  another; rendered in a branch, a loop, children or a function literal, passed
  as a value, or reading in a branch of its own or by what only rendering gives,
  the page navigates through the server, and `-explain` says why and where.
- A view's reads warn, once, at the page, of the fields of a result that the
  component's file never reads.
- The island hint for a call of a server-marked component of another package
  declares the shard in the component's package, under an exported name, and
  places it by that handle.

## Capabilities

### Modified Capabilities

- `server-events`: a server event's handle as a window handler's event in a
  view and a block.
- `page-views`: shards declared in init, the reads of components, the island
  hint of another package's server-marked component.

## Out of scope

A server event of another package's variable (its name stays unreadable);
shards and events assigned elsewhere than among an init's top-level statements;
a component's reads in a branch, which only rendering finds.
