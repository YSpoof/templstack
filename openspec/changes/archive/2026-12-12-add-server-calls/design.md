# Design

## Context

Topcoat declares procedures and shards with attributes on functions and
passes reactive expressions as shard arguments. Go has neither attributes nor
a way to put `$(...)` inside a Go call. All decisions here were taken without
the user **(unreviewed)**.

## Goals / Non-Goals

**Goals:** the first server round trips, with no directive: procedures and
shards are typed Go values, so the compiler checks every use. A shard's
content is an ordinary templ component.

**Non-Goals:** page reruns, tracked reads, morphing, non-scalar values,
typed errors.

## Decisions

### 1. Typed values instead of directives

```go
var addTodo = ui.NewProc1("todos.add", func(cx *ui.Cx, text string) int { ... })
var results = ui.NewShard1("hello.results", Results) // templ Results(query Signal[string])
```

`Proc0[R]`..`Proc3[A, B, C, R]` have `Call(args...) R`; `Shard0`..
`Shard3[A, B, C]` have `Component(args...) templ.Component`, placed in a
template with `@results.Component(query)`. A shard's function is an ordinary
templ component; it takes no `cx`, since templ's `ctx` carries the render
context. Go has no variadic type parameters, hence the numbered forms. The
constructor registers the name in a program-wide table at start-up, so the
endpoint finds the function; a duplicate or malformed name, or a parameter
type the shard cannot take, panics there naming the shard and the type.

Shard parameters: scalars and structs as plain values, which the browser
sends back unchanged and the server decodes strictly, and `Signal[T]` for any
type that travels. A slice as a plain argument and a derived value as an
argument are refused at registration: a slice travels inside a signal, and a
derived value has no value of its own to send.

Why not a directive as for pages: the translator must recognize a procedure
call from type information alone, including across packages, and the
generator would have to rewrite functions. A value with a type does both
jobs with no machinery. The cost is a name written by hand.

`Call` on the server panics: handlers never run there.

### 2. A shard depends on the signals it is given

No tracking of reads. The shard renders again when any signal among its
arguments changes; there is no explicit refresh call. A handler that wants a
render again changes a signal passed to the shard, such as a `version`
counter. To depend on something derived, keep it in a signal.
Topcoat's tracked reads need every reactive expression's server evaluation
to be shielded from tracking, which means changing generated code; explicit
arguments need nothing.

### 3. Wire format additions

Shard in the HTML:

```
<!--ts# NAME INSTANCE PAYLOAD-->content<!--/ts#-->
```

`PAYLOAD` is the JSON array of the arguments in the capture format (signals
as `[id, code, value]`), escaped as other comment payloads. `INSTANCE` is the
shard's scope identity (decision 4).

Shard request: `POST /_templstack/shard/NAME`, headers `Content-Type:
application/json` and `X-Templstack-Request: 1`, body

```json
{"instance": "2", "args": [[0, "t", "go"], "10"], "signals": {"2:0": ["i", "3"]}}
```

`args` in the capture format with current signal values; `signals` holds the
current value of every signal whose identity lies inside the instance's
scope, as typed pairs. All three members are required; unknown and repeated
members are refused. Limits: body 1 MiB (413), 4096 signal entries,
instance nesting 8 levels (400). The protections are the procedures': `POST`
only (405), `X-Templstack-Request` and `Sec-Fetch-Site` and the origin check with
`ui.TrustOrigin` (403), JSON content type (415); an unknown name is 404 and
anything that does not decode 400.

Response: 200, `text/html; charset=utf-8`, `Cache-Control: no-store`, the new
content without the two comments, and `X-Templstack-Token` with the token of that
render. A status set inside the component (`ui.NotFound`) is ignored on a
render again; a failing or panicking component gives 500 without detail.
`ui.Request(ctx)` there is the shard request, so path parameters and the page
URL are passed to the shard as arguments.

Procedure: a capture with code `p` whose entry is the procedure's name.
Request `POST /_templstack/call/NAME`, same headers, body a JSON array of
arguments, each in the scalar capture format chosen by its JavaScript type
(`bigint` as a decimal string, `number` as a number string, `string`,
`boolean`). Response `application/json`: `[code, value]`.

