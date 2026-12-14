# Spec Delta

## Purpose

Lets part of a page be rendered again on the server, from current data and
the browser's current signal values, and swapped into the page in place.

## ADDED Requirements

### Requirement: Declaring and placing a shard
`ui.NewShard0` to `ui.NewShard3` SHALL create a shard from a unique name and
an ordinary templ component function with zero to three parameters, as
`var results = ui.NewShard1("hello.results", Results)` with
`templ Results(query Signal[string])`. `@results.Component(args...)` SHALL
render the component in place in the page's first render, with nothing
visible added.

#### Scenario: First render
- **WHEN** a page places `@results.Component(query)`
- **THEN** the page's HTML holds the content of `Results` where it was placed

### Requirement: Shard registration at start-up
Shards SHALL be registered when the program starts. A name used twice, a
malformed name, or a parameter type the shard cannot take SHALL make the
constructor panic, naming the shard and, for a type, the type.

#### Scenario: Duplicate name
- **WHEN** two shards are created with the name `hello.results`
- **THEN** the program panics while starting, naming the shard

#### Scenario: Slice parameter
- **WHEN** a shard is created from a component taking `[]string`
- **THEN** the program panics while starting, naming the shard and `[]string`

### Requirement: Shard parameters
A shard parameter SHALL be a scalar or a struct of the typed values, passed
as a plain value, or a `Signal[T]` of any type that travels. A slice SHALL be
passed only inside a signal, and a derived value SHALL NOT be a parameter.
The browser SHALL send a plain value back unchanged with every request.

#### Scenario: Scalar argument kept
- **WHEN** a shard was placed with the scalar argument `10` and a signal
- **THEN** every later render receives `10`

#### Scenario: Struct argument
- **WHEN** a shard was placed with a struct argument
- **THEN** every later render receives an equal struct, decoded strictly

### Requirement: Rendering again when a signal changes
When a signal passed to a shard changes in the browser, the browser SHALL
ask the server to render the shard with the current values of its signal
arguments and its plain arguments as placed, and SHALL replace the shard's
content with the response. Bindings in the new content SHALL work. Changes
made together SHALL cause one request. There SHALL be no other way to ask for
a render: a handler that wants one changes a signal passed to the shard.

#### Scenario: Search as you type
- **WHEN** a shard was given the signal `query` and the visitor types `go`
- **THEN** the server renders the shard with `query` holding `go` and the page shows the new results

#### Scenario: Refresh through a signal
- **WHEN** a handler adds an item through a procedure and then increments a `version` signal passed to the list's shard
- **THEN** the list is rendered again and shows the new item

### Requirement: Latest state wins
When a signal changes again while a request for the same shard is under way,
the earlier response SHALL be ignored and a new request SHALL carry the
latest values.

#### Scenario: Fast typing
- **WHEN** the signal changes three times quickly
- **THEN** the shard ends showing the render for the third value

### Requirement: Signals keep their values
A signal created with `State` inside a shard SHALL have an identity scoped to
the shard's instance, the same on every render of that instance. The browser
SHALL send the current values of the signals of that scope, and on a render
again `State` SHALL start from the sent value when its type matches the
signal's type and the value decodes strictly.

#### Scenario: Local state survives
- **WHEN** a shard holds a counter signal that the visitor raised to `3` and the shard is rendered again
- **THEN** the counter still shows `3`

#### Scenario: Two instances
- **WHEN** a page places the same shard twice and each creates a signal
- **THEN** the two signals have different identities and keep their own values

### Requirement: Sent state is checked
On a render again, a sent value of the matching type that does not decode
SHALL make the request fail with status 400 before the component runs. A sent
entry whose type differs from the signal's SHALL be ignored, so `State`
starts from the code's initial value. In-scope entries the render never
creates SHALL be ignored. An entry outside the instance's scope SHALL make
the request fail with status 400.

#### Scenario: Forged value
- **WHEN** a request gives a string for an `int` signal
- **THEN** the response has status 400 and the component does not run

#### Scenario: Type changed by a new version of the code
- **WHEN** a request sends an `int` for a signal the component now creates as a `string`
- **THEN** the component starts that signal from its initial value

