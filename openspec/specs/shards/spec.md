# shards Specification

## Purpose

Lets part of a page be rendered again on the server, from current data and
the browser's current signal values, and swapped into the page in place.

## Requirements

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
The browser SHALL send a plain value back unchanged with every request. A
parameter that is an optional value (`*string`, `*bool`, `*int`, `*float64`)
SHALL take the literal `nil` in the call as it takes a nil pointer of its type:
its argument word is `null`, byte for byte the word of the call with the typed
nil, a value that is set travels as its scalar, and the shard's request with
the word answers the content of the placement.

#### Scenario: Scalar argument kept
- **WHEN** a shard was placed with the scalar argument `10` and a signal
- **THEN** every later render receives `10`

#### Scenario: Struct argument
- **WHEN** a shard was placed with a struct argument
- **THEN** every later render receives an equal struct, decoded strictly

#### Scenario: A literal nil for an optional parameter
- **WHEN** a shard of the parameters `*string` and `*int` is placed with `nil, nil`, with `nil` and a pointer to `3`, and with a pointer to `"a"` and `nil`, and each time with the typed nil variables in their place, and the shard is then requested with the placement's instance and argument word
- **THEN** the words are `[null,null]`, `[null,"3"]` and `["a",null]`, equal to those of the typed calls, the placed content (`<p>true true</p>`, `<p>true false</p>`, `<p>false true</p>`) is equal to the typed call's, and the request answers 200 with that content (`ui` `TestShardLiteralNil`)

#### Scenario: A literal nil for an optional bool and float
- **WHEN** a shard of the parameters `*bool` and `*float64` is placed with `nil, nil`, with `nil` and a pointer to `1.5`, and with a pointer to `true` and `nil`, and each time with the typed nil variables in their place, and the shard is then requested with the placement's instance and argument word
- **THEN** the words are `[null,null]`, `[null,"1.5"]` and `[true,null]`, equal to those of the typed calls, and the request answers 200 with the placed content (`ui` `TestShardLiteralNil`)