### 4. Scoped signal identities

A signal identity becomes a JSON value that is a number outside shards and a
string inside: `"<instance>:<n>"`. A shard instance is numbered by order of
placement within its parent scope: `"1"`, `"2"`, nested `"1.1"` (a signal
there is `"1.1:0"`). A request names the instance, so the server gives the
component's context the same scope, and `State` there yields the same
identities and takes its initial value from the request's `signals` when the
entry's type matches and its value decodes strictly. A matching type that
does not decode is a 400 before the component runs; an entry of another type
is ignored, so `State` uses the code's initial value and the browser
replaces its signal; in-scope entries the render never creates are ignored;
keys outside the scope are a 400.

The browser keys its registry by the identity's text. The rule "first
declaration creates, later ones are ignored" already makes the browser's
value win after a replacement.

Sent values and type texts are never turned into Go types: the runtime keeps
every type it builds for ever, so a stream of forged type texts would grow
memory. A sent value is checked against its own type text by reading both
(`render.ValidValue`), and only then compared with the type `State` asks for.
The body is read in one pass, so a long body is refused at the first excess
argument or signal entry without being held in memory. Limits: type text
4096 bytes, 64 fields per struct, nesting 8, 100000 elements per value, 4096
signal entries, instance depth 8 (all 400); body over 1 MiB is 413.

### 5. Owners in the runtime

`start(root, table, options)` returns an owner: `{ signals, dispose() }`.
Effects and listeners created under it are recorded; `dispose` stops them.
A shard binding owns the bindings of its content and disposes them before
replacing the nodes. Navigation disposes the page's owner.

The shard binding is an effect that reads its signal arguments. Its first
run only subscribes. A later run schedules one request per flush; a newer
request aborts the older one (`AbortController`). The response is parsed with
a `template` element, the nodes between the comments are replaced, and
`start` runs on the new nodes with the same registry.

### 6. Asynchronous handlers in the translator

A root function literal that contains a procedure call is emitted as `async`
and each call as `(await p.call(a, b))`. JavaScript keeps evaluating left to
right around `await`, so the order rules stay as they are, with a procedure
call counted as a call of a function value. A procedure call in a nested
literal is rejected, so no other function has to become asynchronous.

### 7. One handler

The handler behind `ui.Assets()` also serves the two endpoints; its mount
path stays `/_templstack/`. The function is kept under its current name with a doc
comment that says so; a rename waits for the routing change to settle.

Checks before any function runs: method, `X-Templstack-Request`, `Sec-Fetch-Site`
when present, body size (1 MiB), JSON shape, argument count and types.
Panics are recovered, logged with `log/slog`, answered with 500 and a fixed
text.

## Risks / Trade-offs

- [Disposal in the same tick as the answer] The synchronous statements after
  an awaited call may run once when the answer and a replace land in the same
  tick; the next call is refused. → Accepted as intended; no check in
  translated code is planned.
- [Shard state cap] State created inside a shard whose type exceeds the
  limits (more than 64 fields, more than 4096 bytes of type text), or a scope
  with more signals than the entry limit, fails the shard's first render with
  an error naming the type and the limit, so the problem shows at once rather
  than on the first render again. Page state has no such cap. → Keep shard
  state small; the limits keep one request cheap.
- [Unbounded server state] State a procedure keeps in memory grows with every
  call unless the application bounds it; the framework does not. → The
  example caps its list; the documentation says so.

- [Names by hand] Two packages may choose the same name. → Panic at start-up
  names both.
- [Replace, not morph] Focus and scroll inside a shard are lost on render. →
  Keep inputs outside the shard; morphing later.
- [Coarse dependencies] A shard renders again for every change of its
  signals, even when the output would be the same. → Acceptable.
- [Handlers interleave] While a handler waits, another may run and change
  signals. → Same as any asynchronous code; documented.

## Open Questions

- Error values from procedures.
- Whether shards should also accept reactive expressions as arguments, which
  needs template syntax.