#### Scenario: Entry outside the scope
- **WHEN** a request for instance `2` sends a value for identity `3:0`
- **THEN** the response has status 400

### Requirement: Sent values are checked without building types
The server SHALL NOT build a Go type from text the browser sent. A sent value
SHALL be checked against its own type text by reading the text and the
value, creating no types. A sent type text that is malformed, not a type at
all, SHALL be refused with status 400 and the component SHALL NOT run. Only a
well-formed type text that differs from the signal's type SHALL be ignored,
so `State` starts from the code's initial value.

#### Scenario: Type text that is no type
- **WHEN** a request sends the type text `{A:t,A:t}` or `q` for a signal of the shard's scope
- **THEN** the response has status 400 and the component does not run

#### Scenario: Well-formed other type
- **WHEN** a request sends the type text `i` for a signal the component creates as a `string`
- **THEN** the entry is ignored and the component starts that signal from its initial value

#### Scenario: Matching type, bad value
- **WHEN** a request sends `["t", 5]` for a `string` signal
- **THEN** the response has status 400 and the component does not run

### Requirement: Limits of a shard request
A shard request SHALL be refused with status 400 when a type text is longer
than 4096 bytes, a struct has more than 64 fields, types or values nest
deeper than 8 levels, a value has more than 100000 elements, the request has
more than 4096 signal entries, or an instance is nested deeper than 8
levels. A body over 1 MiB SHALL be refused with 413.

#### Scenario: Struct with too many fields
- **WHEN** a request sends a type text with 65 fields for a signal of the shard's scope
- **THEN** the response has status 400 and the component does not run

#### Scenario: Value with too many elements
- **WHEN** a request sends a slice of 100001 elements
- **THEN** the response has status 400

### Requirement: Shard requests are read in one pass
The body SHALL be read in one pass and refused at the first argument beyond
the shard's parameters, at the first signal entry beyond the limit, and at
the fourth element of a signal argument, which holds three.

#### Scenario: Refused at the first excess
- **WHEN** a request carries half a million arguments for a shard of two parameters, or a hundred thousand signal entries
- **THEN** it is refused after reading little more than the allowed ones, at about the cost of a request with two arguments or 4097 entries

#### Scenario: Signal argument with a fourth element
- **WHEN** a signal argument is sent as `[0, "t", "go", "extra"]`
- **THEN** the response has status 400, refused when the fourth element is read

### Requirement: Shard state within the limits
State created inside a shard whose type exceeds the request limits (more
than 64 fields in a struct, more than 4096 bytes of type text), or a shard
scope with more signals than the entry limit, SHALL fail the shard's first
render with an error that names the type or the scope and the limit, instead
of rendering once and failing on every render again.

#### Scenario: Struct with 65 fields
- **WHEN** a shard's component creates `State(ctx, big)` where `big` is a struct of 65 fields
- **THEN** the page render fails with an error naming the type and the limit of 64 fields

#### Scenario: Too many signals in one scope
- **WHEN** a shard's component creates 4097 signals
- **THEN** the page render fails with an error naming the limit of 4096 entries

### Requirement: Decoding failures during a render
A sent value that fails to decode while the shard renders again SHALL never
panic: the request SHALL be answered with status 400 and the partial output
discarded.

#### Scenario: Value refused at State
- **WHEN** a sent value passes the request checks but fails to decode when `State` reads it during the render
- **THEN** the response has status 400, holds none of the rendered content, and the server does not panic

### Requirement: A shard where only text is allowed
A shard placed where only text is allowed, such as inside `textarea` or
`title`, SHALL fail the render, since its comment markers would show as text.

#### Scenario: Shard in a textarea
- **WHEN** a template places `@results.Component(query)` inside a `<textarea>`
- **THEN** the render fails with an error naming `<textarea>` or `<title>`

### Requirement: Arguments are input on every render
A shard's arguments SHALL be treated as input from the browser on every
render again, since the browser sends them back and a forged request can
change them. The component SHALL validate or clamp them.

#### Scenario: Forged limit
- **WHEN** a request sends the example search shard a `limit` of `1000000`
- **THEN** the shard renders at most its maximum number of results

