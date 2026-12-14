# Design

## Context

Development mode is `TEMPLSTACK_DEV=1`. The server then writes
`data-templstack-dev` on the framework's script element (`ui`), and the
runtime reads it into `ctx.dev`. The runtime keeps the page's signals and
derived values in one map, `ctx.signals`, which the page's shards share.

## Goals / Non-Goals

**Goals:** a list of the page's state with live values, in development
mode, with no effect on production pages.

**Non-Goals:** editing values from the list; history or time travel;
signals the browser does not have (a signal no binding captures never
reaches the browser and is not listed).

## Decisions

### 1. `@debug.Signals()` in package `rx/debug`

A component, written where the list should show: `@debug.Signals()`.
Package `rx` is imported with a dot, so a debug name there would meet the
names of every template package; a package of its own costs one import
line, only where it is used. Rejected: `rx.DebugSignals` (dot import), `ui`
(the application's package, owned elsewhere).

### 2. Development mode on the server

The rule is in one place, `render.Dev` in `internal/render`, which both `ui`
and `rx` import without a cycle: `TEMPLSTACK_DEV` is `1`, read once at
start. `ui` reads `render.Dev` wherever it read its own `devMode`, which is
gone, and `rx/debug` reads it too: one variable, so a test cannot switch one
side and not the other. Tests switch it with `render.SwitchDev(on)`, which
returns the restore function. The host check and `TEMPLSTACK_DEV_HOSTS`
stay in `ui`.
Outside development mode the component writes nothing at all.

### 3. What it renders

`<pre class="templstack-debug" data-ts-debug="TOKEN signals"></pre>`, empty: the
values are the browser's. Placed where the template writes it; the class
lets a stylesheet place it (a fixed corner, a small font).

### 4. The browser: a module loaded on demand

`bind.js` sees `data-ts-debug` with the page's token and, only when the page
announces development mode (`ctx.dev`), imports `./debug.js` dynamically.
Without development mode the marker is ignored: a production page never
loads the module, and a page's data cannot switch it on (no token, no
announcement on the framework's own script). The module is embedded like
the others.

### 5. The list

One line per entry of `ctx.signals`, in identity order (page identities by
number, then shard identities): `ID TYPE = VALUE`, the type as the wire
writes it (`i`, `t`, `[{Title:t,Done:b}]`), `derived` for a derived value.
Values in Go-like text: strings quoted as JSON, ints and floats as `Format`
writes them, `true`/`false`, slices `[a, b]`, structs `{Name: "x", N: 2}`;
a value longer than 500 characters is cut with `…`, never inside a
surrogate pair, and is not turned into text past the cut. Written with
`textContent`, never as HTML. An effect owned by the element's part of the
page reads every listed value, so a change rewrites the list in the same
update; identities added later (a shard's content), and entries a shard
rendered again replaced under a known identity (a derived value redefined,
a signal redeclared with another type), are picked up by a check once a
second that compares the map's entries by identity, which only development
pages run.

## Risks / Trade-offs

- [The list reads every signal, so derived values are computed while it
  shows] → development only.

## Open Questions

1. A fixed overlay instead of a `<pre>` where written: recommend the `<pre>`
   with a class; an overlay needs styles the framework would own.