### Requirement: Rendering again when a signal changes
When a signal passed to a shard changes in the browser, the browser SHALL
ask the server to render the shard with the current values of its signal
arguments and its plain arguments as placed, and SHALL update the content to
the response in place. Bindings in the new content SHALL work. Changes made
together, also by several listeners of one event, SHALL cause one request,
sent once the task that made them is over ("A change is sent once its task is
over"). A shard SHALL also render again on request, as "Rendering again on
request" describes.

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
the shard's instance, the same on every render of that instance. Every such
signal SHALL reach the browser, whether or not a marker captures it; one of
a type that cannot travel fails the first render instead. The
browser SHALL send the current values of the signals of that scope, and on a
render again `State` SHALL start from the sent value when its type matches the
signal's type and the value decodes strictly.

#### Scenario: Local state survives
- **WHEN** a shard holds a counter signal that the visitor raised to `3` and the shard is rendered again
- **THEN** the counter still shows `3`

#### Scenario: Two instances
- **WHEN** a page places the same shard twice and each creates a signal
- **THEN** the two signals have different identities and keep their own values

#### Scenario: State only Go code reads
- **WHEN** a shard creates `visits := State(ctx, 0)`, which no marker captures, calls `visits.Set(visits.Get() + 1)` and shows the count through Go code, and is rendered again twice
- **THEN** each render starts from the value the previous one ended with, and the third render shows `3`

#### Scenario: Nested shard's uncaptured state
- **WHEN** a shard placed inside another creates a signal no marker captures and the outer shard is rendered again
- **THEN** the outer shard's request carries that signal with the value the inner shard's last render left in it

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
- **WHEN** a request sends a shard whose component clamps its `limit` argument a `limit` of `1000000`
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
When a shard's content is updated or replaced, every binding of the old
content SHALL stop, also the bindings of elements the update kept: their
expressions SHALL NOT run again and their handlers SHALL NOT fire. The
content SHALL then be bound anew from the new render's markers, so a kept
element has exactly the bindings its new markers declare, each once.

#### Scenario: Old content gone
- **WHEN** a shard was updated and a signal that its old content read changes
- **THEN** no expression of the old content is evaluated

#### Scenario: Kept button fires once
- **WHEN** a shard's button is kept by an update and the visitor clicks it
- **THEN** the handler of the new render runs once and the old handler does not run

#### Scenario: Marker removed from a kept element
- **WHEN** a kept element had a reactive attribute in the old render and none in the new one
- **THEN** that attribute no longer follows its signal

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
component by `ui.NotFound` SHALL be ignored; a failure with `ui.Fail` SHALL
give its status, as "Shard failures chosen by the application" says. A
failing or panicking component SHALL give 500 without detail.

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

### Requirement: Request state in the new content
The server renders a shard's new content with the request state of forms,
procedures and shards at rest. A binding in the new content that reads the
page's state of a form, a procedure or a shard (pending, failure, errors, an
upload's bytes) SHALL show the page's state from its first run.

#### Scenario: Submission under way
- **WHEN** a shard whose content shows `f.Pending()` and `f.Sent()` renders again while form `f` is being sent
- **THEN** the new content shows `true` and the bytes sent so far until the form's answer

#### Scenario: Errors of an earlier answer
- **WHEN** a shard whose content shows `f.Error("Title")` renders again after a 422 that set it
- **THEN** the new content shows the error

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
shard, a procedure's state or a shard's state, SHALL be a block the browser
renders again; when its body cannot be rendered in the browser, generation
SHALL give a warning at the structure that a change of that state does not
render the shard again, naming the construct that stops it.

#### Scenario: if over state created in the shard
- **WHEN** a shard component writes `{{ open := State(ctx, false) }}` and `if open.Get() { ... }` whose body translates
- **THEN** the condition is a block that follows `open` in the browser, with no warning

#### Scenario: if over procedure state
- **WHEN** a shard component writes `if save.Pending() { ... }` whose body places a shard
- **THEN** generation warns that a change of the state does not render the shard again, and that the body places a shard

#### Scenario: if over shard state
- **WHEN** a shard component writes `if results.Pending() { ... }` whose body declares `State`
- **THEN** generation warns in the same way, naming the declaration of state inside a shard

### Requirement: Warnings outside a shard name shards
Outside a shard, the warning for structure that reads state and that the
browser cannot render again SHALL name the construct that stops it, and
shards as the way to render it again.

#### Scenario: if over a signal in a page
- **WHEN** a page component writes `if count.Get() > 3 { ... }` whose body places a shard
- **THEN** generation warns that the condition is rendered once on the server, that its body places a shard, and that making the component a shard with `ui.NewShard1` (or `NewShard0` to `NewShard3`) and passing the signal as its argument renders it again

### Requirement: The browser stays within the server's limits
The browser SHALL NOT send a shard request that exceeds the server's limits.
It SHALL report once, in the console, which limit and which signal.

#### Scenario: Signal too large to send
- **WHEN** a signal of a shard's scope holds a value that no request can carry within the limits
- **THEN** no request is sent and the console shows one report naming the limit and the signal

### Requirement: The first render sends nothing
A shard placed with `Component` SHALL send no request on its first render. A
shard placed with `Defer` SHALL send one, as "Deferred shards load when
bound" describes.

#### Scenario: Page load
- **WHEN** a page with a shard placed with `Component` loads
- **THEN** no shard request is sent until a signal changes

#### Scenario: Page load with a deferred shard
- **WHEN** a page with one shard placed with `Component` and one placed with `Defer` loads
- **THEN** exactly one shard request is sent, for the deferred one

### Requirement: Refused requests are reported once
A shard request the server refuses (status 400 or 413) SHALL be reported in
the console once per instance.

#### Scenario: Repeated refusals
- **WHEN** two changes in turn each produce a request refused with 400 for the same instance
- **THEN** the console holds one report for that instance

### Requirement: Shard redirects
A shard that renders `ui.Redirect(to)` or `ui.Moved(to)` on a render again, or
whose Go function returns one, SHALL be answered with 204,
`X-Templstack-Redirect` holding the destination, `Cache-Control: no-store`,
no body and no `X-Templstack-Token`; both components give the same answer.
The shard's content SHALL stay until the page changes. A destination the destination rule refuses SHALL give a 500 without detail,
logged, and the shard SHALL keep its content as for any failure.

#### Scenario: Redirect on a render again
- **WHEN** a shard renders `@ui.Redirect("/login")` because the session ended
- **THEN** the response is a 204 with `X-Templstack-Redirect: /login`, `no-store` and no body

#### Scenario: Content stays
- **WHEN** the browser receives that answer
- **THEN** the shard's old content is shown until the destination replaces the page

#### Scenario: Refused destination
- **WHEN** a shard renders `@ui.Redirect("//evil.example")`
- **THEN** the response is a 500 and the shard keeps its content

### Requirement: Shard redirects in the browser
The browser SHALL follow a shard's redirect answer without `X-Templstack-Page`,
as for a procedure, after checking the destination's form again, and SHALL
replace the current history entry. A destination the check refuses SHALL be
logged once, and the shard SHALL keep its content. The redirect answer to a
request that only another tab's news of a session change caused SHALL NOT be
followed: "What only another tab's news makes a tab ask never navigates it"
(capability `live-shards`).

#### Scenario: Replaced entry
- **WHEN** a shard on `/inbox` answers 204 with `X-Templstack-Redirect: /login`
- **THEN** `/login` is shown and the history entry of `/inbox` now holds `/login`

#### Scenario: Asked for another tab's news
- **WHEN** a live shard asked again for another tab's sign-out answers 204 with `X-Templstack-Redirect: /login`
- **THEN** nothing navigates and the content stays (`browser/test/sessionNews.redirect.test.mjs`: `a live shard asked again for another tab's sign-out does not take the page to the login`)

#### Scenario: Forged destination
- **WHEN** a shard answers with `X-Templstack-Redirect: //evil.example`
- **THEN** nothing navigates, one console error is logged and the content stays

### Requirement: A superseded shard redirect is ignored
A redirect answer to a shard request that a later request superseded SHALL be
ignored, as any superseded response is.

#### Scenario: Superseded request
- **WHEN** a signal changes again before a redirect answer arrives
- **THEN** the redirect is ignored and the later request decides

### Requirement: Shard content is updated in place
A shard rendered again SHALL change only what differs between its content
and the response, parsed as children of the shard's parent element, as
the page's parser parsed the first render there. A node SHALL be kept when
it matches: same node type, and for an element the same tag and namespace,
and for `input` the same `type`. Children SHALL match by position unless
they carry a key. Nodes without a match SHALL be inserted from the
response, and old nodes left without a match SHALL be removed.

#### Scenario: Changed text only
- **WHEN** a shard renders again and only the text of one paragraph differs
- **THEN** every element of the content is the same element as before and the paragraph shows the new text

#### Scenario: Changed tag
- **WHEN** an element that was a `span` is a `strong` in the response
- **THEN** the `span` is removed and a `strong` from the response stands in its place

#### Scenario: Input type changed
- **WHEN** an `input` of type `text` is of type `number` in the response
- **THEN** a new `input` from the response replaces it

#### Scenario: Shard placed in SVG
- **WHEN** a shard placed in a `<g>` of an `<svg>` renders `<circle>` elements and renders again with another radius and one more circle
- **THEN** the circles are SVG elements, the first is the same element as before with the new radius, and the new circle is drawn

#### Scenario: Shard placed in a foreignObject
- **WHEN** a shard placed in a `foreignObject` of an `<svg>`, or in an `mtext` of a `<math>`, renders again
- **THEN** its elements are of HTML, as in the first render

### Requirement: Elements never kept
Nothing SHALL run or load through a kept element that replacing the content
would not run or load. These elements SHALL never be kept: a `template`; a
`script`, in HTML or SVG; an `iframe` whose `sandbox`, `allow`,
`allowfullscreen`, `referrerpolicy`, `credentialless`, `src` or `srcdoc`
differs from the response's; an element that hosts a shadow root or whose
response declares one. A whole `Keep()` mark SHALL override this, as "Kept
elements" says.

#### Scenario: Unstarted script
- **WHEN** a shard held a `script` with type `text/plain`, or an empty one, and the response renders it as JavaScript with text or with a `src`
- **THEN** the `script` from the response replaces it and nothing runs

#### Scenario: Tightened sandbox
- **WHEN** an `iframe` with `sandbox="allow-scripts allow-same-origin"` is rendered with `sandbox="allow-same-origin"` and another `srcdoc`
- **THEN** the `iframe` from the response replaces it and the new document's scripts do not run

#### Scenario: Shadow host
- **WHEN** a kept position holds an element with a shadow root
- **THEN** the element from the response replaces it

### Requirement: One node inserted or removed among unkeyed children
Where a child without a key is of another kind than the old child at its
place, that new child SHALL count as inserted when the old child matches the
next new child, and the old child SHALL count as removed when the old child
after it matches the new one; otherwise the new child SHALL replace the old.
Text nodes of white space only SHALL be stepped over in both comparisons, so
an element inserted or removed with the space templ writes between inline
siblings counts as one node.

#### Scenario: Message removed above a field
- **WHEN** an error paragraph stood above a focused field and the response renders the field without it
- **THEN** the paragraph is removed and the field is the same element, still focused

#### Scenario: Message inserted above a field
- **WHEN** the response renders an error paragraph above a field that had none above it
- **THEN** the paragraph is inserted and the field is the same element

#### Scenario: Hint inserted between spaced inline siblings
- **WHEN** a label, a space and a focused field are rendered as the label, a space, a hint, a space and the field
- **THEN** the hint and its space are inserted and the field is the same element, still focused

#### Scenario: Hint removed between spaced inline siblings
- **WHEN** a label, a space, a hint, a space and a focused field are rendered without the hint and its space
- **THEN** the field is the same element, still focused

### Requirement: Kept nodes take the response's attributes and text
A kept element's attributes, and a kept text's or comment's data, SHALL be
made equal to the response's, except the live state of form controls and the
`open` attribute that "Form controls keep their live state" and "Focus,
selection and scroll are kept" name. Attributes SHALL be compared and written
by namespace and local name.

#### Scenario: Attributes synced
- **WHEN** a kept element gains `disabled`, loses `title` and changes `class` in the response
- **THEN** it has `disabled`, no `title` and the response's `class`

#### Scenario: Text synced
- **WHEN** a kept paragraph's text differs in the response
- **THEN** the paragraph's text node holds the response's text

#### Scenario: Namespaced attribute
- **WHEN** a kept SVG element gains `xlink:href` in the response
- **THEN** it has `href` in the XLink namespace

### Requirement: The runtime's marks on kept elements
A mark the runtime set itself (the pending mark on the link being followed,
`aria-current` on a link to the page on screen) SHALL stay on a kept element
when the response lacks the attribute. When the response writes the
attribute, it SHALL be the application's, which the runtime never removes.

#### Scenario: Pending link kept
- **WHEN** a shard renders again during a navigation in place and keeps the link being followed
- **THEN** the link keeps its pending mark until the navigation ends

#### Scenario: Server writes aria-current
- **WHEN** the runtime had marked a kept link with `aria-current` and the response writes `aria-current="page"` on it
- **THEN** the attribute stays when the link no longer points at the page on screen

### Requirement: Keys match list items
An element's key SHALL be its `data-templstack-key` attribute, or its `id`
when it has none, compared among siblings only. An element with a key SHALL
match the old sibling with the same key, tag, namespace and `input` type,
wherever that sibling stands, and SHALL be moved where needed; an old element
with a key SHALL NOT match by position.

#### Scenario: Row added above the focused row
- **WHEN** a list's rows carry `data-templstack-key` and the response adds a row above the row whose field has focus
- **THEN** the focused row is the same element, its field keeps focus, caret and typed text, and the new row stands above it

#### Scenario: Reordered rows
- **WHEN** the response lists the rows with keys `b`, `a` where the page had `a`, `b`
- **THEN** both rows are the same elements as before, in the new order

#### Scenario: Same keys in two instances
- **WHEN** two instances of one shard render rows with the same keys
- **THEN** each instance matches its own rows

#### Scenario: No keys
- **WHEN** rows without keys gain a row at the top while the first row's unbound field holds typed text
- **THEN** the elements match by position, so the typed text stays in the first row's field, now showing the new row

### Requirement: Repeated keys
A key repeated among the old or the new children of one parent SHALL make
that parent's children match by position. In development it SHALL be
reported once in the console, without any value of the content.

#### Scenario: Repeated key
- **WHEN** a response has two sibling rows with the key `a`
- **THEN** the rows of that parent match by position and, in development, the console reports the repeated key once, naming the shard and not the key

### Requirement: Form controls keep their live state
An update SHALL NOT write the live state of a form control (`value`,
`checked`, `selected`, the selection), but for the `selected` of options and
the `checked` of radio buttons in the cases that "A select keeps the visitor's
choice, else follows the server" and "A group of radio buttons keeps the
visitor's pick, else follows the server" name. It SHALL write their default
attributes and a `textarea`'s text, so a text field, checkbox, radio button or
select the visitor changed keeps what the visitor did and one the visitor did
not change shows the new default. For a group of radio buttons and a single
`select` that holds for the whole group, whatever other radio button or option
the answer marks; what they and a `multiple` select show is what those
requirements say. A bound control SHALL follow its signal as its new binding
does. After a shard's update or a block's render, a group of which a signal writes
any radio button's `checked` (`checked?={ … }`, `BindGroup`) SHALL show the
radio button the signal has checked, not the visitor's earlier pick; the pick
SHALL stay only where no signal says otherwise. This holds also where
the rows of the group are kept and no binding of it runs again.

#### Scenario: Search field inside its results
- **WHEN** a text field bound to the shard's `query` argument sits inside that shard and the visitor types `gol` with the caret after `o` of `go|l` while the shard renders again
- **THEN** the field is the same element, keeps focus, holds the visitor's text, and the caret stays where it was

#### Scenario: Changed unbound field
- **WHEN** the visitor typed `milk` in an unbound field and the response renders it with `value=""`
- **THEN** the field still shows `milk`

#### Scenario: Untouched unbound field
- **WHEN** the visitor never changed an unbound field and the response renders it with `value="7"`
- **THEN** the field shows `7`

#### Scenario: A changed checkbox and a new default
- **WHEN** the visitor checked or unchecked an unbound checkbox and later
  responses add, keep or remove its `checked`
- **THEN** it stays as the visitor left it

#### Scenario: Server resets a bound field
- **WHEN** the response renders a bound draft field empty for a scope signal the visitor did not change during the request
- **THEN** the signal and the field are empty

#### Scenario: A changed select and a new default
- **WHEN** the visitor chose an option of an unbound single `select` and the
  response newly marks another, never chosen, `selected`, the last marked one
- **THEN** the option the visitor chose is still shown, as a changed text
  field keeps what the visitor typed

### Requirement: Focus, selection and scroll are kept
A kept element SHALL keep focus, caret, selection, composition and scroll
position. On a kept `details` or `dialog` element the `open` attribute SHALL
stay as it is, unless a reactive attribute binds it: then it SHALL follow its
signal, as after a replacement. When a kept element that had focus lost it during the update,
focus and its selection SHALL be put back without scrolling.

#### Scenario: Scrolled list
- **WHEN** a list inside a shard is scrolled and the shard renders again with one more item
- **THEN** the list keeps its scroll position

#### Scenario: Opened details
- **WHEN** the visitor opened a `details` element inside a shard that renders it closed
- **THEN** it stays open

#### Scenario: Bound open
- **WHEN** the visitor closed a `details` element whose `open` is bound to a signal that holds true, and the shard renders again
- **THEN** it is open, and it follows later changes of the signal

#### Scenario: Focus put back after a move
- **WHEN** the browser lacks an atomic move and a reorder moves the row whose field has focus
- **THEN** the field has focus and the same selection after the update

### Requirement: Fallback to replacement
When the update in place fails, the shard's content SHALL be replaced by the
response as a whole, bound as after any update, and the failure SHALL be
reported once in the console naming the shard.

#### Scenario: Update fails
- **WHEN** the update throws on a node it cannot handle
- **THEN** the content equals the response, its bindings work, and the console names the shard

### Requirement: Shard failures chosen by the application
A shard that renders `ui.Fail(status)` on a render again, or whose Go function
returns it, SHALL be answered with that status, `Cache-Control: no-store`, the
status text as the only body and no `X-Templstack-Token`. The browser SHALL
keep the content and report the failure as for any failed render again, and
the shard's `Failed()` SHALL be `status N`. In a page's first render a
failure in a shard SHALL fail the page.

#### Scenario: Session ended
- **WHEN** a shard renders `@ui.Fail(401)` on a render again
- **THEN** the response has status 401, `no-store` and no token, the old content stays, and the shard's `Failed()` is `status 401`

#### Scenario: First render
- **WHEN** a page places a shard that renders `@ui.Fail(403)` while the page renders
- **THEN** the page's response has status 403 and holds the error page

### Requirement: Request state of a shard
`Pending()` on a shard variable (`ui.Shard0` to `ui.Shard3`) SHALL be `false`
on the server. In the browser it SHALL be `true` while at least one instance
of that shard on the page has a request queued or under way, from the signal
change that queues it until the request for the latest values ends, and
expressions that read it SHALL update when it changes. A request whose
redirect answer is followed ends once the destination is shown, its document
load leaves the page or, when another navigation takes the redirect's place
first, that one ended ("A redirect whose place another navigation takes",
capability `procedures`); a polled instance then goes on polling.

#### Scenario: Spinner while searching
- **WHEN** a page shows `Attr("hidden", !results.Pending())` on a spinner and the visitor types into the shard's query
- **THEN** the spinner shows from the change until the new results are shown

#### Scenario: Superseded request
- **WHEN** the query changes again while a request is under way
- **THEN** `results.Pending()` stays `true` until the answer for the latest query is shown

#### Scenario: Two instances
- **WHEN** a page places `results` twice and only the second instance's request is under way
- **THEN** `results.Pending()` is `true`

#### Scenario: Server render
- **WHEN** the page is rendered
- **THEN** `results.Pending()` is `false` and the spinner has `hidden`

#### Scenario: A redirect whose place another navigation takes
- **WHEN** a polled shard's request is redirected, another redirect takes its place, and that navigation is later refused
- **THEN** `Pending()` stays `true` until then, no poll is sent meanwhile, `Pending()` is then `false` and the shard polls again (`browser/test/redirectSuperseded.parts.test.mjs`: `a shard whose redirect is superseded stays pending until the other navigation ended, then polls on`)

### Requirement: Failure state of a shard
`Failed()` on a shard variable SHALL be the empty string on the server. In
the browser it SHALL hold, for the last request of that shard that ended in
failure, `status N` (N the HTTP status of a non-2xx answer), `network`,
`timeout` (no answer read whole within the request's time limit, capability
`browser-runtime`, requirement "A shard request has a time limit"),
`malformed response` (an answer that is not HTML), `update failed` (an answer
the browser could not put on the page) or `too large` (a request not sent:
over the server's limits). A success SHALL clear it; starting or superseding
a request SHALL NOT.

#### Scenario: Server error
- **WHEN** a render again answers 500 and the page shows `@Text(results.Failed())`
- **THEN** the text is `status 500` and the old content stays

#### Scenario: Update failed
- **WHEN** a render again answers with valid HTML but the shard's end comment was moved out of its parent
- **THEN** `results.Failed()` is `update failed`, not `malformed response`

#### Scenario: Cleared by a success
- **WHEN** the next render again succeeds
- **THEN** `results.Failed()` is empty

#### Scenario: Not sent
- **WHEN** a signal of the shard's scope grows past the server's limits and the browser does not send the request
- **THEN** `results.Failed()` is `too large` and `results.Pending()` is `false`

#### Scenario: No answer within the limit
- **WHEN** a deferred shard's request has no answer for 30 seconds
- **THEN** `Failed()` reads `timeout`, `Pending()` is false and one `templstack:error` with `{ kind: "shard", name: "stats", status: 0, reason: "timeout" }` is dispatched (`browser` `shard.limit.test.mjs`: `a deferred shard without an answer fails with timeout at 30 s, once, and is not sent again`)

### Requirement: Shard state per page
Each shard name SHALL have one pending and one failure state per page,
shared by its instances. A page reached by in-place navigation SHALL start
with `false` and the empty string.

#### Scenario: Navigation resets state
- **WHEN** a render again of `results` failed on one page and the visitor navigates in place to another page that shows `results.Failed()`
- **THEN** the new page shows the empty string

### Requirement: Shards behind middleware
A shard created by code of a package of a route tree, or of a package attached
to a directory, SHALL be rendered again behind the middleware chain of that
directory, by the rules of procedures, two chains included. A shard created
outside those packages SHALL have no middleware; where it is served at all is
`tree-isolation`'s. The request checks (404, 405, 415, 403) SHALL run before
the middleware, the body only after it.

#### Scenario: Shard in a guarded directory
- **WHEN** `admin/stats.templ` places a shard created with `ui.NewShard0("admin.stats", Stats)` and a signed-out visitor sends a shard request for it
- **THEN** the middleware of `admin` answers and `Stats` does not run

#### Scenario: Forged shard request
- **WHEN** a request for `admin.stats` arrives without `X-Templstack-Request`
- **THEN** the response is 403 and the middleware does not run

#### Scenario: Shard of an attached package
- **WHEN** `admin` attaches `features/ban`, which declares shard `ban.list`, and the root's page `/` places it
- **THEN** the page answers 500, as for a shard of `admin` placed outside its directory

### Requirement: Placing a guarded shard
A page or shard SHALL render a shard placed in it only when every middleware
of the shard's chain ran for the request being rendered, outermost first, as
the start of that request's chain. Otherwise the render SHALL fail as a
failing component does, with a logged message naming the shard and its
directory.

#### Scenario: Shard placed in a public shard
- **WHEN** a shard of the tree in a directory without middleware places `admin.stats` and a shard request renders it again
- **THEN** the shard request answers 500

#### Scenario: Shard placed below its directory
- **WHEN** `GET /admin/users` renders a page that places `admin.stats`
- **THEN** the shard renders

#### Scenario: Shard placed on a page outside its directory
- **WHEN** the root's page `/` places `admin.stats`
- **THEN** the page answers 500, the error page renders if there is one, and the log names `admin.stats` and `admin`

#### Scenario: Shard placed in a middleware's refusal
- **WHEN** the middleware of `admin` refuses a request by rendering a "not allowed" page in the admin layout, without handing the request on, and that layout places `admin.stats`
- **THEN** the render fails as on a page outside its directory: the chain counts as run only once its innermost middleware handed the request on

#### Scenario: Shard outside the tree
- **WHEN** a page of a program without route trees places a shard of no tree
- **THEN** the shard renders; on a tree's handler the render fails (`tree-isolation`)

### Requirement: Values from middleware reach the shard
On a render again, the context of the shard's components and the request of
`ui.Request(ctx)` SHALL carry the values that the shard's middleware set on the
shard request. When a page places the shard, they SHALL carry the page
request's values.

#### Scenario: Signed-in user in a shard
- **WHEN** the middleware of `admin` hands on a request whose context holds the user `u` and `Stats` reads it from `ctx` while rendering again
- **THEN** `Stats` receives `u`

### Requirement: Redirects from middleware to a shard request
A redirect (a 3xx status with `Location`) that middleware answers to a shard
request SHALL become the shard redirect answer: 204 with
`X-Templstack-Redirect` holding the location, `Cache-Control: no-store`, no body
and no token. The destination rule SHALL apply; a refused destination SHALL
give a 500 without detail, logged. Another refusal SHALL be a failed shard
request, which keeps the current content.

#### Scenario: Session expired while a shard updates
- **WHEN** a signal of a page below `admin` changes after the session expired and the middleware answers the shard request with a 303 to `/signin`
- **THEN** the response is 204 with `X-Templstack-Redirect: /signin` and the sign-in page replaces the current entry

#### Scenario: Forbidden
- **WHEN** the middleware answers 403 to a shard request
- **THEN** the shard keeps its content and the failure is reported once in the console

### Requirement: Rendering again on request
`Refresh()` on a shard, run in the browser, SHALL render every instance of
that shard on the current page again, with the same request a change of one
of its signals sends. A refresh and signal changes made together SHALL cause
one request per instance, and a request under way SHALL be superseded as for
a signal change. A page without an instance of the shard SHALL send nothing.
`Refresh()` on the server SHALL panic with a message that names `cx.Refresh`.

#### Scenario: Handler refreshes a list
- **WHEN** a handler runs `toggleTask.Call(item.ID); todoList.Refresh()`
- **THEN** after the call the list's shard is rendered again and shows the toggled item

#### Scenario: Two instances
- **WHEN** a page places `results` twice and a handler runs `results.Refresh()`
- **THEN** each instance sends one request

#### Scenario: Refresh with a signal change
- **WHEN** a handler sets a signal passed to `results` and runs `results.Refresh()` in the same handler
- **THEN** that instance sends one request

#### Scenario: Called on the server
- **WHEN** Go code on the server calls `todoList.Refresh()`
- **THEN** it panics with a message that names `cx.Refresh`

### Requirement: Stale shards named by a procedure
After a procedure call answered 200 with the header `X-Templstack-Refresh`,
the browser SHALL render every instance on the page of each shard the header
names again, as `Refresh()` does. A name the page has no instance of, or that
is not a shard name, SHALL be ignored. A failed call or a redirect answer
SHALL refresh nothing. A call SHALL go on when the part of the page of the
handler that made it is released, and its answer's names SHALL still be
applied; the handler goes on after the call.

#### Scenario: Procedure refreshes the list
- **WHEN** a handler calls `addTask` and the procedure calls `cx.Refresh(todoList)`
- **THEN** the list's shard is rendered again after the answer, without a `version` signal

#### Scenario: Shard not on the page
- **WHEN** the answer names `hello.results` and the page has no instance of it
- **THEN** no shard request is sent

#### Scenario: Handler's part released during the call
- **WHEN** a checkbox inside `todoList` calls `toggleTask`, whose procedure calls `cx.Refresh(todoList)`, and `todoList` renders again before the answer
- **THEN** the call is not aborted, the statements after it run, and after its answer `todoList` is rendered again

#### Scenario: Failed call
- **WHEN** the procedure panics after calling `cx.Refresh(todoList)`
- **THEN** the answer is a 500 and no shard request is sent

### Requirement: Deferred placement
`@results.Defer(args..., fallback)` on `ui.Shard0` to `ui.Shard3` SHALL take
the shard's arguments, then a fallback component, which may be nil. In a
page render it SHALL write the shard's comments, marked as deferred, with
the fallback between them, and SHALL NOT call the shard's component. The
instance SHALL be numbered as `Component` numbers it.

#### Scenario: Slow component not run
- **WHEN** a page places `@report.Defer(Spinner())` and the page renders
- **THEN** the HTML holds the spinner between the deferred shard's comments and the report's component did not run

#### Scenario: No fallback
- **WHEN** a page places `@report.Defer(nil)`
- **THEN** nothing stands between the shard's comments

#### Scenario: Same instance as Component
- **WHEN** a page places `@a.Component()` and then `@b.Defer(nil)`
- **THEN** the deferred shard's instance is `2`

### Requirement: The fallback belongs to the enclosing scope
The fallback SHALL render outside the shard's scope, so a signal it creates
gets an identity of the enclosing scope and is never sent as state of the
shard. Its bindings SHALL be released when the content arrives.

#### Scenario: State in the fallback
- **WHEN** a fallback creates `State(ctx, 0)` for a deferred shard of instance `1` placed in the page
- **THEN** the signal's identity is a number, and the load's request sends no signal entries

### Requirement: Deferred shards load when bound
When a page with deferred shards is bound, after a load or a navigation in
place, the browser SHALL send each deferred shard's request, the request of a
render again with the current arguments, and SHALL show the answer in place
of the fallback, as a render again does. A signal change before the answer
SHALL supersede the load as it supersedes any request.

#### Scenario: Content replaces the fallback
- **WHEN** a page with `@results.Defer(query, Skeleton())` is bound and the answer arrives
- **THEN** the shard shows the results, the skeleton is gone, and the results' bindings work

#### Scenario: Navigation in place
- **WHEN** a visitor navigates in place to a page with a deferred shard
- **THEN** the shard is requested once that page is bound

#### Scenario: Change during the load
- **WHEN** the visitor changes `query` before the load's answer arrives
- **THEN** the load's answer is ignored and the shard shows the render for the new value

### Requirement: One request per deferred shard
Each deferred shard SHALL send its own request, in document order, after the
page is bound; several deferred shards SHALL NOT be combined into one
request.

#### Scenario: Three deferred shards
- **WHEN** a page has three deferred shards
- **THEN** three shard requests are sent, in the order of the shards in the document

### Requirement: Defer inside a render again
Inside a shard's render again, including a deferred shard's load, `Defer`
SHALL render like `Component`: the ordinary comments and the component's
content, without the fallback. The fallback SHALL still be rendered there,
into nothing, so that signals and shards after it get the identities and
instance numbers they have on the page.

#### Scenario: Nested deferred shard
- **WHEN** a shard whose content places `@detail.Defer(id, Spinner())` renders again
- **THEN** the answer holds the detail's content between ordinary shard comments and no spinner

#### Scenario: Signal after a deferred shard
- **WHEN** shard P places `@child.Defer(F)` with a `State` in F, then creates `y := State(ctx, "")`, and the visitor changed y before P renders again
- **THEN** y has the identity `1:1` in both renders and keeps the visitor's value

### Requirement: A deferred load that fails
When a deferred shard's load fails, the fallback SHALL stay, the failure
SHALL be reported in the console as for any shard request, and the shard's
failure state SHALL be set as "Failure state of a shard" says. No request
SHALL be sent again until a signal argument changes or the shard is
refreshed.

#### Scenario: Server error
- **WHEN** a deferred shard's load answers 500
- **THEN** the fallback stays, the console reports the failure, and no further request is sent until a signal argument changes

### Requirement: Deferred shards without JavaScript
Without JavaScript, the fallback SHALL be what the page shows in the
deferred shard's place.

#### Scenario: Scripts off
- **WHEN** a page with `@report.Defer(Note())` is loaded with scripting off
- **THEN** the note is shown and no shard request is sent

### Requirement: Shard options at registration
`ui.NewShard0` to `ui.NewShard3` SHALL take, after the component function,
any number of `ui.ShardOption` values, an interface made by `ui.Debounce`,
`ui.Every`, `ui.Live` and `ui.TimeLimit`; `ui.TimeLimit` is also an option of
procedures, forms and resources, the others of shards and resources only. A
shard without options SHALL behave and render exactly as before. An option
kind given twice SHALL make the constructor panic, naming the shard.

#### Scenario: Registration with an option
- **WHEN** a program declares `ui.NewShard1("hello.results", Results, ui.Debounce(300*time.Millisecond))`
- **THEN** it starts and `@results.Component(query)` renders the component in place

#### Scenario: Same option twice
- **WHEN** a shard is created with `ui.Every(time.Second), ui.Every(2*time.Second)`
- **THEN** the program panics while starting, naming the shard

#### Scenario: Live given twice
- **WHEN** a shard is created with `ui.Live(), ui.Live()`
- **THEN** the program panics while starting, naming the shard

### Requirement: Option limits
`ui.Debounce(d)` SHALL panic unless 1 ms <= d <= 10 s, and `ui.Every(d)`
unless 1 s <= d <= 24 h; both SHALL round to whole milliseconds. The limits
SHALL be those of the shared table `browser/testdata/shards.json`.

#### Scenario: Polling too fast
- **WHEN** a program calls `ui.Every(100*time.Millisecond)`
- **THEN** it panics, naming the minimum of 1 s

### Requirement: Debounced requests
For a shard registered with `ui.Debounce(d)`, a change of a signal argument
SHALL send the request only after `d` passed without a further change of its
signal arguments, with the values current then. The signal and the bindings
that read it SHALL update at once. `Pending()` SHALL be true from the change
until the answer for the latest values is shown. `Refresh()`, a deferred or
lazy load and polling SHALL NOT wait for the delay. A change of an argument
SHALL send nothing and end a waiting delay while a request of the instance is
queued, or while the latest request sent, under way or with its answer shown,
carries the current argument values: a refresh covers the changes of its own
turn, before or after the call. A change so covered SHALL send nothing only
when nothing is owed to its waiting delay. What arrives during the wait (a
poll that comes due, a shard shown while a poll was due (a hidden document
made visible), a live frame) is owed only when no request is in flight, a
request in flight being one under way and not waiting between two tries: then
the waiting request SHALL be sent although the values are covered, and polling
SHALL go on afterwards. With a request in flight, a poll SHALL send nothing,
the end of that request scheduling the next poll, and a frame SHALL be
followed once after that request, as without the wait: a change back to the
covered values then sends nothing and aborts nothing. A wait's request that
replaces the request in flight SHALL carry the frame that was to follow the
replaced request: nothing is sent after it for that frame, and each frame's
completion SHALL be reported exactly once. A request in flight that fails and
rests while a poll is due owes nothing to the wait: a change back sends
nothing, the retry carries the poll, and its end schedules the next. `cancel`
during a wait with a frame pending SHALL end the request in flight as any end
does, and the frame's follow-up is asked for through the queue of the requests
caused by frames (capability `live-shards`, "Requests caused by frames are
bounded"): where its turn comes during the wait, it SHALL send nothing and
hold no place, and the wait's request carries the frame. The argument values a
shard remembers as sent SHALL be those of a request whose answer will be shown
or was shown: they SHALL be forgotten before any request is aborted, by a
request that replaces it, `cancel`, `forget`, a ride and the release of the
shard's owner, and by a request refused as too large; a late answer of an
aborted request SHALL NOT be shown and SHALL remember nothing, and after any
of these the same values SHALL be sent again.

#### Scenario: Burst of keystrokes
- **WHEN** a visitor types `golang` into a field bound to the argument of a shard with a debounce of 300 ms, one key every 100 ms
- **THEN** one shard request is sent, 300 ms after the last key, carrying `golang`

#### Scenario: Spinner while typing
- **WHEN** the first key is typed
- **THEN** `results.Pending()` is true at once, and stays true until the answer for `golang` is shown

#### Scenario: Refresh skips the delay
- **WHEN** a handler runs `results.Refresh()` while a debounced change waits
- **THEN** one request is sent in the next flush and none when the delay would have ended

#### Scenario: A change and a refresh in one turn
- **WHEN** an effect or a handler sets an argument of a debounced shard and calls `results.Refresh()`, in either order
- **THEN** one request carrying the new value is sent at once, and none after the delay (`shard.refreshTurn.test.mjs`)

#### Scenario: A change after the refresh's turn
- **WHEN** a handler calls `results.Refresh()` and sets an argument in a later task
- **THEN** the refresh's request carries the old value, and one more carrying the new value follows the delay

#### Scenario: A change undone while waiting
- **WHEN** the argument changes and changes back to the values of the request last sent within the delay
- **THEN** no request is sent, and a request that failed is asked again when its values come back

#### Scenario: A poll due during the wait
- **WHEN** a shard with `ui.Every(5s)` and a debounce of 300 ms has its argument changed 100 ms before a poll would come due, and changed back 100 ms after the poll came due
- **THEN** the poll came due during the wait and sent nothing; the change back sends the waiting request at once, with the values covered, and polling goes on at the interval after it (`browser/test/coveredOwed.test.mjs`: `1: a poll skipped for a debounced wait is sent when the change is undone`)

#### Scenario: A hidden poll shown during the wait
- **WHEN** a poll comes due while the document is hidden, the document becomes visible during a debounced wait of the shard, and the argument changes back
- **THEN** the shown poll sent nothing during the wait; the change back sends the waiting request at once, and polling goes on at the interval after it (`browser/test/coveredOwed.test.mjs`: `1: a hidden poll shown during a debounced wait is sent when the change is undone`)

#### Scenario: Too large, then the values again
- **WHEN** a request for `v` is under way, an argument then takes a value too large for a request, and then `v` again
- **THEN** the request for `v` was aborted, the refusal is reported once, and `v` is sent again and shown (`browser/test/coveredOwed.test.mjs`: `3: a request aborted by one too large to send no longer covers its values`)

#### Scenario: A poll due while a request is in flight during the wait
- **WHEN** a shard with `ui.Every(5s)` and a debounce of 300 ms has a request for `a` in flight, its argument changes to `b`, a poll comes due during the wait, and the argument changes back to `a`
- **THEN** nothing is sent and nothing is aborted; the answer of `a` shows, and the next poll is sent at the interval after that request's end (`browser/test/coveredOwed.inFlight.test.mjs`: `a poll due while a request is in flight during a wait waits for that request when the change is undone`)

#### Scenario: A poll due while a request is in flight, the wait's request replaces it
- **WHEN** the same shard has a request for `a` in flight, its argument changes to `b`, a poll comes due during the wait, and the argument stays `b`
- **THEN** the request for `a` is aborted when the wait ends, the wait's request for `b` is sent and carries the poll, and the next poll is sent at the interval after its end (`browser/test/coveredOwed.inFlight.test.mjs`: `a poll due while a request is in flight during a wait is carried by the wait's request`)

#### Scenario: A poll due, the request in flight rests
- **WHEN** a poll comes due during a wait while a request for `a` is in flight, that request then fails without an answer, and the argument changes back to `a`
- **THEN** the change back sends nothing; the retry, 100 ms after the failure, carries the poll, and the next poll is sent at the interval after the retry's end (`browser/test/coveredOwed.inFlight.test.mjs`: `a poll due while a request is in flight during a wait is carried by its retry when it rests and the change is undone`)

#### Scenario: A poll due during a wait while a request rests, the change is undone
- **WHEN** a shard with `ui.Every(5s)` and a debounce of 300 ms has a request for `a` that got no answer to its tries and rests before its next retry (10600 ms), its argument changes to `b` at 9850 ms, a poll comes due at 10000 ms, and the argument changes back to `a` at 10050 ms
- **THEN** the poll sent nothing of its own; the change back sends the waiting request for `a` at once, which aborts the resting request and replaces its retry (none is sent at 10600 ms); its answer shows, and polling goes on at the interval after its end, at 15600 ms and 20600 ms (`browser/test/coveredOwed.resting.test.mjs`: `a poll that comes due while a request rests during a wait sends the waiting request in place of the retry when the change is undone`)

#### Scenario: A poll due during a wait while a request rests, the argument stays
- **WHEN** the same shard has the same request resting, its argument changes to `b` at 9850 ms, a poll comes due at 10000 ms, and the argument stays `b`
- **THEN** the wait's request for `b` is sent when the wait ends, at 10150 ms, aborts the resting request and carries the poll: no retry is sent at 10600 ms, its answer shows, and polling goes on at 15600 ms and 20600 ms (`browser/test/coveredOwed.resting.test.mjs`: `a poll that comes due while a request rests during a wait is carried by the wait's request when the argument stays`)

#### Scenario: A cancel while a poll is due and a frame pending
- **WHEN** a poll comes due and a frame arrives during a wait while a request is in flight, that request is cancelled before the wait ends, and a place is free for the frame's follow-up
- **THEN** the cancelled request's end sends nothing and no place is held; the wait's request is sent when the wait ends and carries the frame and the poll, and the next poll comes at the interval after it (`browser/test/coveredOwed.inFlight.test.mjs`: `a cancel during a wait with a poll due and a frame pending reschedules the poll and leaves the frame to the wait's request`)

#### Scenario: After a cancel, the values sent are sent again
- **WHEN** a page swap cancels the request in flight of a debounced shard in the layout and puts the destination's content in place, and the argument then changes to another value and back to the values of the cancelled request
- **THEN** the values are sent again after the delay, and the cancelled request's late answer is not shown (`browser/test/sentArgs.abandoned.test.mjs`: `after a page swap cancels the request in flight, a change back to its values sends`)

#### Scenario: After a placement forgets the instance, the values shown are sent again
- **WHEN** a page swap puts the destination's content in place of a shard whose request for `1` was answered, and the argument then changes to `2` and back to `1`
- **THEN** a request for `1` is sent again after the delay and its answer is shown (`browser/test/sentArgs.abandoned.test.mjs`: `after a page swap puts the destination's content in place, a change back to the values shown sends`)

#### Scenario: After the owner's release, a new instance sends the values sent
- **WHEN** a body swap releases the instance whose request for `1` is in flight and binds a new instance at the same place, and its argument changes to `2` and back to `1`
- **THEN** a request for `1` is sent again after the delay, the released instance's late answer is not shown, and the new one's answer is shown (`browser/test/sentArgs.abandoned.test.mjs`: `after a body swap releases the instance, the new one at its place sends a change to the values sent`)

### Requirement: Polling
For a shard registered with `ui.Every(d)`, each instance on the page SHALL
render again its current interval after its last request ended, the first
time `d` later by a random part of up to a tenth of `d`. A request SHALL
never be sent by the timer while one of the instance is queued or under way.
A poll that comes due while a debounced wait of the instance runs and no
request of the instance is in flight SHALL be sent by the wait's request, and
when that wait ends without a request, since the argument came back to the
values of the request last sent, SHALL be sent at once. A poll that comes due
while a request is in flight SHALL send nothing: that request's end schedules
the next poll (Debounced requests).
The timer SHALL stop when the instance's part of the page is released. A
poll SHALL NOT empty navigation's cache of fetched pages.

#### Scenario: Live counter
- **WHEN** a page places a shard registered with `ui.Every(5*time.Second)` and stays visible for 16 s without other requests
- **THEN** three requests are sent, at about 5, 10 and 15 s, each up to 0.5 s later

#### Scenario: Released
- **WHEN** the shard's parent renders again without it, or the visitor navigates away
- **THEN** no further poll is sent

#### Scenario: Fast while a job runs
- **WHEN** a shard registered with `ui.Every(10*time.Second)` answers its first poll with `X-Templstack-Poll: 1000`
- **THEN** the next poll comes about 1 s after that answer

### Requirement: Polling pauses and backs off
While the document is hidden no poll SHALL be sent; a poll that came due
SHALL be sent when the document becomes visible. After a failed request the
wait SHALL double, up to 8 times the current interval, and return to the
interval after a success. After an answer with a 4xx status other than 408
and 429, polling SHALL stop until the next argument change or `Refresh()`. A
current interval of zero SHALL stay zero after a failure.

#### Scenario: Hidden tab
- **WHEN** the document is hidden for a minute and then shown
- **THEN** no request is sent while it is hidden and one is sent when it is shown

#### Scenario: Failures
- **WHEN** polls of a 5 s shard keep failing
- **THEN** the waits are 10, 20, 40, 40 s, and after one success 5 s again

#### Scenario: Signed out
- **WHEN** a poll is answered with 401 after the visitor signed out in another tab
- **THEN** no further poll is sent until the shard's arguments change or it is refreshed

#### Scenario: Stopped shard fails a refresh
- **WHEN** a shard whose last answer named `X-Templstack-Poll: 0` is refreshed and the request fails
- **THEN** no poll is scheduled

### Requirement: Lazy placement
`@results.Lazy(args..., fallback)` on `ui.Shard0` to `ui.Shard3` SHALL place
the shard as `Defer` does, with the word `lazy` in place of `defer`. The
browser SHALL load it when the first element of its fallback comes within
200 px of the viewport, through `IntersectionObserver`. Without an element in
the fallback or without `IntersectionObserver`, it SHALL load when bound, as
a deferred shard. Inside a render again `Lazy` SHALL render like `Component`.

#### Scenario: Below the fold
- **WHEN** a page places `@comments.Lazy(post, Placeholder())` far below the viewport
- **THEN** no request is sent at page start, and one when the visitor scrolls the placeholder into view

#### Scenario: No observer
- **WHEN** the browser has no `IntersectionObserver`
- **THEN** the shard is requested as soon as the page is bound

#### Scenario: In a render again
- **WHEN** a shard whose content places `@detail.Lazy(id, Spinner())` renders again
- **THEN** the answer holds the detail's content between ordinary shard comments and no spinner

### Requirement: A lazy shard before its first load
Before a lazy shard's first load, `Refresh()` and changes of its arguments
SHALL send nothing; the load SHALL carry the values current then.

#### Scenario: Refreshed before it is seen
- **WHEN** a procedure's answer names a shard placed lazily fifty times below the fold
- **THEN** no request is sent until an instance comes near, and that instance's load carries the current arguments

### Requirement: Kept elements
An element with an `id` or a `data-templstack-key` that a template marks with
`{ Keep()... }` SHALL be left as it is, with its subtree, when a shard's
answer has an element with the same key, name and namespace that the answer's
template marks with `Keep()` too, among siblings whose keys do not repeat. No
attribute of it SHALL be written and no child changed; the answer's version
SHALL be dropped. This SHALL hold for a `script`, an `iframe` and an element
hosting a shadow root as well.

#### Scenario: Playing video
- **WHEN** a shard holds `<video id="intro" { Keep()... }>` and renders again with the same element
- **THEN** the video element is the same node, still playing, and its sibling shows the new content

#### Scenario: Empty key
- **WHEN** a kept element's key is `data-templstack-key=""`
- **THEN** it follows the answer like any element

#### Scenario: Answer drops the mark
- **WHEN** the answer's element with that `id` is not marked with `Keep()`
- **THEN** the element follows the answer

#### Scenario: Frame with another source
- **WHEN** a kept `iframe` is answered with the same kept `iframe` whose `src` differs
- **THEN** the old frame stays, with its document, and nothing is loaded

### Requirement: The mark carries the render's token
`Keep()` SHALL write `data-templstack-keep` with the token of the render that
wrote it, followed by the names of the list form. The runtime SHALL count a
mark only when it carries the token of the render it came with (the page's
when the page is bound, the answer's on the answer's side of an update), and
SHALL ignore any other `data-templstack-keep`, reporting it once in
development mode.

#### Scenario: Planted mark
- **WHEN** user HTML in a shard writes `<div id="player" data-templstack-keep>` and a later answer renders the server's own `#player` with `Keep()`
- **THEN** the planted element is not kept: the server's element is shown

#### Scenario: Plain attribute in a template
- **WHEN** a template writes `data-templstack-keep` as a plain attribute instead of `Keep()`
- **THEN** the element is bound and updated as any other, and in development mode the console says to write `Keep()`

### Requirement: Verified elements are remembered
The runtime SHALL remember each element whose mark it verified, also when it
moves, and SHALL keep an element only when the element on the page has a
verified mark, unchanged since, and the answer's mark verifies against the
answer's token.

#### Scenario: Mark of another render
- **WHEN** an answer's element carries the mark with the page's token instead of the answer's
- **THEN** it is not kept, and the visitor's element follows the answer

### Requirement: Kept attributes
An element marked with `{ Keep("class", ...)... }` SHALL be updated in place
as usual, except that each listed attribute SHALL keep the value, or the
absence, it has on the visitor's element, when that element has a verified
mark too. The list SHALL be the answer's element's. An element the update
would replace SHALL be replaced, the list notwithstanding.

#### Scenario: Toggled class
- **WHEN** a script set `class="open"` on `<nav id="menu" class="closed" { Keep("class")... }>` and the shard renders again with new links
- **THEN** the menu keeps `class="open"` and shows the new links

#### Scenario: Removed attribute stays removed
- **WHEN** the visitor's element lacks a listed attribute that the answer has
- **THEN** the element still lacks it after the update

### Requirement: Names a list keeps
`Keep` SHALL take only `class`, `hidden`, `open`, names starting with `aria-`
but `aria-current`, and names starting with `data-` but every name starting
with `data-ts` or `data-templstack`, each written as a string constant in
lower case. `templstack generate` SHALL refuse any other name with an error
at its position; a mark that holds one anyway (written by Go code) SHALL have
it ignored by the runtime, and reported once per shard in development mode.

#### Scenario: Refused name
- **WHEN** a template writes `{ Keep("href")... }`
- **THEN** `templstack generate` fails with an error at the name that says which names Keep keeps

### Requirement: Shard failures reach the error hook
The error hook SHALL be told, after the answer is written, of a shard
rendered again that returns an error or panics, whose redirect destination is
refused, or that gives `ui.Fail` a status outside 400 to 599: kind `shard`,
the shard's name, status 500. A shard that fails in a page's first render
SHALL be reported as a failure of the page.

#### Scenario: Panicking shard
- **WHEN** a request renders `hello.results` again and its component panics
- **THEN** the answer is 500 without detail, and the hook is told once with kind `shard`, name `hello.results` and status 500

#### Scenario: Shard in a page's first render
- **WHEN** a shard placed in a page panics while the page renders
- **THEN** the hook is told with kind `page`, not `shard`

### Requirement: Shard answers that are not failures
The error hook SHALL NOT be told of a shard's content, a redirect, a status
chosen with `ui.Fail`, a refused shard request (400, 403, 404, 405, 413,
415), a sent value that fails to decode during the render, or an instance
nested too deep.

#### Scenario: Chosen status
- **WHEN** a shard rendered again renders `@ui.Fail(401)`
- **THEN** the answer is 401 and the hook is not told

#### Scenario: Client gone during the render
- **WHEN** the client goes away while a shard renders again and its content returns the context's error
- **THEN** the hook is not told

#### Scenario: Value that does not decode
- **WHEN** a shard request sends a value of its own scope that fails to decode during the render
- **THEN** the answer is 400 and the hook is not told

### Requirement: Optimistic values stay in the browser
A layer on a signal that is an argument of a shard, or a signal of a shard's
scope, SHALL NOT make the shard render again. Every shard request SHALL carry
signal values, never layers, so the server receives the same requests with
and without `SetOptimistic`. The server-values-win rule SHALL compare values
only: a layer is not a change by the visitor.

#### Scenario: Layer on an argument
- **WHEN** a handler layers `query`, an argument of `hello.results`, with `go` and then awaits a call
- **THEN** no shard request is sent until `query`'s value changes

#### Scenario: Request during a layer
- **WHEN** a shard request is sent while `query` holds `g` and shows the layer `go`
- **THEN** the request carries `g`

#### Scenario: Server value under a layer
- **WHEN** a shard's new content brings a server value `true` for a scope signal that shows a layer `true` over the value `false`
- **THEN** the value becomes `true` and no follow-up request is sent because of the layer

### Requirement: New content shows live layers
A binding that reads a signal with a live layer SHALL show the layer from
its first run, writing over what the server rendered, and the layer SHALL
NOT count as a kept value.

#### Scenario: Refresh lands before the run ends
- **WHEN** a shard renders again while a handler that layered `done` with `true` still awaits a second call, and the server rendered `done` as `false`
- **THEN** the new content shows `true` and no follow-up request is sent

### Requirement: Shard requests of another build are refused
A shard request whose `X-Templstack-Page` names another build than the
server's SHALL be answered `412 Precondition Failed` with `X-Templstack-Page`
naming the server's build, before its body is read; the shard SHALL NOT
render and no sent value SHALL be restored.

#### Scenario: Identities of an older build
- **WHEN** a page of build `b1` asks for a shard after the server was deployed as `b2`
- **THEN** the answer is 412 and no value of the request reaches a signal

### Requirement: View transitions around a shard morph
A shard's new content SHALL be put in place inside a view transition of type
`shard` when an element around the shard, the `html` element excluded,
carries `data-templstack-transition` with any value but `off`, and `off` is
not on it or an ancestor; the cases of "When no view transition starts" of
`client-navigation` SHALL apply. An answer that is superseded, or whose
shard was released before the update ran, SHALL change nothing.

#### Scenario: Results that fade
- **WHEN** a shard sits inside `<section data-templstack-transition>` and renders again
- **THEN** the morph runs inside a view transition of type `shard`

#### Scenario: No frame rendered
- **WHEN** the browser does not call a shard transition's update within 500 ms
- **THEN** the new content goes in without a transition, as for a navigation ("A transition the browser does not start in time is abandoned" of `client-navigation`)

#### Scenario: Page-wide setting only
- **WHEN** only the `html` element carries the attribute and a shard renders again
- **THEN** no view transition is started for the morph

### Requirement: Focus inside a shard transition
Focus and the selection of a focused element in the shard SHALL be restored
inside the transition's update, so the visitor's typing is not interrupted.

#### Scenario: Typing in a search shard
- **WHEN** a visitor types in an input inside a shard that opted in and the shard renders again
- **THEN** the input keeps focus and its caret position

### Requirement: Which shard updates are animated
Every update of a shard that opted in SHALL be a candidate, the first load of
a deferred or lazy part included. An answer whose content, the render's token
and its signal table aside, equals the content the shard last received SHALL
be put in place without a view transition, its table applied. An optimistic
guess SHALL never start one.

#### Scenario: Unchanged poll
- **WHEN** a polled shard that opted in receives the same rows it shows
- **THEN** no view transition is started

#### Scenario: Deferred part arrives
- **WHEN** a deferred shard inside `<section data-templstack-transition>` loads
- **THEN** the fallback turns into the content inside a view transition of type `shard`

#### Scenario: Same markup, another table
- **WHEN** a shard that opted in receives an answer whose markup equals the last one and whose table holds another value for a count of renders no marker reads
- **THEN** no view transition is started

### Requirement: Kept elements in a transition
A whole kept element that takes part in an animated update and has no
`view-transition-name` of its own SHALL get a temporary name `templstack-keep-N`,
unique in the document, before the transition starts, removed when the
transition finished or was skipped.

#### Scenario: Playing video in a shard
- **WHEN** a shard that opted in holds `<video id="intro" { Keep()... }>` and renders again
- **THEN** the video has a `view-transition-name` during the transition and none after it

### Requirement: Poll interval chosen by the render
`ui.PollIn(d)` SHALL be a component that renders nothing and asks for the
next poll of the shard rendering it in `d`. A shard answer of a render that
asked SHALL carry `X-Templstack-Poll` with the wait in whole milliseconds:
0 for zero, 1000 for less than 1 s, 86400000 for more than 24 h. Several
asks SHALL give the shortest positive wait, or 0 when all asked for zero.

#### Scenario: Running job
- **WHEN** a polled shard renders `@ui.PollIn(time.Second)` because a job runs
- **THEN** its answer carries `X-Templstack-Poll: 1000`

#### Scenario: Two asks
- **WHEN** one render asks for `ui.PollIn(0)` and `ui.PollIn(5*time.Second)`
- **THEN** the answer carries `X-Templstack-Poll: 5000`

#### Scenario: Below the minimum
- **WHEN** a render asks for `ui.PollIn(200*time.Millisecond)`
- **THEN** the answer carries `X-Templstack-Poll: 1000`

### Requirement: Where a poll request counts
`ui.PollIn` SHALL count only in the scope of the shard whose request is
answered, not inside a shard nested in it, and SHALL do nothing in a page's
first render. It SHALL fail the render, as a failing component does, when
rendered outside every shard, in a shard registered without `ui.Every`, or
with a negative `d`.

#### Scenario: Page's first render
- **WHEN** a page places a polled shard that renders `@ui.PollIn(time.Second)`
- **THEN** the page renders and its first poll waits the interval of `ui.Every`

#### Scenario: Shard without Every
- **WHEN** a shard registered without `ui.Every` renders `@ui.PollIn(time.Second)`
- **THEN** the render fails with an error naming the shard and `ui.Every`

#### Scenario: Nested shard asks
- **WHEN** a polled shard's render again places a nested polled shard that renders `@ui.PollIn(time.Second)`
- **THEN** the outer answer carries no `X-Templstack-Poll` for that ask

### Requirement: Poll header in the browser
The current interval of a polled instance SHALL be the one the last
successful answer named, or `d` when it named none. The browser SHALL take `X-Templstack-Poll` from a successful answer (200, or
204 unchanged) of a polled shard when it is 0 or a whole number from 1000 to
86400000, and SHALL otherwise ignore it, reported once per instance in
development mode. Zero SHALL send no poll until the next argument change,
`Refresh()` or frame of a live shard.

#### Scenario: Stopped until refreshed
- **WHEN** an answer carries `X-Templstack-Poll: 0`
- **THEN** no poll is sent, and after a `Refresh()` the interval is that of the refresh's answer

#### Scenario: Answer without the header
- **WHEN** an answer of a shard registered with `ui.Every(10*time.Second)` carries no `X-Templstack-Poll` after one that carried `1000`
- **THEN** the next poll comes about 10 s after it

#### Scenario: Malformed value
- **WHEN** an answer carries `X-Templstack-Poll: 1e3`
- **THEN** the next poll waits the interval of `ui.Every`

### Requirement: Digest of a shard answer
A successful render again SHALL also carry `X-Templstack-Digest`: the first
16 bytes of the SHA-256 of the content as sent, its signal table without the
entries of shard state no marker captures, with that render's token removed
when it has one and each ` nonce="N"` of the render's own nonce N written as
` nonce=""`, as 22 characters of unpadded base64url, so two renders of the
same content have one digest.

#### Scenario: Same rows, new token
- **WHEN** a shard renders the same rows twice, each render with its own token
- **THEN** both answers carry the same `X-Templstack-Digest`

#### Scenario: Script with a per-request nonce
- **WHEN** a shard renders the same `<script nonce="N">` content twice under a middleware that sets a new nonce per request
- **THEN** both answers carry the same `X-Templstack-Digest`

#### Scenario: Render without a token
- **WHEN** a shard's render carries no token
- **THEN** the digest is of the content as sent

#### Scenario: Count of renders no marker reads
- **WHEN** a shard whose markup never changes counts its renders in a `State` no marker captures, and a poll carries the digest of the last answer
- **THEN** the answer is 204, the browser keeps its value and sends it with the next request, and the server goes on from it

### Requirement: Unchanged answer
A shard request whose `X-Templstack-Digest` equals the digest of its new
render SHALL be answered 204 with that `X-Templstack-Digest`,
`Cache-Control: no-store`, `X-Templstack-Poll` when the render asked, no
body and no token. The checks, middleware and render SHALL run as for any
request; a digest of another form SHALL be ignored.

#### Scenario: Poll of an idle list
- **WHEN** a poll carries the digest of the content it shows and the rows did not change
- **THEN** the answer is 204 with the same `X-Templstack-Digest` and no body

#### Scenario: Changed rows
- **WHEN** a poll carries the digest of the old rows and a row was added
- **THEN** the answer is 200 with the new content and its digest

#### Scenario: Redirect wins
- **WHEN** a request carries a digest and the render redirects
- **THEN** the answer is the shard redirect answer

### Requirement: The browser sends a digest
The browser SHALL send `X-Templstack-Digest` only with the digest of the
last answer it applied to that instance, and only when the request's
arguments and signal values equal those the instance held right after that
answer was applied with nothing kept.

#### Scenario: Visitor typed since
- **WHEN** the visitor changed a signal of the shard's scope after the last answer was applied
- **THEN** the next request carries no digest

#### Scenario: First load
- **WHEN** a deferred shard loads
- **THEN** the request carries no digest

### Requirement: Unchanged answer in the browser
On a 204 answer whose `X-Templstack-Digest` equals the digest it sent, the
browser SHALL leave the content and its bindings as they are, start no view
transition, dispatch no `templstack:shard`, and end the request as a
success. Any other 204 without a redirect header SHALL be a malformed
response.

#### Scenario: Unchanged poll
- **WHEN** a poll is answered 204 with the digest it sent
- **THEN** no node of the shard changes, `Pending()` turns false, `Failed()` is empty and no `templstack:shard` is dispatched

#### Scenario: Forged 204
- **WHEN** a shard request without a digest is answered 204 with `X-Templstack-Digest`
- **THEN** the content stays and `Failed()` reads `malformed response`

### Requirement: Script changes survive an unchanged answer
Text and attributes that a script changed inside a shard SHALL stay after an
unchanged answer, since nothing is morphed; a changed answer SHALL reset
them as before.

#### Scenario: Script set a class
- **WHEN** a script added `class="open"` to an element of a polled shard and the next poll is answered as unchanged
- **THEN** the element keeps `class="open"`

### Requirement: A shard answer ends with its signal table
A successful render again whose markers captured a signal or derived value,
or whose content created a signal with `State` in the instance's scope or in
a shard nested in it, SHALL end its content with the signal table of that
render, carrying the token of the `X-Templstack-Token` header. Its entries
SHALL cover the arguments, the scope's signals and those of nested shards
that the content's markers capture, and every signal `State` created in the
scope and in nested shards.

#### Scenario: Table of the answer
- **WHEN** a shard whose argument is the page's signal `0` renders again and its content creates the scoped signal `1:0`
- **THEN** the answer ends with one signal table, with the header's token, holding entries `0` and `1:0`, and its markers refer to them as `[0]` and `["1:0"]`

#### Scenario: Content without signals
- **WHEN** a shard whose content captures no signal and creates none renders again
- **THEN** the answer holds no signal table

#### Scenario: Content with uncaptured state only
- **WHEN** a shard whose markers capture no signal renders again and creates `State(ctx, true)` as `1:0`
- **THEN** the answer ends with a signal table holding `["1:0","b",true]` and no marker refers to it

### Requirement: Shard requests do not change with the table
A shard's request SHALL carry, for a signal argument, `[id, TYPE, value]`
with the browser's current value, and the scope's signals as before; the
start comment's argument `[id]` SHALL be resolved in the table of the render
that placed the shard.

#### Scenario: Argument changed by the visitor
- **WHEN** a shard placed with `[0]` for a query signal whose table entry is `[0,"t","go"]` renders again after the visitor typed `gol`
- **THEN** the request's first argument is `[0,"t","gol"]`

### Requirement: Shard state of a type that does not travel
State created inside a shard of a type the codec does not carry (`int64`,
`time.Time`, a map, a pointer that is no optional value (`*bool`, `*int`,
`*float64` and `*string` are), an interface, a struct with an unexported,
embedded or tagged field) SHALL fail the shard's first render with an error
that names the signal, the type and the shard instance, whether or not a
marker captures it, as it could never keep its value.

#### Scenario: Type that does not travel
- **WHEN** a shard's component creates `State(ctx, map[string]int{})`, read by Go code only
- **THEN** the page render fails with `rx.State: signal 1:0 of type map[string]int in shard instance 1: type map[string]int is not a value of the reactive vocabulary; a shard request sends this signal back and could not carry it`

### Requirement: Elements whose inline handler changes
An element whose response has an inline event handler attribute (a name
starting with `on`, in no namespace) that the element lacks or holds with
another value SHALL NOT be kept: writing a handler is a Trusted Types sink.
An element that only loses a handler SHALL be kept, the attribute removed.
A whole `Keep()` mark SHALL override this, as "Kept elements" says.

#### Scenario: Changed inline handler
- **WHEN** unkeyed rows hold `<button onclick="del(1)">` and the response, after a delete, renders `<button onclick="del(2)">` at that place, under `require-trusted-types-for 'script'; trusted-types templstack`
- **THEN** the row is kept, the button from the response replaces the old one, no handler attribute is written, and a field typed into elsewhere in the shard keeps its text and focus

#### Scenario: Handler removed
- **WHEN** a kept position holds `<button onclick="x()">` and the response renders `<button>`
- **THEN** the button is kept and its `onclick` removed

### Requirement: Names of procedures and shards in the browser follow the server's rule
The browser SHALL take a procedure's name (a payload entry) and a shard's name (a
start comment) only if it is of the server's rule of names, `[A-Za-z0-9][A-Za-z0-9._-]*`,
since the name is the last segment of its request's address and `..` would
resolve to the directory above the endpoint. A start comment whose name is outside
the rule SHALL be malformed; a procedure entry whose name is outside it SHALL skip
its binding with an error that says `skipped`, send no request, and not be read as an
entry (`procedure expected`). The marker's reader and the policy's rule SHALL agree
for every name.

#### Scenario: A shard's start comment
- **WHEN** the comments `app.cards 1 []`, `.. 1 []`, `. 1 []`, `a/b 1 []`, `-a 1 []` and `a?b 1 []` are read
- **THEN** the first reads the name `app.cards`, the others throw an error naming the name, and for `a`, `A1.b-c_d`, `0`, `a.`, `.a`, `_a`, `a:b`, `a%2F`, `é` and `""` the marker's reader and `isShardName` give the same answer (`browser` `runtime.defer.test.mjs`: `a start comment whose name is outside the rule of names is malformed`)

#### Scenario: A procedure entry
- **WHEN** an entry names `..`, `.`, `a/b`, `a b`, `-a` or `a?b`, as a name alone, with a policy, or with a policy and resources, and its button is clicked
- **THEN** no request is sent, an error that says `skipped` is reported, and the entry is no procedure entry (`browser` `runtime.policy.test.mjs`: `a procedure entry whose name is outside the rule of names skips its binding`)

#### Scenario: The path
- **WHEN** a procedure named `A1.b-c_d` is called
- **THEN** the request goes to `/_templstack/call/A1.b-c_d` (`browser` `runtime.procedure.test.mjs`: `the procedure name is the last segment of the path`)

### Requirement: Request state bound after it moved
A binding that reads the page's state of a form, a procedure or a shard
(pending, failure, errors) and whose first run comes after that state left its
value at rest SHALL write on its first run and show the current state, wherever
it stands: after a deferred shard or a view's island whose load started first,
or in a block that opens after a load, a failed load or a refresh. At rest the
first run SHALL change nothing. The state of a shard SHALL be per page and per
shard name: with two placements of one shard, `Pending()` SHALL be true while
either loads and `Failed()` SHALL be the last failure.

#### Scenario: Placed after an island whose load started
- **WHEN** a view's two placements of `app.cards` are loading and a `Pending()` of the handle binds after them, then a block that reads it opens, and the first load fails and then the second
- **THEN** both show `busy` until the second load ends, `Failed()` shows `status 500` from the first failure, and both show `idle` after the second (`browser` `blockIsland.lateState.test.mjs`: `a Pending() bound after its island's load started shows busy, then idle when the loads end`)

#### Scenario: After a deferred shard on a server page
- **WHEN** a server-rendered page's `Pending()` stands after a deferred shard whose request is under way
- **THEN** it shows `busy` until the answer is applied, then `idle` (`browser` `blockIsland.lateState.test.mjs`: `on a server page, a Pending() after a deferred shard shows busy while it loads`)

#### Scenario: A block that opens after a load or a refresh
- **WHEN** a block reading `Pending()` and `Failed()` opens after the island loaded, after a failed load, or while a refresh runs
- **THEN** it shows `idle` and an empty failure, `idle` and the failure, or `busy` and then `idle` when the refresh ends (`browser` `blockIsland.lateState.test.mjs`: `a block that opens after the island loaded shows idle; a refresh then turns it busy and back`, `a block that opens after a failed load shows Failed() and idle`, `a block that opens after a refresh started shows busy, then idle when it ends`)

### Requirement: Shard requests asked again after a network failure
A shard request, of any kind (a signal change, `Refresh`, a deferred or lazy
first load, a poll), whose fetch failed without an answer SHALL be sent
again by the runtime after 100, 200, 400, 800 and 1600 ms (each wait with a
random part of up to a tenth), five retries, with the same body, while it
is the latest request of the instance and the instance is on the page.
Meanwhile `Pending()` SHALL stay true, `Failed()` keep its value, and nothing
be reported. When the last retry gets no answer either, the request SHALL
fail as before: `Failed()` `network`, one console line, one
`templstack:error`, and nothing more sent. An answer of any status, a
request the runtime aborted and a body that fails while it is read SHALL NOT
be sent again. A release SHALL drop a waiting retry. A poll sent again SHALL
NOT change the poll's schedule.

A request waiting between two tries is not a request under way: a change of
an argument, `Refresh()`, a frame of a live shard and a call that carries the
instance each SHALL send their own request at once, after the delay for a
change of a debounced shard, and drop the waiting retry; one of them that
starts while a try is under way SHALL abort it and its late answer SHALL be
ignored (a frame follows it once instead, as it follows any request under
way). A retry's waits SHALL be its own, never the shard's debounce. An
argument that changes and changes back while the request is retried SHALL be
covered by the retry: nothing more is sent, one request beyond the failures;
when the retries are used up the values sent are forgotten, and a change
away and back SHALL send again. A retry already set to send the old values
SHALL still go during a debounce, as a request already in flight would. A
poll SHALL be neither doubled nor stopped by a retry, and its wait after its
last request SHALL be as for any poll (Polling pauses and backs off).

#### Scenario: One retry heals
- **WHEN** a shard request fails without an answer and its second send is answered
- **THEN** the second send goes out 100 ms later with the first one's body, the new content shows, and `Pending()` was true throughout with no console line and no `templstack:error` (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Retries used up
- **WHEN** a shard request and each of its five retries fail without an answer
- **THEN** the retries go out after 100, 200, 400, 800 and 1600 ms, then `Failed()` is `network`, the console reports once, `templstack:error` fires once with status 0 and the old content stays; nothing more is sent (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Newer request while a retry waits
- **WHEN** the shard's signal changes while a retry waits
- **THEN** the new request is sent, the waiting retry is dropped, and the newer answer shows with no failure (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Released while a retry waits
- **WHEN** the shard's owner is released while a retry waits
- **THEN** nothing more is sent and nothing is reported (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Aborted requests
- **WHEN** a request is aborted by a newer one or by a release
- **THEN** it is not sent again (`browser` `networkChange.shard.test.mjs`)

#### Scenario: An answer is not retried
- **WHEN** a request is answered 500, 404 or 412 (stale page)
- **THEN** it is sent once and fails as before (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Deferred and lazy first load
- **WHEN** the first load of a `defer` or `lazy` shard fails without an answer
- **THEN** it is sent again after 100 ms and its answer replaces the fallback (`browser` `networkChange.shard.test.mjs`)

#### Scenario: Poll
- **WHEN** a polled shard's request fails without an answer
- **THEN** it is sent again after 100 ms, only one poll is under way, and the next poll comes at the interval, not doubled (`browser` `networkChange.shard.test.mjs`)

#### Scenario: A change while a retry waits
- **WHEN** a shard's request fails without an answer and its argument changes 50 ms later
- **THEN** the new values are sent at once, the retry with the old values is never sent, and the answer shows with no failure and nothing reported (`browser` `retryTurn.shard.test.mjs`: `A1: a change while a retry waits sends the new values; the retry is dropped`)

#### Scenario: A change while a retry is under way
- **WHEN** an argument changes while a retry is in flight
- **THEN** the retry is aborted, the new values are sent at once, and the answer shows with no failure (`browser` `retryTurn.shard.test.mjs`: `A1: a change while a retry is under way aborts it and sends the new values`)

#### Scenario: A Refresh while a retry waits
- **WHEN** a handler runs `Refresh()` on the shard while a retry waits
- **THEN** a request is sent at once, the retry is dropped, and the answer shows with no failure (`browser` `retryTurn.shard.test.mjs`: `A4: a Refresh() while a retry waits sends at once; the retry is dropped`)

#### Scenario: A Refresh while a retry is under way
- **WHEN** a handler runs `Refresh()` on the shard while a retry is in flight
- **THEN** the retry is aborted and a request is sent at once, and the answer shows with no failure and nothing reported (`browser/test/retryTurn.shard.test.mjs`: `A4: a Refresh() while a retry is under way aborts it and sends at once`)

#### Scenario: A late answer of an aborted retry
- **WHEN** a retry is aborted by a change of an argument and its answer arrives all the same, before the newer one
- **THEN** the late answer is not shown, the newer answer shows, and a change back to the values of the aborted retry sends them again (`browser/test/retryTurn.shard.test.mjs`: `A1: a retry's answer that arrives after a change aborted it is not shown and covers nothing`)

#### Scenario: A debounced change while a retry waits
- **WHEN** a debounced shard's request fails and its argument changes while the first retry waits
- **THEN** the retry goes with the old values, and one request with the new values follows the delay, none beyond it (`browser` `retryTurn.shard.test.mjs`: `A2: a debounced change while a retry waits sends the new values once, after the debounce`)

#### Scenario: A debounce outlasts the retries
- **WHEN** a debounced shard's request and its retries fail while a changed value waits out a delay longer than the retries
- **THEN** the failure is reported once while the shard stays pending, and the new values are sent when the delay ends (`browser` `retryTurn.shard.test.mjs`: `A2: a debounced change outlasting the retries: the failure is reported, then the new values go`)

#### Scenario: A change undone while a retry waits
- **WHEN** a debounced shard's argument changes and changes back while a retry waits
- **THEN** nothing is sent beyond the retry, which answers (`browser` `retryTurn.shard.test.mjs`: `A3: a debounced change undone while a retry waits sends nothing more; the retry answers`)

#### Scenario: A change and its undoing, not debounced
- **WHEN** an argument of a shard without a debounce changes and changes back while a retry waits
- **THEN** each change sends its own request at once and the retry is dropped (`browser` `retryTurn.shard.test.mjs`: `A3: a change and its undoing while a retry waits, not debounced: each sends`)

#### Scenario: A change away and back after the retries
- **WHEN** a debounced shard's request and its five retries fail, and the argument changes away and back
- **THEN** one request is sent when the delay ends, and its answer shows (`browser` `retryTurn.shard.test.mjs`: `B: retries used up clear the values sent; changing away and back asks again`)

#### Scenario: The retry's waits are not the debounce
- **WHEN** a debounced shard's request fails without an answer
- **THEN** the retry goes after 100 ms, not after the delay, and `Pending()` is true with no failure meanwhile (`browser` `retryTurn.shard.test.mjs`: `C: a debounced request's retry waits the retry's waits, pending without a failure`)

#### Scenario: A change while a poll's retry waits
- **WHEN** a polled shard's poll fails and its argument changes while the retry waits
- **THEN** the new values are sent at once, no poll is doubled, and the next poll comes at the interval after that request (`browser` `retryTurn.shard.test.mjs`: `D: a change while a poll's retry waits sends the new values; the polls go on from its end`)

#### Scenario: A poll whose retries are used up
- **WHEN** a polled shard's poll and its five retries fail
- **THEN** the failure is reported once, the next poll comes after twice the interval, and the one after it at the interval (`browser` `retryTurn.shard.test.mjs`: `D: a poll whose retries are used up polls again, its wait doubled once`)

### Requirement: A change is sent once its task is over
A change of a signal argument of a shard instance SHALL be sent once the task
that made it is over: after a 0 ms timer, or, for a shard registered with
`ui.Debounce(d)`, after `d` without a further change. Every listener of the
event that caused the change, those on ancestors included, has run by then,
so the changes they make go out in one request, though the browser runs the
update a listener caused before it runs the next listener. The page and its
effects SHALL still update after each listener. `Pending()` of the instance
SHALL be true from the change, in the update that change causes. A change
undone within the task, to the values of the request last sent, SHALL send
nothing. `Refresh()`, a poll, a live frame, a ride and a first load SHALL NOT
wait for the end of a task, and a `Refresh()` in the handler that changes an
argument SHALL make one request carrying the new values. In a hidden tab the
request leaves when the browser runs timers, up to a second after the
change.

#### Scenario: A field with a binding and a handler
- **WHEN** one `change` event of a field with `Bind(q)` and `on.Change(page.Set(1))` sets `q` to `go`, and both feed one shard
- **THEN** one request is sent, carrying `go` and `1` (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q) and on.Change(page.Set(1)) sends one shard request`)

#### Scenario: A debounced field
- **WHEN** the same field is bound with `Bind(q, Debounce(300))` and the visitor types and leaves the field
- **THEN** one request is sent, carrying `go` and `1` (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q, Debounce(d)) and on.Change(page.Set(1)) sends one shard request`)

#### Scenario: An ancestor's handler
- **WHEN** a `div` around the field has `on.Change(sort.Set("date"))` and the shard takes `q`, `page` and `sort`
- **THEN** one request is sent, carrying `go`, `1` and `date` (`browser/test/shard.oneTask.test.mjs`: `one change event of a field with Bind(q), on.Change(page.Set(1)) and an ancestor's on.Change sends one shard request`)

#### Scenario: In Chrome
- **WHEN** the visitor types `go` into that field and presses Tab, whose `change` event Chrome dispatches with a microtask checkpoint between its listeners
- **THEN** the server rendered the shard once for the change, with `go 1 date`, and the console has no error (`browser/e2e/shards_e2e_test.go`: `TestShardsInTheBrowser/oneTask`)

#### Scenario: A change undone by the next listener
- **WHEN** a request for `a` was the last sent, and one `change` event runs a handler that sets `q` to `x` and then another that sets it to `a`
- **THEN** nothing is sent (`browser/test/shard.oneTask.test.mjs`: `a change undone by the next listener of the event sends nothing`)

#### Scenario: A change undone in one handler
- **WHEN** a handler sets `q` to `x` and back to `a`, the value of the request last sent
- **THEN** nothing is sent (`browser/test/shard.oneTaskKeeps.test.mjs`: `a change undone in one handler sends nothing`)

#### Scenario: A handler reads what it wrote
- **WHEN** a handler sets `page` to `1` and reads `page` and a value derived from it in the next statements
- **THEN** it reads `1` and the derived value, and one request is sent (`browser/test/shard.oneTaskKeeps.test.mjs`: `a handler reads the signal and the derived value it changed in the next statement`)

#### Scenario: A listener of a dispatched event
- **WHEN** a handler runs `rx.Dispatch` and a listener of that event writes a signal, and the handler reads it in the next statement
- **THEN** the statement reads what the listener wrote (`browser/test/shard.oneTaskKeeps.test.mjs`: `the statement after rx.Dispatch reads what a listener of the event wrote`)

#### Scenario: Pending from the change
- **WHEN** an argument of a shard instance changes
- **THEN** `Pending()` reads true in the update of that change, before the request leaves, and false after the answer is shown (`browser/test/shard.oneTaskKeeps.test.mjs`: `Pending() shows in the update of the change`)

#### Scenario: A change and a refresh in one handler
- **WHEN** a handler sets an argument and calls `Refresh()` of the shard, in either order
- **THEN** one request is sent, carrying the new values (`browser/test/shard.oneTaskKeeps.test.mjs`: `a handler's a change, then Refresh() sends one request` and `a handler's Refresh(), then a change sends one request`)

### Requirement: Optional values in a shard's request
A shard request SHALL carry optional values as `null` or the scalar, in a plain
argument (a struct field or a slice element), in a signal argument and in a
signal of the scope, and the server SHALL decode each by its type: `null` where
no optional value is, and a value of another type or out of range where one is,
SHALL be a 400 and the shard SHALL NOT run. A signal of an optional value
created in a shard SHALL be restored from `null` or a value of the type sent for
it, each a pointer of its own; a forged one, a float or `null` where the type is
`int`, SHALL be recorded as an error that names the signal and leave the signal
at its initial value.

#### Scenario: Optional arguments and signals
- **WHEN** a shard that takes a struct of a string, `[]string`, a `*bool` and `[]*int`, and a signal of a `*int`, is requested with the struct `{"Title":"a","Tags":["x"],"News":true,"Seats":[null,"2"]}` and the signal `null`, and with `{"Title":"","Tags":[],"News":null,"Seats":[]}`, the signal `"3"` and the scope's `{"1:1":["?b",null]}`
- **THEN** both answer 200 (`ui` `TestShardOptionalValues`)

#### Scenario: Forged optional values
- **WHEN** the request holds `null` for a string field, for a string element and for the struct, `"true"` for an optional bool, `"1.5"` for an optional int element, `true` for an optional int signal, a signal of type `i` where `?i` is expected, `null` for a scoped `i` and `"x"` for a scoped `?b`
- **THEN** each answers 400 and the shard does not run (`ui` `TestShardOptionalValues`)

#### Scenario: Restored signals
- **WHEN** a signal of a `*int` is restored from `?i` with `null`, `"-3"` and `"1.5"`, and from `i` with `null`, and the `-3` is restored twice
- **THEN** the first is nil, the second `-3` as a pointer of its own each time, the other two are not restored and `RestoreError` names signal `1:2` (`internal/render` `TestRestoredOptional`)

### Requirement: A shard declares its time limit
`ui.NewShard0` to `ui.NewShard3` SHALL take an optional `ui.TimeLimit(d)`
among their options, in any position beside `ui.Debounce`, `ui.Every` and
`ui.Live`. It SHALL set how long the browser waits for one request of the
shard, as "A shard request has a time limit" of `browser-runtime` says, in
whole milliseconds rounded down; `ui.TimeLimit(ui.NoLimit)` SHALL lift it. A
duration out of the range of procedures' (1 ms to 2^31-1 ms, else `ui.NoLimit`)
and a second `ui.TimeLimit` SHALL panic at start-up with a message naming the
shard, and the shard SHALL NOT be registered. The limit SHALL travel as the
marker word `limit=MS` after `every` and before `live`, `limit=0` for
`ui.NoLimit` and nothing for the default, so a page rendered without it is as
it was. A shard with `ui.Every` and `ui.TimeLimit` SHALL be polled as before.

#### Scenario: Words of a limited shard
- **WHEN** a shard is declared with `ui.Every(5*time.Second), ui.TimeLimit(300*time.Millisecond), ui.Debounce(time.Millisecond)`, another with `ui.TimeLimit(ui.NoLimit), ui.Live()` and one with `ui.Debounce(200ms), ui.Every(10s)`
- **THEN** their words are `debounce=1`, `every=5000`, `limit=300`; `limit=0`; and `debounce=200`, `every=10000`, and the first is polled (`ui` `TestShardTimeLimitWord`)

#### Scenario: Out of range or twice
- **WHEN** a shard is declared with `ui.TimeLimit(0)`, or with `ui.TimeLimit(time.Second), ui.Every(time.Second), ui.TimeLimit(time.Second)`, or with a nil option
- **THEN** the program panics while starting, naming the shard (`ui: shard "x": ui.TimeLimit(0s) is out of range`, `ui: shard "x" is declared with 2 ui.TimeLimit; give at most one`, `an option not made by ui.Debounce, ui.Every, ui.Live or ui.TimeLimit`), and nothing is registered (`ui` `TestTimeLimitKindsRefused`)

### Requirement: A select keeps the visitor's choice, else follows the server
An update SHALL keep the option the visitor chose in an unbound `select` while
the response still has it, also when options are added, moved or disabled
around it or it is itself disabled, in an `optgroup` too. An option is the
same one as "Keys match list items" says, among the children of the same
`select` or `optgroup`; options without a key, or with a repeated one, SHALL
match by position, so the choice stays at its position. An option the update
adds SHALL NOT arrive selected unless it carries `selected`.

In a single `select`, the option the visitor chose SHALL stay selected while
the response still has it, whatever other option the response marks
`selected`, newly or not, added or already there, as a text field keeps what
was typed. A choice counts from the `select`'s `input` event, so a render that
the choice's own handler causes keeps it, also where the chosen option is one
an earlier answer had shown. In a `multiple` select an option the response
adds with `selected` SHALL be added to the chosen ones, and so SHALL an option
already there that the response newly marks when the visitor chose with a
modifier key, but not after a plain click, which also settles the options it
left deselected.

A `select` that no signal writes and the visitor never changed, and a single
one whose chosen option the response removed (in a `select` a signal writes,
by the rule below), SHALL show what a page loaded now shows: the last option
marked `selected` (every one with `multiple`), else the first enabled one, or
none with `multiple` or a `size` above 1. Such a `select` SHALL then follow
later answers as one never changed does, until the visitor chooses. Where an
option the visitor had chosen before the removed one no longer follows its
attribute, the update SHALL write its `selected`: it selects the marked one,
or, without a mark, deselects the one the browser fell back to, so that the
first enabled one shows. Where the marks of an answer have the browser select
another option than the visitor's choice, the update SHALL write the choice's
`selected`. A `select` that is new in the response SHALL arrive as parsed.

A signal writes a `select` only through a two-way binding or a reactive
`value` (capability `client-reactivity`, requirements "Select binding" and
"Initial content of text areas and selects"). When a block or a shard inside
such a single `select` renders again, the `select` SHALL show the option of
the signal's value, also one that just arrived, whatever options the render
marks `selected`; of several that hold it, the one shown stays, else the first
is shown. While no option holds the value, a `select` without a choice of the
visitor's SHALL follow its options as they change, and the option of the
signal's value SHALL show as it arrives.
When the signal of a single `select`, bound two-way or by `value={ … }`,
takes a value no option holds after the start, the `select` SHALL show what the
server's page shows for it, also in place of the visitor's choice: the last
option its author marked `selected`, else the first enabled one (an option of a
disabled `optgroup` is not enabled, a hidden one is), and in a list box (`size`
above 1) without such a mark none; the signal SHALL keep its value.
In a `select` bound two-way, a mark on an option whose value the signal
held when the `select` itself was last rendered SHALL count as the binding's,
not the author's; a block or a shard rendered again inside the `select` SHALL
NOT count as such a render.
An option that shows the signal's value, whether the binding or a render wrote
it, the browser restored it or the visitor chose it, SHALL NOT count as the
visitor's choice: where a render gives it another value in place and no option
holds the signal's value, the `select` SHALL show what the server's page shows.
In a `select` with a reactive `value` alone, another option the
visitor chose SHALL stay while it remains and the signal does not change, also
when the signal's option arrives; an option that a render left showing because
no option held the value is not the visitor's choice. An option the visitor chooses after that, the same one again too, SHALL count
as the visitor's choice. In a `select`
bound two-way, another option than the signal's that it showed while an option
held the value, and that no binding has written over since, as after a form's
reset, which the binding reads later, SHALL stay while it remains. The update
SHALL leave the signal its value. Such a `select` that a shard's response
holds is bound anew and follows its signal; a mark the server or a
shard's answer wrote for another value of the signal SHALL NOT show, neither
as the page starts, nor in a `select` the page keeps, nor in one an answer
inserts. A `value` attribute alone, which
HTML ignores on a `select`, SHALL leave it unbound.

#### Scenario: Options added around the choice
- **WHEN** the visitor chose `dory` and the response adds options before it, after it or in several places, a disabled one, an `optgroup` before its group, or options to its group, in a drop-down or a list box
- **THEN** `dory` stays chosen

#### Scenario: The choice moves or is disabled
- **WHEN** the response moves the chosen option up or down, past a marked one, moves its `optgroup`, or disables it, also while another option stays marked
- **THEN** it stays chosen

#### Scenario: Options without a key or with a repeated one
- **WHEN** the visitor chose the second option and the response adds one at the top, the options having no key or a repeated one
- **THEN** the second option is chosen, now showing another value

#### Scenario: A newly marked option
- **WHEN** the visitor chose an option of a single select and a response adds
  an option with `selected`, or writes `selected` on another, moving the mark
  perhaps, in this answer or a later one, the option then being the last
  marked
- **THEN** the chosen option stays

#### Scenario: Several newly marked options
- **WHEN** the response newly marks two options of a single select, added or
  already there
- **THEN** the chosen option stays

#### Scenario: An option a script selected
- **WHEN** a script selected an option of a single select and a response newly
  marks another, added or already there
- **THEN** the selected option stays

#### Scenario: A choice that renders
- **WHEN** each choice in a single `select` renders its option rows again, the
  answers drop the chosen option and mark others, one chosen before among
  them, and the visitor then chooses the option an answer had shown, whose
  handler renders once more
- **THEN** that option stays, whatever the render marks

#### Scenario: A mark on an option chosen before, or not new
- **WHEN** the response marks an option the visitor had chosen before choosing another, or keeps the mark an option had, also while it moves or options are added
- **THEN** the choice stays

#### Scenario: Marks change around the choice
- **WHEN** the response removes the mark of a later option, or marks the chosen option or one above the marked one, the visitor having chosen the option shown
- **THEN** the choice stays

#### Scenario: Multiple select
- **WHEN** the visitor chose options of a `multiple` select and the response
  adds options, one of them marked perhaps, or removes a chosen one
- **THEN** the choices still there stay chosen, an added marked one is chosen
  too, an added unmarked one is not, and an option the visitor had deselected
  that was marked before stays deselected

#### Scenario: A newly marked option of a multiple select
- **WHEN** the visitor chose an option of a `multiple` select with a plain
  click or with the control key, and the response newly marks another that is
  already there
- **THEN** after the control key both are chosen, and after the plain click
  only the visitor's one

#### Scenario: Never changed, no mark
- **WHEN** the visitor never changed a single select and the response adds an option at its top, also in an `optgroup` or among options without keys, reorders it, or disables the first
- **THEN** it shows the first enabled option

#### Scenario: Never changed, with marks
- **WHEN** the visitor never changed a single select and the response keeps, moves or removes its `selected`, also on a disabled placeholder
- **THEN** it shows the marked option, or without a mark the first enabled one

#### Scenario: Never changed, several marks
- **WHEN** a single select the visitor never changed has two marked options, kept as they were or the upper one newly marked, also in an `optgroup`
- **THEN** it shows the last marked one

#### Scenario: Never changed, the shown option loses its mark
- **WHEN** the response removes the mark of the option an untouched single select or list box shows while another stays marked, disabled perhaps
- **THEN** it shows the option still marked

#### Scenario: Nothing written where nothing has to change
- **WHEN** the answers leave a single select on its last marked option, never changed, or a `multiple` select with its marks as they were
- **THEN** the update writes no attribute in the select

#### Scenario: Never changed list box and multiple select
- **WHEN** the visitor never changed a select with a `size` above 1 or a `multiple` one and the response adds options or drops the mark
- **THEN** it shows nothing where nothing is marked, and a `multiple` select shows every marked option

#### Scenario: The chosen option removed
- **WHEN** the response removes the chosen option of a single select, alone, with its `optgroup` or with all others, and perhaps adds or reorders options
- **THEN** it shows what the response loaded as a page shows: the marked option, else the first enabled one, or none with a `size` above 1

#### Scenario: Removed with a default chosen before
- **WHEN** the visitor had chosen the marked option, or one that lost its mark, before the one the response removes
- **THEN** the marked option is shown, and without a mark the first enabled one

#### Scenario: Later answers after the choice was removed
- **WHEN** the response removes the chosen option and later responses move the
  mark or add an option above, the visitor choosing nothing more
- **THEN** the select shows what each of them loaded as a page shows

#### Scenario: Options added after the choice was removed
- **WHEN** one response removes the chosen option and a later one adds an option at the top, the option shown between them never chosen
- **THEN** the new first option is shown

#### Scenario: A select new in the response
- **WHEN** the response adds a `select`, with or without a marked option
- **THEN** it shows the marked option, else the first

#### Scenario: A block or shard inside a select a signal writes
- **WHEN** a select shows its signal's option, the first or a later one, marked by the server or not, bound two-way or by `Attr("value", …)`, and a block or a shard inside it renders again with an option added above
- **THEN** the select stays on that option and the signal keeps its value

#### Scenario: A signal with no matching option
- **WHEN** a block inside a select bound two-way or by a reactive `value`, whose signal no option holds, renders again with an option added above or with another one marked, the visitor having chosen nothing
- **THEN** the select shows what a page loaded now shows: the added option, or the marked one

#### Scenario: A block inside an unbound select
- **WHEN** a block inside an untouched select that no signal writes renders again with an unmarked option added above
- **THEN** the select shows the new first option

#### Scenario: A shard's answer marks another value of the signal
- **WHEN** a shard holds selects of `a`, `b` and `c` whose option of `b` is marked: a two-way one of page state at `b`, a two-way one of a storage signal whose stored value is `zz`, and a one-way one whose value is `zz`; the page starts, the visitor chooses `c` in the one-way one, the page state becomes `zz`, and two answers each mark `b` in every select, adding a two-way one of the page state
- **THEN** as the page starts they show `b`, `a` and `b`; after the choice and the change `a`, `a` and `c`; and after each answer the same, the added select showing `a` (`browser/e2e` `TestBoundRowsAnswerMarksAnOldValueInTheBrowser`)

#### Scenario: A bound select in a shard's response
- **WHEN** a shard renders again a bound select with an option added above the one its signal marks
- **THEN** it shows the signal's option

#### Scenario: The render's marks name another option or none
- **WHEN** a block or a shard inside a bound select renders again and marks no option, or another one than the signal's, already there or new, its options with keys or without
- **THEN** the select shows the signal's option

#### Scenario: The signal's option arrives
- **WHEN** a block or a shard inside a select bound two-way or by `value` renders again and adds the option of the signal's value, to other options or to none, marked, unmarked or beside a marked one
- **THEN** the select shows it and the signal keeps its value

#### Scenario: The signal's option leaves
- **WHEN** a block inside a bound select renders its rows again without the option of the signal's value, and adds another above
- **THEN** the select shows the first enabled option

#### Scenario: The signal's option leaves and returns
- **WHEN** a block inside a bound select renders its rows again without the option of the signal's value, and then with it again
- **THEN** the select shows that option

#### Scenario: Another option chosen under a one-way value
- **WHEN** the visitor chose another option than the signal's in a select with a `value` and no binding to write it, and a block inside renders again, adding an option above, adding the signal's option, marked or not, removing it and bringing it back, or removing the chosen one
- **THEN** the chosen option stays while it remains, else the signal's option is shown

#### Scenario: A one-way value the visitor left alone
- **WHEN** the visitor never chose in a select with a one-way `value`, and a block inside renders its rows without the signal's option and then with it
- **THEN** the select shows the signal's option

#### Scenario: An option a render left showing under a one-way value
- **WHEN** the visitor never chose, renders take the signal's option from a select with a reactive `value` alone and leave another shown, by position, after the signal changed away and back, over two renders, or with the option coming back in another list
- **THEN** the select shows the signal's option as it arrives

#### Scenario: A choice made while the signal's option is gone
- **WHEN** a render has taken the signal's option from a select with a reactive `value` alone, the visitor then chooses another option than the one left showing, or chooses after the one removed, and a later render brings the signal's option back
- **THEN** the visitor's choice stays

#### Scenario: A return to the option left showing
- **WHEN** the visitor leaves the option a render left showing and returns to it between two renders, and the next one brings the signal's option
- **THEN** the visitor's choice stays

#### Scenario: Groups, several lists and a block around the select
- **WHEN** the options of a bound select are in an `optgroup`, in rows that are groups, in two lists that exchange or gain the signal's option, or in rows of a block around the select
- **THEN** the select shows the signal's option

#### Scenario: Two options of the signal's value
- **WHEN** a render adds a second option of the signal's value beside the one shown, or two such options where none was
- **THEN** the shown one stays, else the first of them is shown

#### Scenario: An option takes another value
- **WHEN** a render moves the signal's value to another option, the signal changes to follow the option shown, or no option holds the value any more
- **THEN** the select shows the option that holds the signal's value, and without one what a page loaded now shows, the visitor having chosen nothing

#### Scenario: The written option takes another value around the select
- **WHEN** a select bound two-way or by `value` in a block around it shows the option the binding wrote, the signal having gone from `a` to `b`, or the option of `b` that arrived in its rows, and a render gives that option the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `boundRenamed`, `oneWayRenamed`, `boundRenamedArrived`, `oneWayRenamedArrived`)

#### Scenario: An option chosen two-way takes another value
- **WHEN** the visitor chooses `b` in a two-way select, and a block around the select or inside it renders that option with the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, cases `boundRenamedChosen`, `boundRenamedChosenInside`)

#### Scenario: A one-way choice the signal takes up
- **WHEN** the visitor chooses `b` in a one-way select whose value is `a`, the signal is set to `b`, and a render then gives that option the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedCaughtUp`)

#### Scenario: A one-way choice the rows give the signal's value
- **WHEN** the visitor chooses `c` in a one-way select whose value `b` no option holds, a render gives that option the value `b` in place, and a later one the value `c` again
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedTwice`)

#### Scenario: The signal's own option chosen again
- **WHEN** the visitor chooses `a` and then `b` again in a one-way select whose value is `b`, and a render gives the option of `b` the value `c` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedChosenAgain`)

#### Scenario: The signal's option chosen once it arrived
- **WHEN** the visitor chooses `c` in a one-way select whose value `b` no option holds, a render adds the option of `b`, the visitor chooses it, and a later render gives it the value `q` in place
- **THEN** the select shows the server's option `a` and the signal holds `b` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedArrivedChosen`)

#### Scenario: A one-way choice takes another value
- **WHEN** the visitor chooses `b` in a one-way select whose value `zz` no option holds, so that the choice never showed it, and a render gives that option the value `c` in place
- **THEN** the choice stays and the select shows `c` (`browser/e2e` `TestOptionRowsKeepTheChoiceInTheBrowser`, case `oneWayRenamedChosen`)

#### Scenario: The signal changes in the update that renders
- **WHEN** one update changes the signal and the options of a select bound two-way or by `value`, adding the new value's option or removing the old one, by rows, by the markup around them or by a block around the select, the visitor having chosen an option or not
- **THEN** the select shows the option of the signal's new value

#### Scenario: A form reset in the update
- **WHEN** one handler changes the rows of a select bound two-way and resets its form, after the visitor chose an option
- **THEN** the select shows what the reset set, and the signal follows it

#### Scenario: A value attribute without a binding
- **WHEN** a block inside a select with a plain `value` attribute renders again, adding the option of that value, an option above, or a marked one, the visitor having chosen an option or not
- **THEN** the select follows the rule for a select that no signal writes

#### Scenario: A block binds the select to a value no option holds
- **WHEN** a block that renders a `select` bound by `value` alone, its options rows or the block's own markup, renders again because the signal took a value no option holds, once or twice running, the select showing the signal's option or the visitor's choice
- **THEN** the select shows what the server's page shows for that value

#### Scenario: The same render adds, removes or marks options
- **WHEN** such a render, whose signal took a value no option holds, also adds an option above, removes one or marks one
- **THEN** the select shows what the server's page shows for the new options

#### Scenario: A value no option holds, the options unchanged
- **WHEN** the signal of a `select` bound two-way whose block renders its rows, or of a bound `select` with a block inside it, takes a value no option holds and the options stay as they were
- **THEN** the select shows what the server's page shows for that value

#### Scenario: A two-way select in a block whose rows change
- **WHEN** a block that renders a two-way bound `select` with rows renders again because the signal took a value no option holds, and the same render adds an option above, or replaces the last one
- **THEN** the select shows its first enabled option

#### Scenario: The value is held again
- **WHEN** no option of a bound `select` holds its signal's value, and that option arrives, with the value or after it, or the signal takes back a value an option holds
- **THEN** the select shows that option

#### Scenario: An option added to a select that shows none
- **WHEN** no option holds the value of a `select`'s signal, which keeps it, and a render adds an option above to its rows, the visitor having chosen an option meanwhile or not
- **THEN** the select shows the chosen option, else the added one

#### Scenario: The option of a kept value stays
- **WHEN** a render adds or reorders the option rows of a bound `select` whose signal keeps a value one of them holds
- **THEN** the select stays on the option of the value

#### Scenario: A render that binds the select no more
- **WHEN** a block renders the `select` again without its `value` binding, its
  option rows unchanged
- **THEN** the select keeps the option it showed

### Requirement: A select keeps its choice when a block renders its option rows again
When a block renders again, one by one, the rows that are a `select`'s options
(capability `reactive-structure`, "Rows rendered again alone"), with rows
added, removed, moved or replaced, in an `optgroup`, of several loops of one
`select`, the block inside the `select` or around it, the `select` SHALL show
what "A select keeps the visitor's choice, else follows the server" says of a
response with the same options, once every loop has its rows. The visitor's
choice SHALL stay while its option remains, whatever other option the rows
mark `selected`, newly or not. A single `select` that no signal writes, never
changed or with its chosen option removed, by the rows or by the markup around
them, SHALL show what a page loaded now shows: the last option marked
`selected`, else the first enabled one, or none with a `size` above 1. A
`multiple` select SHALL keep the choices still there. Rows without a key match
by position, so the choice stays at its position. The options SHALL end with
the attributes the render writes. A `select` a signal writes shows what that
requirement says of it.

#### Scenario: Rows around the choice
- **WHEN** the visitor chose an option and the rows are added before or after it, reversed, others removed, or the chosen one disabled, in a drop-down or a list box, in an `optgroup`, or with the block around the select
- **THEN** the choice stays

#### Scenario: Nothing chosen
- **WHEN** the visitor never changed a single select and the rows are added, reordered, removed or all removed and others added, `optgroup` rows or rows of two loops among them
- **THEN** it shows the first enabled option, as a page loaded now does

#### Scenario: Nothing chosen, with marks
- **WHEN** the visitor never changed a single select and the rows keep, move or remove its `selected`, or mark an option above the marked one
- **THEN** it shows the last marked option, and without a mark the first enabled one

#### Scenario: List box and multiple select never changed
- **WHEN** the visitor never changed a select with a `size` above 1 or a `multiple` one without marks, and a row is added
- **THEN** it shows no option

#### Scenario: The chosen row removed
- **WHEN** the rows drop the chosen option of a single select, alone, with its `optgroup` or with all others, and perhaps add or reorder rows, in one render or with a row added by the next
- **THEN** it shows what a page loaded now shows: the marked option, also one of a later loop, else the first enabled one, or none with a `size` above 1

#### Scenario: Removed after other options were chosen
- **WHEN** the visitor had chosen the marked option, the first one or another before the chosen one, and the rows drop the chosen one
- **THEN** the marked option is shown, and without a mark the first enabled one

#### Scenario: A choice made after the chosen row was removed
- **WHEN** the rows drop the chosen option, the visitor then chooses another
  and back to the one shown, and a later render marks another
- **THEN** the option the visitor chose last stays

#### Scenario: The chosen option outside the rows removed
- **WHEN** the visitor chose an option the block writes outside its rows, after having chosen a row, and the block renders again without it
- **THEN** it shows the marked row, else the first enabled option

#### Scenario: A row marked selected
- **WHEN** the visitor chose an option and the rows add a marked option, mark
  another one already there, one chosen before among them, keep the mark an
  option had, or mark two
- **THEN** the chosen option stays

#### Scenario: Multiple select
- **WHEN** the visitor chose options of a `multiple` select and the rows are reordered and added to, or a chosen one is removed
- **THEN** the choices still there stay chosen, and a marked option the visitor had deselected stays deselected

#### Scenario: Rows without a key
- **WHEN** the visitor chose the second option and a row is added at the top of rows without a key
- **THEN** the second option is chosen, now showing another value

### Requirement: A group of radio buttons keeps the visitor's pick, else follows the server
The radio buttons of one name and one form owner in the document, also across
shards, are one group. After a shard's update or a block's render, a group
that no signal writes SHALL show the radio button the visitor picked while it
is still there, whatever other one the answer marks `checked`, newly or not,
added or already there, and also when the picked one loses its mark. What the
answer marks in another form's group of the same name SHALL change nothing in
it. A pick counts from the visitor's click on a radio button, also on the one
that shows already, so a render that the pick's own handler causes keeps it.

A group that no signal writes and that the visitor never changed, or whose
picked radio button the answer removed, SHALL show what a page loaded now
shows, the last marked radio button, else none, and SHALL follow later
answers. One that a script emptied while one of its radio buttons was marked
SHALL stay empty while that mark is the last.

After a shard's update or a block's render, a group of which a signal writes
any radio button's `checked` (`checked?={ … }`, `BindGroup`) SHALL show the
radio button the signal has checked, not the visitor's earlier pick; the pick
SHALL stay only where no signal says otherwise. This holds
wherever in its block the group stands, in one row of a list, as rows of its
own, in the markup around the rows or in the iterations of a `for` of several
elements each, which are no rows, and whichever of them the render changes,
also where the rows of its radio buttons are kept and their bindings do not
run again, and where the signal changed in an earlier update.

A signal writes a radio button or a `select` only when it has `Bind` or
`BindGroup`, or when the expression in `checked?={ … }` or `value={ … }` itself
reads state. A control whose expression reads a local or a row's value is
written by the block's markup: its group is unbound and SHALL keep the
visitor's pick when the data marks another radio button.

A radio button or an option that a script checked or selected counts as the
visitor's choice, since the browser does not tell the two apart.

This is checked in Chrome. In a browser that does not track a changed state
for each radio button, a marked one that an answer adds as it drops the pick
may then count as the visitor's.

#### Scenario: A mark elsewhere
- **WHEN** the visitor picked a radio button and responses newly mark another,
  move the mark from a third, add a marked radio button, mark one the visitor
  picked before, or remove every mark and return one
- **THEN** the picked radio button stays checked

#### Scenario: Rows of a block
- **WHEN** the radio buttons are the rows of a block, the visitor picked one,
  and renders mark another, add a marked row or reorder the rows
- **THEN** the picked radio button stays checked

#### Scenario: The mark returns to the picked one
- **WHEN** the visitor picked the page's marked radio button again after
  picking another, and the response moves the mark
- **THEN** the picked radio button stays checked

#### Scenario: Never changed
- **WHEN** the visitor never changed a group and responses move its mark, move
  it back, add one where none was or remove it, also in rows of a block
- **THEN** the group shows the marked radio button, or none

#### Scenario: The picked radio button removed
- **WHEN** the response removes the picked radio button, marking another,
  keeping the mark or marking none, and later responses move or remove the
  mark
- **THEN** the group shows what each response loaded as a page shows, a radio
  button picked earlier among them

#### Scenario: A radio button the answer showed is picked
- **WHEN** a response had the group show the marked radio button after the
  pick was removed, the visitor picks another and then that one again, and a
  later response removes its mark
- **THEN** it stays checked

#### Scenario: A pick that renders
- **WHEN** a click on a radio button renders its block again, the render
  marking another, the clicked one being checked already or not, shown by an
  earlier answer
- **THEN** it stays checked

#### Scenario: Two forms and none
- **WHEN** radio buttons of one name are in a form and outside any, the
  visitor picked one in each or in one, and the response marks others
- **THEN** each group keeps its pick, and an untouched one follows the answer

#### Scenario: Another form marks the same value
- **WHEN** the visitor picked the marked radio button of one form again, and
  the response removes its mark while a second form, there before or new,
  marks the same value
- **THEN** the first form's group stays as picked and the second shows its
  mark

#### Scenario: One group in two shards
- **WHEN** radio buttons of one name stand in two shards, the visitor picked
  one of them, and one shard renders again marking or removing others
- **THEN** the pick stays while it is there, in either shard, and once it is
  gone the group shows the last marked radio button of the document, which an
  untouched group shows too

#### Scenario: A one-way signal
- **WHEN** a signal writes `checked` one way on the radio buttons of a group,
  the visitor picked another one or none, and the shard renders again marking
  another
- **THEN** the group shows the signal's radio button

#### Scenario: A two-way binding
- **WHEN** the radio buttons of a block are bound two ways, the visitor picked
  one or none, and renders mark others or add a marked row
- **THEN** the group shows the signal's radio button

#### Scenario: A script emptied the group
- **WHEN** a script unchecked the marked radio button and a response keeps the
  mark, and a later one moves it
- **THEN** the group stays empty, and then shows the newly marked one

#### Scenario: A pick made with the arrow keys
- **WHEN** the answers had a radio button shown, the visitor leaves it and
  comes back with the arrow keys, and the next answer marks another, beside an
  identical group the visitor did not touch
- **THEN** the picked radio button stays checked, and the untouched group
  shows the newly marked one

#### Scenario: A signal moves off the pick in a block
- **WHEN** a signal writes `checked`, one way or two ways, on the radio
  buttons `a` and `b` of a block, the visitor picked `b`, and the signal is
  set to `a` in the update that renders the block with other text beside the
  group, and later to `b` in another
- **THEN** the group shows `a`, and then `b`

#### Scenario: The rows of the bound group are kept
- **WHEN** the visitor picked `b` of such a group, and the signal is set to
  `a`, and later to `b`, in updates that render the block changing another
  row only, or the row of one of its radio buttons only
- **THEN** the group shows `a`, and then `b`

#### Scenario: Rows change after the signal did
- **WHEN** the visitor picked `b` of such a group, the signal is set to `a`
  in an update that changes no row, and a later render changes the rows and
  leaves the signal
- **THEN** the group shows `a` after both, and `b` once the signal is set to
  `b` in a later update

#### Scenario: The data shows the pick, then another answer
- **WHEN** a one-way `checked` follows the signal while it is set and else the
  data, the visitor picked `b`, and renders bring data that shows `b` as the
  signal is emptied, in the same update or a later one, and then data that
  shows `a`
- **THEN** the group shows `b` while the data does, then `a`, and follows the
  data from then on

#### Scenario: One radio button of the group bound
- **WHEN** a signal writes `checked` on `a` alone, the visitor picked `b`,
  renders whose data marks `b` leave `a` unchecked, and a later one has the
  signal check `a`
- **THEN** `b` stays checked until that one, and then the group shows `a`

#### Scenario: The signal has no radio button checked
- **WHEN** the visitor picked `b` of a group bound one way or two ways, in a
  row or in the block's markup around the rows, the block renders with the
  pick, and the signal is then set to the empty string, which no radio button
  has, the data showing none either
- **THEN** no radio button is checked

#### Scenario: A loop that is no list of rows
- **WHEN** the radio buttons of a bound group stand in the iterations of a
  `for` of several elements each, the visitor picked `b`, and the signal and
  the data change as in the scenarios above
- **THEN** the group shows what it shows in a row: the signal's radio button,
  or none

#### Scenario: A loop whose expression reads no state
- **WHEN** a `for` of several elements each writes `checked` from a local, the
  visitor picked `b`, and renders mark none and then `a` again
- **THEN** `b` stays checked

#### Scenario: No signal writes the group of a block
- **WHEN** no signal writes a group of a block, the visitor picked `b`, and
  renders change the text beside it, removing the mark of `a` and returning it
- **THEN** `b` stays checked