### Requirement: Server values win inside a rendered-again shard
When a shard rendered again holds a different value for a signal or derived
value of its own scope than the browser sent, the server's value SHALL be
taken, unless the browser changed that signal while the request was under
way; then the browser's value SHALL stay.

#### Scenario: Server resets a field
- **WHEN** a shard's draft signal holds `milk` in the request and the server renders the shard with the draft empty
- **THEN** the browser's draft is empty afterwards

#### Scenario: Visitor typed during the request
- **WHEN** the visitor changes the draft to `milk and eggs` while that request is under way
- **THEN** the draft keeps `milk and eggs` after the new content arrives

### Requirement: Released bindings
When a shard's content is replaced, the bindings of the old content SHALL
stop: their expressions SHALL NOT run again and their handlers SHALL NOT
fire.

#### Scenario: Old content gone
- **WHEN** a shard was replaced and a signal that its old content read changes
- **THEN** no expression of the old content is evaluated

### Requirement: Failures
When the request fails or the server answers with an error, the shard SHALL
keep its current content, the failure SHALL be reported in the console, and a
later signal change SHALL try again.

#### Scenario: Server error
- **WHEN** rendering the shard fails on the server
- **THEN** the old content stays and the next change sends a new request

### Requirement: Requests are checked
The shard endpoint SHALL apply the same protections as procedures: `POST`
only, the header `X-Templstack-Request: 1`, the `Sec-Fetch-Site` check, the
origin check with `ui.TrustOrigin`, and a JSON content type. It SHALL answer
404 for an unknown name, 405 for another method, 403 for a failed
protection, 415 for another content type and 413 for a body above 1 MiB.

#### Scenario: Missing header
- **WHEN** a shard request arrives without `X-Templstack-Request`
- **THEN** the response has status 403 and the component does not run

#### Scenario: Unknown shard
- **WHEN** a request names a shard that was never registered
- **THEN** the response has status 404

### Requirement: Shard request body
A shard request SHALL be `POST /_templstack/shard/NAME` with a JSON object holding
exactly the members `instance`, `args` and `signals`, each once. Missing,
unknown or repeated members, more than 4096 signal entries, an instance
nested more than 8 levels, and anything that does not decode by the
component's parameter types SHALL be refused with status 400.

#### Scenario: Unknown member
- **WHEN** a request body holds a member `extra` beside the three
- **THEN** the response has status 400

#### Scenario: Too many signals
- **WHEN** a request sends 4097 signal entries
- **THEN** the response has status 400 and the component does not run

### Requirement: Shard response
A successful render again SHALL answer 200 with `text/html; charset=utf-8`,
`Cache-Control: no-store`, the content without the two shard comments, and
the header `X-Templstack-Token` with that render's token. A status set inside the
component, as by `ui.NotFound`, SHALL be ignored. A failing or panicking
component SHALL give 500 without detail.

#### Scenario: Content and token
- **WHEN** a shard renders again
- **THEN** the response holds the new content, `Cache-Control: no-store` and an `X-Templstack-Token` header whose token every marker in the content carries

#### Scenario: Not found inside a shard
- **WHEN** the component renders `ui.NotFound(...)` on a render again
- **THEN** the response status is 200

#### Scenario: Panic
- **WHEN** the component panics with `db down`
- **THEN** the response has status 500 and does not contain `db down`

### Requirement: The request inside a re-rendered shard
On a render again, `ui.Request(ctx)` SHALL return the shard request, not the
page request. Path parameters and the page URL SHALL be passed to the shard
as arguments when it needs them.

#### Scenario: Path parameter as an argument
- **WHEN** a page for `/posts/{id}` places a shard and the shard needs `id`
- **THEN** the page passes `id` as an argument, since `ui.Request(ctx).PathValue("id")` is empty on a render again

### Requirement: Browser changes during a re-render show in the new content
After a shard renders again, a binding in the new content that reads state
the browser changed during the request SHALL show the browser's value, also
when it reads that state through a derived value. Nothing outside the new
content SHALL be evaluated because of the re-render itself.

#### Scenario: Derived value over changed state
- **WHEN** the visitor changes a shard's signal during the request and the new content shows a derived value of it
- **THEN** the derived value is computed from the browser's value

#### Scenario: Outside bindings untouched
- **WHEN** a shard renders again and nothing was kept
- **THEN** no binding outside its content is evaluated and no further request is sent

### Requirement: Follow-up request after a kept value
When a shard's content was replaced while the browser's value was kept for
state in its scope or among its arguments, the content came from the old
value, so the shard's request SHALL be sent once more with the current
values. A response in which nothing was kept SHALL send nothing more, and a
nested shard SHALL NOT send its own request for that reason.

#### Scenario: Follow-up after a kept value
- **WHEN** the visitor toggles a signal during the request and the response renders an `if` branch from the old value
- **THEN** the shard's request is sent once more with the current values and the content converges to the branch of the new value

#### Scenario: Nested shard
- **WHEN** the follow-up replaces content that holds a nested shard whose argument was kept
- **THEN** the nested shard sends no request of its own for that reason

### Requirement: Signal types in a re-rendered shard
A signal declared again with another type inside a re-rendered shard SHALL
replace the old one for the new content. Elsewhere a declaration with
another type SHALL be refused. A value of one type SHALL never be written
into a signal of another.

#### Scenario: Type changed by a new version of the shard
- **WHEN** a shard rendered again declares its signal as `[t]` where it was `i`
- **THEN** the new content reads a signal holding the slice

#### Scenario: Conflicting declaration outside a shard
- **WHEN** a page declares one signal identity twice with two types
- **THEN** the second declaration is refused with an error and the signal keeps its type

### Requirement: A shard component is known to the generator
A component that its own package passes directly to `ui.NewShard0` to
`ui.NewShard3` SHALL be a shard component for `templstack generate`; no other
route to registration counts. Inside it, structure (`if`, `for`,
`switch`) and plain expressions that read only the shard's signal arguments
SHALL get neither a warning nor an error, since they are current after every
render again.

#### Scenario: if over a signal argument
- **WHEN** `templ Results(query Signal[string])` is passed to `ui.NewShard1` and writes `if query.Get() == "" { ... }`
- **THEN** generation gives no warning and no error

#### Scenario: Registered in another package
- **WHEN** a component is passed to `ui.NewShard1` by a different package than the one that declares it
- **THEN** it is not a shard component for the generator, and structure reading state in it is warned about as in any component

#### Scenario: Plain expression over a signal argument
- **WHEN** the same component writes `{ query.Get() }` as plain text
- **THEN** generation gives no warning and no error

### Requirement: Warnings inside a shard
Inside a shard component, structure that reads state created inside the
shard, or a procedure's state, SHALL give a warning at the structure that a
change of that state does not render the shard again.

#### Scenario: if over state created in the shard
- **WHEN** a shard component writes `{{ open := State(ctx, false) }}` and `if open.Get() { ... }`
- **THEN** generation warns that a change of `open` does not render the shard again

#### Scenario: if over procedure state
- **WHEN** a shard component writes `if save.Pending() { ... }`
- **THEN** generation warns in the same way

### Requirement: Warnings outside a shard name shards
Outside a shard, the warning for structure that reads state SHALL name shards
as the way to render it again.

#### Scenario: if over a signal in a page
- **WHEN** a page component writes `if count.Get() > 3 { ... }`
- **THEN** generation warns that the condition is rendered once on the server, and says that making the component a shard with `ui.NewShard1` (or `NewShard0` to `NewShard3`) and passing the signal as its argument renders it again

### Requirement: The browser stays within the server's limits
The browser SHALL NOT send a shard request that exceeds the server's limits.
It SHALL report once, in the console, which limit and which signal.

#### Scenario: Signal too large to send
- **WHEN** a signal of a shard's scope holds a value that no request can carry within the limits
- **THEN** no request is sent and the console shows one report naming the limit and the signal

### Requirement: The first render sends nothing
A shard's first render SHALL send no request.

#### Scenario: Page load
- **WHEN** a page with a shard loads
- **THEN** no shard request is sent until a signal changes

### Requirement: Refused requests are reported once
A shard request the server refuses (status 400 or 413) SHALL be reported in
the console once per instance.

#### Scenario: Repeated refusals
- **WHEN** two changes in turn each produce a request refused with 400 for the same instance
- **THEN** the console holds one report for that instance
