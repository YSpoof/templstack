# Shards

For someone who has read `docs/reactivity.md`. `if`, `for` and `switch` over
state run once, on the server, so the browser cannot change which branch or
items show. A shard is a templ component that the server renders again when the
state it depends on changes: the browser sends the current values and updates
the content to the answer in place. Examples: `examples/shards`.
One page to run: `examples/deferred` (a deferred shard). For data the
browser can render itself, a resource moves less: `docs/resources.md`.

## Declaring and placing

A shard is an ordinary templ component, registered under a unique name:

```go
var results = ui.NewShard2("shards.results", Results)
```

```templ
templ Results(query Signal[string], limit int) {
	{{ found := matches(query.Get(), min(max(limit, 0), maxResults)) }}
	{{ likes := State(ctx, 0) }}
	<ul class="matches">
		for _, word := range found {
			<li>{ word }</li>
		}
	</ul>
	<p>
		<button class="like" { on.Click(func() { likes.Set(likes.Get() + 1) })... }>Like</button>
		<span class="likes">{ likes.Get() }</span> likes
	</p>
}
```

The page places it:

```templ
{{ query := State(ctx, "") }}
<input type="text" class="query" placeholder="Search the words" { Bind(query)... }/>
<div class="first">
	@results.Component(query, 5)
</div>
```

`ui.NewShard0` to `ui.NewShard3` take a component function with that many
parameters; a name uses letters, digits, `.`, `_` and `-`. The content stands
where it is placed, between two comments: wrap it in your own element.

## Parameters

A parameter is either:

- a `Signal[T]` of any type that travels (scalars, structs, slices); or
- a plain value of a scalar or struct type, such as `limit int`.

A slice goes only inside a signal or a struct, because the browser reads an
array among a shard's arguments as a signal. A derived value cannot be a
parameter: pass its signals. Other types (`int64`, maps, functions, `rx.Event`,
structs with unexported fields) are refused, and a bad declaration panics when
the program starts (`ui/shard_test.go`):

```
ui: shard "NAME": argument 1 has type []int, a slice; the browser reads an array among a shard's arguments as a signal, so pass the slice in a signal or in a struct
ui: shard "NAME": argument 2 has type rx.Computed[int], a derived value, which cannot be a shard argument; pass the signals it is derived from
```

So does an `rx.ElementRef`, which belongs to the render that made it:
`ui: shard "NAME": argument 1 has type rx.ElementRef, which cannot travel
between browser and server`. To act on an element of the page around the shard,
a handler in the shard finds it by its id, or dispatches an event the page
listens to (`docs/refs.md`, `docs/handlers.md`):

```templ
<button { on.Click(func() { ElementByID("confirmDialog").ShowModal() })... }>Delete</button>
<button { on.Click(func() { Dispatch("app:ask", key) })... }>Delete</button>
<!-- in the page: on.Event("app:ask", func(e Event) { ... }) on an element around the shard -->
```

## When it renders again

When a signal among the shard's arguments changes in the browser, the browser
asks the server to render the shard again, with the current values of its
signal arguments and the plain arguments as placed; `Refresh` asks for the same
render without a change (below). The request leaves once the task that
changed the arguments is over (a 0 ms timer, after every listener of the
event, so about a millisecond later; up to a second in a hidden tab, where
browsers throttle timers): changes made together, also by several listeners of
one event, send one request, and `Pending()` is true from the change. If a signal changes
while a request is under way, that answer is ignored and a new request carries
the latest values: typing `s`, `se`, `ser` quickly ends with the render for
`ser`. A signal passed twice is one signal.

The old content's bindings stop and the new content's work. If the request
fails, the old content stays and the next change tries again.

### Rendering again on request

When the data a shard shows changed on the server, say so instead of passing a
counted-up `version` signal:

```go
// in a procedure: the call's answer names the shard
var addTask = ui.NewProc1("todos.add", func(cx *ui.Cx, title string) string {
	add(title)
	cx.Refresh(todoList)
	return ""
})
```

```templ
// in a handler or an Effect function, nested literals included
<input type="checkbox" { on.Change(func() { toggleTask.Call(item.ID); todoList.Refresh() })... }/>
```

- Both render every instance of the shard on the page again, with the request
  a signal change sends: a refresh and signal changes made together send one
  request per instance, and a newer request supersedes one under way.
- `cx.Refresh(items ...ui.Refreshable)` takes any `Shard0` to `Shard3`, and a
  resource (`docs/resources.md`); each shard name goes once, in the order first named, into the answer's
  `X-Templstack-Refresh: todos.list,todos.summary`. After a 200 answer the
  browser queues the named shards' instances on the page; names without one are
  ignored. A call that fails (a panic, `cx.Fail`) or redirects carries no header
  and refreshes nothing. A call goes on when the handler's part of the page is
  replaced meanwhile (a checkbox inside the list it refreshes): its answer
  still refreshes the named shards, and the handler runs on after the call
  (Updated in place). A refresh is an ordinary shard request, so it passes
  the shard's middleware.
- `x.Refresh()` is not awaited. Outside a handler or an `Effect` function the
  translator refuses it ("refreshing a shard outside a handler"); on the server
  it panics, naming `cx.Refresh`.
- A shard whose own handlers refresh it, or that calls a procedure that does,
  refers to itself: Go stops with `initialization cycle: todoList refers to itself`,
  or, when the way back runs through a procedure, `initialization cycle for
  todoList` followed by lines such as `todoList refers to addTask`.
  Assign such a shard in `init`; the generator still recognizes its component:

  ```go
  var todoList ui.Shard0

  func init() { todoList = ui.NewShard0("todos.list", TodoList) }
  ```

  A page's view reads the shard's name and options from that assignment:
  one among the top-level statements of an `init`, its name a constant
  string, each option `ui.Debounce` or `ui.Every` with a constant duration,
  or `ui.Live`. Taking its address for `ui.Refreshes(&todoList)`,
  `ui.Invalidate` or `cx.Refresh` is fine; handing the address to any other
  function, or assigning it in an `if`, a loop or a function literal, stops
  the view as a declaration the generator cannot read; a name or an option
  that is not a constant stops it naming that part (class `shardDecl`).
- Declared with `ui.Refreshes(todoList)` (by address, `&todoList`, for one
  assigned in `init`), the call's own answer carries the new content of each
  instance: one round trip instead of two ([singleflight.md](singleflight.md)).

### Updated in place

The answer is not swapped in: the browser compares it with the content on the
page and changes only what differs, so an element the visitor works in stays
the same element, with its focus, caret, selection, scroll position and typed
text. A search field can sit inside the shard that lists its results. The
answer is parsed where the shard stands, as the page was: a shard inside an
`<svg>` or `<math>` element updates SVG or MathML elements (HTML again in a
`foreignObject` or `mtext`), and one in a `<tbody>` or `<select>` its rows or
options.

- An element is kept when the answer has one of the same tag at its place
  (for `input`, the same `type`); a text or comment at its place is kept too.
  A kept element takes the answer's attributes and text; anything else is
  removed or inserted from the answer. An element or text inserted or removed
  among others (an error message above a field, with the space templ writes
  between inline elements) leaves the elements after it kept.
- Some elements are never kept, so nothing runs or loads that replacing the
  content would not: a `<template>` and a `<script>` (HTML or SVG) are always
  new; an `<iframe>` is new when its `sandbox`, `allow`, `allowfullscreen`,
  `referrerpolicy`, `credentialless`, `src` or `srcdoc` differs (it reloads);
  and so is an element that hosts a shadow root, open or declared by a
  `<template shadowrootmode>` child. A closed shadow root that a script
  attached cannot be seen: give its host a key that changes when it must be
  rebuilt. An element whose inline handler (`onclick="..."`, such as
  `templ.JSFuncCall`) the answer adds or changes is new too, so it loses
  focus; one that only loses its handler is kept (writing a handler is a
  Trusted Types sink, `docs/security.md`).
- Rows of a list match by key: `data-templstack-key`, or the `id` when an
  element has none, compared among siblings only (two instances of a shard
  may repeat keys). A row added, removed or moved keeps every other row's
  element; moving uses `moveBefore` where the browser has it, and elsewhere
  the focused field gets focus and selection back. A key repeated among
  siblings makes them match by position, reported once per render in
  development mode.

  ```templ
  <ul>
  	for _, item := range items.Get() {
  		<li data-templstack-key={ item.ID }>
  			{ item.Title } <input class="note"/>
  		</li>
  	}
  </ul>
  ```

- Without keys rows match by position: a row added at the top leaves typed
  text in the field at the same place, now in another row. Give rows that
  hold fields a key.
- Form controls keep their live state. The answer's `value`, `checked` and
  `selected` attributes and a `<textarea>`'s text are defaults: a field the
  visitor changed keeps what they typed, an untouched one shows the new
  default. A field bound to a signal shows the signal, as everywhere; to clear
  it after a save, set the signal the server renders (a field bound to a state
  inside the shard is reset when the server renders another value for it,
  `State inside a shard` below).
- An unbound field is not cleared by a render that writes `value=""`: bind it,
  or change its key.
- `open` on `<details>` and `<dialog>` stays as the visitor left it, unless a
  signal binds it: a bound `open` follows its signal. Classes, styles and
  attributes that scripts added to a kept element are reset to the answer, as
  are attributes the old render had and the new one lacks; namespaced ones
  such as `xlink:href` keep their namespace. The runtime's own marks stay: the
  pending mark on the link being followed, and `aria-current` set on a link to
  the page on screen, until the answer writes the attribute itself.
- To get a fresh element (a widget that must start over), change its key.
- Every binding of the old content stops, also on kept elements, and the
  content is bound again from the answer: a kept button's handler is the new
  render's, and runs once. A trigger runs again on a kept element as on a
  new one (`on.Visible` with `on.Once` too); `on.Mount` runs once per
  element: with a unique `data-templstack-key` per row, a row the answer
  adds runs it and a kept row does not; without keys rows match by position
  and the mount follows the node, not the item (`docs/triggers.md`).
- A handler that is awaiting a procedure when the answer arrives runs on to
  its end, as without the update: a signal is the same signal in the new
  content, which shows what the handler writes, and further calls,
  `ui.CopyText`, `ui.After` and `ui.Go` work as before. A second `ui.After`
  from the same call site on a kept element restarts the first's delay. A
  write to a signal the new content does not declare (its row left, or it
  is declared with another type now) throws nothing and shows nowhere until
  a later row takes that identity and type: the page keeps the value, and
  that row gets it. A
  reference and the handler's plain values (a row's id) stay the run's own:
  the reference reaches its element while the update keeps it and does
  nothing once it is gone; `Dispatch` from a removed element reaches no
  listener. Signals do not: identities follow render order (The request on
  the wire), with keys or without, so after rows were added, removed or
  moved, a write to a `State` made per row lands on the row now at that
  position. Keep a row's state in the list's signal, bound with `BindAt`
  (`docs/forms.md`, "Rows"), and write it by the row's key, or refresh the
  shard from the procedure (`cx.Refresh`). Waiting text does the same: a
  row's field bound with `Debounce` whose row an update inside the wait
  removes or moves writes its text to the state at that position, which may
  now be another row's. Bind state that belongs to a record as the record's
  field (`BindAt(rows, key, field)`), which follows the key.
  `templstack generate` warns at a
  `Set` after a wait on a `State` declared inside a `for` of the same
  template (`shown is set after the handler waited ...`): some path of the
  handler runs that write after a wait (a procedure call, a stream,
  `ui.CopyText` or a resource read), so it may reach another row; a wait
  in a branch that returns, or in the other branch of an `if` or `switch`,
  does not count. A `for` the browser renders (`docs/structure.md`) keeps
  its rows' state by key, so a write there is not warned about. It does not see a `Set` in a `ui.After` function written
  before the wait, one in a component called per row, nor one in a shared
  handler function called from another handler. The same holds for `on.Mount`, `on.Flash` and
  `on.Failure`.
- What still stops at its wait: an `Effect` function and `on.Visible`,
  `on.SizeChange` and `on.Interval`, which the new content runs again
  (their call's flash, emitted events and failure are still announced), and
  `on.Leave`; a debounced or throttled run that has not started yet is
  dropped by the render. What must not be lost is a value: bind it
  (`Bind(s, Debounce(d))`) and act in an `Effect`: a waiting write survives
  the update. Leaving the page stops every handler at its next
  wait, a call's or `ui.CopyText`'s: a navigation in place, and a refresh of
  the page in place (`ui.RefreshPage()`, `cx.RefreshPage()`) too
  (`examples/live`, `/plans`).
- If the update fails, the content is replaced by the answer and one console
  error names the shard.

### Scripts and shards

A hand-written script that sets up elements (a date picker, a chart) does so
again when a shard's markup changes. One listener of `templstack:content`
covers that, navigations, the first load and the blocks the browser renders
again (`docs/scripts.md`, Running a script when content appears or changes);
for a shard its `detail` is `{ cause: "shard", elements, name, instance }`.
The event of the shard alone is `templstack:shard` on `document`, fired after
each update with `detail: { name, instance, elements }`; `templstack:navigate`
tells of a page shown in place, with its `swap` and `refresh`
(`docs/reference.md`, `examples/runtime_events`). `elements` holds the
shard's top-level elements on the page, after the update (a shard has no
element of its own around its content): set up inside them instead of
searching the whole document. Make the setup idempotent: an element kept by the
update is still set up, so mark it (`el.dataset.ready`) or check before adding
listeners. An update resets the text, classes, styles and attributes a script
wrote on a kept element to the answer's; `Keep` (below) protects the
attributes it names, or the whole element. `templstack:beforeshard` fires before
the update, and `e.detail.hold(promise)` makes it wait, for a script that must
finish first (`docs/reference.md`, `examples/runtime_events`).

```js
// setUp draws the charts inside root (an element, or the document) that are
// not drawn yet; root itself counts too.
const setUp = (root) => {
  const charts = [...root.querySelectorAll("[data-chart]:not([data-ready])")];
  if (root.matches?.("[data-chart]:not([data-ready])")) charts.unshift(root);
  for (const el of charts) {
    el.dataset.ready = "";
    drawChart(el);
  }
};
document.addEventListener("templstack:content", (e) => e.detail.elements.forEach(setUp));
```

`data-ready` itself is an attribute the script wrote: an update that keeps the
element removes it, and the next `setUp` runs on the element again. Keep it
with `Keep("data-ready")` when setting up twice does harm.

## Deferred shards

A slow part (a report, a call to another service) need not hold the page:

```templ
@results.Defer(query, 5, Skeleton())   // the shard's arguments, then the fallback
@report.Defer(Spinner())               // Shard0
@report.Defer(nil)                     // nothing until it loads
```

- The page renders the fallback between the shard's comments, marked `defer`,
  and never calls the shard's function. The instance is numbered as
  `Component` numbers it.
- The fallback renders in the scope around the shard: a `State` in it belongs
  to the page (or to the enclosing shard) and is never sent as the shard's
  state. Its bindings are released when the content arrives.
- Once the page is bound, after a load or a navigation in place, each
  deferred shard sends its own request, in document order: the request of a
  render again with the current arguments. The answer replaces the fallback
  through the update in place. A signal change before the answer supersedes
  the load, as any request.
- `results.Pending()` is true while it loads. A load that got no answer is
  sent again as any shard request is (Request state); a load that still
  fails keeps the fallback, reports once in the console and sets
  `results.Failed()`; then the next change of a signal argument or
  `results.Refresh()` asks again.
- Inside a shard's render again, including a deferred shard's own load,
  `Defer` renders like `Component`: no fallback flashes over loaded content and
  no chain of requests follows. The fallback still renders there, into
  nothing, before the content, so the signals and shards after it get the
  identities and instance numbers they have on the page: a fallback may hold
  state and shards, and its work runs again on every render again of the
  shard around it. Keep a fallback cheap.
- The marker's token keeps data from adding a deferred shard to a page; it
  does not protect the arguments: any client can ask a shard's endpoint to
  render other arguments, deferred or not, so a shard checks what it renders
  as a page would.
- Without JavaScript, and for crawlers, the fallback is what stays: make it
  stand on its own (a short text, or a link to a page that renders the part
  inline). Defer only what a page can be read without.
- A load changes nothing on the server that a page fetch would not, so it
  keeps navigation's prefetched pages; a procedure call or a render again
  empties them.
- A runtime of an older build reads a deferred marker as malformed, reports it
  and keeps the fallback.

## When a shard asks: debounce, polling, lazy loading

`ui.Debounce`, `ui.Every` and the other options that say when the browser asks
for a shard have their own page: `docs/shardoptions.md`.

## Live shards

`ui.Live()` makes a shard live: `ui.Invalidate(s)`, from any goroutine and
any route tree, makes every visible page that shows it ask for it again
with an ordinary shard request. A visible page holds one connection,
`/_templstack/live`, closed while hidden; only names and generations travel
on it, and the page renders what moved while it was hidden or disconnected
once it connects again. A shard of one visitor or account takes
`ui.Live(ui.Audience(fn))`, `fn` naming whom a page belongs to, and
`ui.InvalidateFor(s, account)` renders it in that account's pages only.
`docs/liveshards.md` covers the browser's side (visibility, the
back-forward cache, generations, causes and `data-templstack-live`,
retries, the bound of 4 requests), who may listen, audiences, the limits,
and the server's side.

## View transitions

A shard's update can be animated from CSS alone, with
`data-templstack-transition` on an element around the shard:
`docs/transitions.md`, "Shards".

## Elements that keep the visitor's version

`Keep` (package `rx`) spread on an element with an `id` or a
`data-templstack-key` inside a shard (`examples/keep`):

```templ
<video id="intro" src="/intro.mp4" { Keep()... }></video>
<div data-templstack-key={ widget.ID } { Keep()... }></div>
<nav id="menu" class="closed" { Keep("class", "aria-expanded")... }>...</nav>
```

It writes `data-templstack-keep` with the render's token (then the listed
names): the runtime counts a mark only with the token of the render it came
with, so user HTML that writes the attribute itself keeps nothing; such a
`data-templstack-keep`, also one written by hand in a template, is ignored and
reported once in development mode ("write { Keep()... }").
An element without an `id` or a `data-templstack-key`, or with an empty one, is
not kept: it is morphed like any other, and development mode says so once.

- `Keep()`, the whole element: when the shard's answer has the element with the
  same key, the same name and also `Keep()`, the update
  leaves it and everything inside it as they are (a playing video, a widget
  that built its own subtree, typed text, focus); the answer's version is
  dropped. This holds for a `script`, an `iframe` and an element with a
  shadow root too, which the update otherwise replaces: a kept one is left
  untouched, so nothing of it runs or loads anew. Keep wins over the answer:
  a kept `iframe` ignores a new `src`, `srcdoc`, `sandbox` or `allow` (reported
  once in development mode); to apply one, render the frame without
  `Keep()` or with another key.
- `Keep("class", ...)`, a list of attribute names: the element follows the answer, except that the
  listed attributes keep the values, or the absence, they have on the page,
  also when a page script wrote them: `Keep("hidden", "open")` needs no
  script to write them again after each render. The list is the answer's. Only presentation state is kept: `class`,
  `hidden`, `open`, `aria-*` but `aria-current`, `data-*` but every name starting with
  `data-ts` or `data-templstack`, each a string constant in lower case. Any
  other name (`href`, `src`, `style`, `on*`, ...) is an error of `templstack
  generate`, at the name: what a visitor changes on a page is how it looks,
  never where a link goes or what loads. Do not list a `data-*` name your own
  scripts read as an address or code (`data-src`, `data-action`).
  Do not list an attribute a binding writes: the binding writes it again
  after the update. An element the update replaces (see "Updated in place")
  is replaced, list or not.
- `Keep` works in the rows of a block that renders again too, with the same rules
  (`docs/scripts.md`, "What a block keeps when it renders again").
- The answer must carry the mark too: an answer that drops it, or drops
  the element, ends the keeping. Keys must not repeat among the siblings;
  with repeated keys nothing is kept.
- A whole kept element is static: no binding on it or inside it is bound, from
  the first render on, no link inside it gets `aria-current` or is fetched
  ahead by `data-templstack-preload="visible"` (it is never watched), and
  development mode reports once a kept element that holds bindings. So
  nothing inside one runs: a shard placed there (also with `Defer` or `Lazy`)
  never loads and `Refresh()` reaches nothing, a trigger (`on.Visible`,
  `on.SizeChange`, `on.Interval`, `on.Mount`) never fires, an element reference
  (`data-ts-ref`) stays unset. A kept element that needs live data takes it
  from a shard outside it. A signal of the shard only a kept element reads is
  sent back all the same, and takes the server's value like any other.
- A kept element is lost, with the visitor's state, when its parent is
  replaced (a parent of another name, or one the update replaces), when a key
  repeats among its siblings, and when the update fails and the shard's
  content is replaced by the answer.
- A kept element still moves when its siblings are reordered; a browser
  without `moveBefore` moves it by removing and inserting it, which reloads an
  `iframe` inside it.
- Across navigations in place the same mark keeps an element too, matched
  by key anywhere in the page: `docs/navigation.md` (Kept elements).

### Kept elements and content from user data

[`browser/keep.js`, `browser/keepPage.js`; `docs/navigation.md`, Kept elements]

A template marks an element kept with `{ Keep()... }` or
`{ Keep("class")... }`, which writes `data-templstack-keep` with the render's
token, as every marker carries it. The runtime counts a mark only with the
token of the render it came with: when it binds a page or a shard's content,
on the answer's side of a shard update, and on the destination of a
navigation in place (the token it announces); it remembers the elements it
verified. Content from user data cannot know the token, so a
`data-templstack-keep` it writes (sanitizers keep `data-*` by default) is
ignored: it never stands in for the server's element in a shard update, and
is never carried into another page's layout by a navigation.

What content from user data can still do:

- Carry an element with the key of a kept element (an `id`, or a
  `data-templstack-key`, that the sanitizer keeps). In a shard, among the kept
  element's siblings, the keys then repeat and nothing is kept at that level;
  across a navigation, the key repeats in that page and nothing is kept for
  it. The site's element restarts (a video from the start, typed text gone):
  it fails closed, and only development mode says why.
- Travel inside a kept element when the template renders user HTML inside
  one: the kept subtree is the author's choice, user HTML included.

The list form copies the visitor's values only from an element marked with
`Keep` itself. It keeps `class`, `hidden`, `open`, `aria-*` and `data-*`: no
link, source, handler or style of the framework's meaning, but a `data-*` name
the application's own scripts read as an address or as code (`data-src`,
`data-hx-*`, `data-action`) carries whatever a script of the page wrote there
into the next render or page. Do not list such names.

So, still: have the sanitizer drop `data-ts-*` and `data-templstack-*`
attributes and `id`s from user HTML (or prefix ids), and render no user HTML
inside a kept element unless it should stay as first shown.

## Request state

A shard variable reads its request state like a procedure
(`examples/shards/app.templ`, `openspec/specs/shards/spec.md`):

```templ
<span class="spinner" hidden?={ !results.Pending() }>searching…</span>
<span class="failed">{ results.Failed() }</span>
```

`results.Pending()` is true from the signal change that queues a request until
the answer for the latest values is shown, the request fails or is refused, or
the instance's part of the page is released. A request that supersedes another
keeps it true, and so does the follow-up request after a kept value; a redirect
answer keeps it true until the destination is shown or its load starts.
`results.Failed()` holds the text of the last request that ended in failure:
`status N` (a non-2xx answer, 400 and 413 included), `network`, `malformed
response` (an answer that is not HTML), or `too large` (a request the browser
did not send because it exceeds the server's limits, see Limits today). A
successful render clears it; starting or superseding a request does not.

A request that got no answer at all (its fetch failed: the network dropped,
or Chrome's `net::ERR_NETWORK_CHANGED` when an interface of the machine gains
or loses an address) is sent again by the runtime after 100 ms, then 200,
400, 800 and 1600 ms (about 3 s in all), each time while it is still the
latest request of the instance and the instance is on the page: a newer
request or a release drops the retry. Meanwhile `Pending()` stays true,
`Failed()` keeps its value, and nothing is reported. Once the last retry gets
no answer either, the request fails as above: `network`, one console line,
`templstack:error`. An answer of any status is not sent again, nor is a
request the runtime aborted. A live shard that failed asks again when the
live connection delivers a frame of it or opens again, and when the browser
reports `online`; a polled one at its next poll.

An instance of a shard a procedure or form declares with `ui.Refreshes` is
pending from the moment the call or submission is sent until its inline
content is shown, or at once when the answer brings none for it.

The state is per page and per shard name, shared by every instance of the
shard on the page: `Pending()` is true while any instance is busy. A second
shard name gives separate state. A page reached by navigation starts with
`false` and the empty string. On the server they are `false` and empty, so the
spinner above renders `hidden`. They may be read in any reactive expression,
also in a handler, which does not become asynchronous. A shard's own component
may read them too, when the shard variable is assigned in `init` (see
`initialization cycle` under `Refresh`; `examples/form_rows`).

## URL state as an argument

URL state (`Query`, `docs/urlstate.md`) is declared in the page, never inside
a shard: a shard rendered again is a request to `/_templstack/shard/NAME`, which
carries no page URL. Pass the signal as an argument; the shard renders again
when it changes, also when back, forward or a link sets it from the URL.

## Storage signals as arguments

A shard that takes a `LocalStorage` or `SessionStorage` signal is placed with
`Defer` or `Lazy`, whose first request carries the stored value;
`Component` fails the render (`docs/storedstate.md`).

## Optimistic values and shards

A layer set with `SetOptimistic` (`docs/reactivity.md`) never travels: a
layer on a signal argument sends no request, and every request carries the
signals' values, so the server sees the same requests with and without it.
When the handler writes the answer with `Set`, the value changes and the
shard asks as always. The content's bindings show the layer, also in new
content that lands while it lives; what the server rendered from the value
(an `if`, a `for` over the argument) shows the value until a render with the
new value. A server value for a signal of the shard's scope is written under
a live layer, and the layer asks for no follow-up request. A handler is
another matter: `Get` returns the guess in the browser, so passing
`done.Get()` to a call after `SetOptimistic` sends the guess; pass the value
you computed.

## State inside a shard

A signal made with `State` inside the shard (`likes` above) belongs to the
shard's instance, with the same identity on every render of it. Every such
signal reaches the browser, in the signal table of the page or answer, whether
or not a marker reads it: one only Go code reads ("this is a first run", "the
room last seen") travels with the value it holds when the render ends. The
browser sends its current value with each request, and the component starts it
from that value: the counter survives the renders. A sent value of another type
than the code now declares is ignored; one that does not decode is a 400. So
`State(ctx, x)` holds `x` only on the first render; afterwards it holds what the
request sent, which the visitor can read and set. Compute what must come from
the server (a right, a price) in a plain Go variable on every render.

When the server renders a different value for a signal of its own scope than
the browser sent, the server's value is taken, unless the browser changed that
signal meanwhile: then the browser's value stays, and the shard asks once more,
with the current values, since the content came from the old one. That repeats
until nothing is kept. A keyed binding (`BindAt`) or a field binding
(`BindField`) writes the shard's own state with no request; the next request
carries the value (`docs/forms.md`, "Rows"; `docs/bindings.md`, "A field of a
struct").

## Structure inside a shard

`if`, `for` and `switch` that read a signal argument are current after every
render again, with no warning. So is a text that reads only signal arguments
and calls a function of another package of the module: the server renders it,
and it follows the argument by the shard's render (`docs/functions.md`,
"Functions of other packages"). Structure that reads state made inside the
shard, a derived value, procedure state or another shard's state is a block
the browser renders again (`docs/structure.md`); the shard's answer replaces
it with the rest of its content. When the browser cannot render its body
(`State` declared in it, a shard placed in it), it warns, with the construct
that stops it before the hint (test data `testdata/golden/blockstops`):

```
reads state that is not an argument of this shard, so a change of it does not render the shard again; the browser cannot render it again because its body declares state inside a shard (at stops.templ:15:6); pass the signal as an argument of the shard, or read it in a reactive text
```

The state keeps its value all the same: the next render again starts from what
the last one, or a handler since, left in it. Only the markup does not follow a
change until the shard renders again for another reason.

## Several instances, and nesting

The same shard can be placed several times. Each placement is an instance,
numbered by order within its parent (`1`, `2`; inside shard `2`, `2.1`), with
its own state (`examples/shard_state`: the shard's like counter). Shards nest
at most 8 levels; a nested shard sends no request when its parent renders again.
A page inside layouts is its own scope, the page region (`docs/layouts.md`):
its shards are `0.1`, `0.2`, inside them `0.1.1`, and
its signals `"0:N"`, so a layout's shards and signals keep their numbers
whatever the page places. The `0.` prefix is no level of nesting.

## What the component sees

On a render again, `ui.Request(ctx)` is the shard request, not the page's, so
`PathValue("id")` is empty: pass a path parameter as an argument. Rendered
inside a mutation's answer (`ui.Refreshes`) it is the call's or the
submission's request; what the framework writes from the request (a form's
action: `?_form=NAME`) is the same there, so a shard's render is the same
bytes whichever answer carries it. A status set
inside (`ui.NotFound`) is ignored. A failed or panicking render answers 500
with no detail; the message and stack go to the log. A failure with a status
(`ui.Fail`) answers that status (see Failing with a status).

## Arguments are input

On every render again the arguments and signal values come from the visitor.
They are decoded strictly to the declared types, and still have to be checked.
`examples/shards` clamps its limit, which could arrive as `"1000000"` or `"-5"`
(`shards_test.go`): `min(max(limit, 0), maxResults)`.

The endpoint checks the request as procedures do (`docs/security.md`). Statuses:
404 unknown shard, 405 not `POST`, 403 a failed check, 415 not JSON, 413 a body
over 1 MiB, 400 a body that does not decode (unknown or missing members, over
4096 signal entries, a signal of another scope or of the shard's own scope as an
argument, an instance nested too deep, a wrong argument count or type).

## The request on the wire

For testing with `curl`. A Go test does not write the body: `ui/uitest` does
(`examples/shards/shards_test.go`, `docs/testing.md`). The body has exactly three
members. `args` holds one entry per parameter: a signal as `[id, TYPE, value]`
(a number for a signal outside every shard and the page region, `"INSTANCE:n"`
for one inside, `"0:n"` for one in the page region), a
plain value encoded as in `docs/server.md` (an `int` is a string). `signals`
holds the values of the instance's scope, `"INSTANCE:n": [TYPE, value]`.

Identities are numbered in render order, in each scope alone: outside shards
and the page region, in the page region (`"0:N"`, a page inside layouts) and
per shard instance. A `State` added to a layout renumbers the signals after it
outside the region, not the page's, and one created only under a condition
moves the numbers of those after it in its scope. A number is not stable: tests read identities
from the rendered page, not write them down.

What the server does with an identity the render does not have:

- An argument's identity only names the signal the render again rebuilds for
  that argument; its value is the entry's, decoded by the parameter's type (a
  wrong type is a 400).
- An entry of `signals` goes to the signal of the render with that identity
  and the same type descriptor; one without such a signal is ignored, and one
  of another type leaves that signal at its initial value. So when the
  component creates its signals in another order (another build, a `State`
  under a condition), a sent value can land on another signal of the same
  type. Create a shard's signals unconditionally, before any that depend on
  data.
- A page left open across a deploy does not reach the new server with the old
  render's identities: every request the runtime makes carries the page's
  build in `X-Templstack-Page`, the server answers one of another build with
  412 and nothing runs, and the page reloads, once. The build covers the
  program (a digest of the executable) as well as the browser's files, so any
  deploy of a new binary counts. The handler, stream or shard waiting on the
  request stays pending until the page goes, with no failure shown. The
  reload goes through the navigation, so a leave guard (`ConfirmLeave`) asks
  once; when the visitor keeps the page, that request and every later one of
  the page fail and `x.Failed()` reads `stale page`. Without a guard the
  reload loses what the visitor typed and did not save. After two such
  reloads within a minute (the old page came back from a cache, servers of
  two builds take turns), or without `sessionStorage`, the runtime does not
  reload again: it reports it once and
  the request fails: `x.Failed()` reads `stale page`.

```
curl -X POST -H 'Content-Type: application/json' -H 'X-Templstack-Request: 1' \
  -d '{"instance":"1","args":[[0,"t","gol"],"5"],"signals":{}}' \
  http://127.0.0.1:8080/_templstack/shard/shards.results
```

The answer is 200 with `Content-Type: text/html; charset=utf-8`,
`Cache-Control: no-store`, `X-Templstack-Token`, the token every marker in the
content carries, and `X-Templstack-Digest`. The body is the content without the shard comments:
`<ul class="matches"><li>golang</li></ul>`, then its signal table `<!--ts= TOKEN {"s":[...]}-->`
when its markers capture signals or its content makes state (each value once, never shown; the digest covers
it but for state no marker reads, which changes nothing shown, so a 204 leaves the browser's value and the next
request sends it again; requests do not change). With `-H 'X-Templstack-Digest: D'` naming that digest the answer is 204 without a body.

## Limits today

- Every `State` made inside a shard reaches the browser, captured or not, and is
  sent back with every request, so it must fit one: a type the codec carries
  (`int`, `float64`, `string`, `bool`, slices and structs of exported, untagged,
  unembedded fields of these; not `int64`, `time.Time`, a map, a pointer or an
  interface), a type descriptor of at most 4096 bytes, a struct of at most 64
  fields, and at most 4096 signals in a shard's scope, nested shards included.
  This counts state no marker reads too: keep large data in a plain variable.
  State outside shards has no limit. Anything else fails the first render
  (`internal/render/scope.go`), as a marker that captured it would: `rx.State:
  signal ID of type map[string]int in shard instance N: type map[string]int is
  not a value of the reactive vocabulary; a shard request sends this signal back
  and could not carry it` (an `int64` adds `use int and convert at the boundary,
  as int(id)`; `time.Time` names its unexported field), the same with `...a
  struct of more than 64 fields`, or `rx.State: shard instance N creates more
  than 4096 signals, with the shards in it; a shard request sends them all back
  and could not carry them`. Keep such a value in a plain Go variable, or
  convert it to a type that travels.
- A request carries the shard's state. When it would exceed what the server
  accepts (1 MiB body, 100000 elements in one value, 4096 signals in the
  scope), the browser does not send it and logs one error naming the shard, the
  limit and the signal; the content stays until the state is back under it.
- The generator treats a component as a shard only when its own package passes
  it directly to `ui.NewShard0` to `NewShard3`, not through a wrapper, from
  another package or as a generic component. This affects only its warnings,
  not what runs.
- A plain argument stays as placed; to vary it, pass a signal. No wrapper
  element, no streaming.
- Not inside `<textarea>` or `<title>`: the render fails with `ui: shard "NAME"
  is placed inside <textarea> or <title>, whose content the browser shows as
  text; place it outside`.

## Redirects

A shard that renders `@ui.Redirect(to)` or `@ui.Moved(to)` on a render again,
or whose function returns one, answers 204 with the destination in
`X-Templstack-Redirect`, `Cache-Control: no-store`, no body and no token
(`internal/integration/account/index.templ`: the shard `account.status` redirects to
`/signin` once the visitor signed out). The browser keeps the shard's content
until the destination replaces the page, and goes there replacing the current
history entry: the shard was part of the page, not a place the visitor chose.
A refused destination answers 500 and the content stays; an answer to a
request a later one superseded is ignored (`docs/navigation.md`).

## Failing with a status

A shard that renders `@ui.Fail(status)` on a render again, or whose function
returns it, answers that status with its plain answer as the only body (its
text, and for a 404 `404 page not found`, the answer of a name nothing
declares), `Cache-Control: no-store` and no token; it is not logged. The browser keeps the
shard's content and reports the failure in the console, as for any failed
render again; the next change tries again. A redirect recorded in the same
render wins. In the page's first render a shard is part of the page, so a
`Fail` there fails the page: the error page renders with the status
(`docs/server.md`, Failing with a status).

## Middleware

A shard created by code of a package of a route tree is rendered again behind
the middleware of that package's directory, by the rules of procedures
(`docs/server.md`): attributed to the code that created it, public when no tree
package created it in a program without route trees (in a program with trees a
declaration that belongs to no tree is served by no handler and answers as an
unknown name: `docs/trees.md`, What a handler serves), a panic at start-up for
code of two different chains. The
request checks (403 for a request from another site, then 405, 403, 415, and 404
for an unknown name) run before the middleware, the body after
it. On a render again the shard's components see the shard request the
middleware handed on, with its values, through `ctx` and `ui.Request(ctx)`;
placed in a page, they see the page's request. A redirect the middleware
answers becomes the shard's redirect answer (204, `X-Templstack-Redirect`),
which replaces the current entry; a refused destination is a 500; another
refusal is a failed request, which keeps the content.

A page places a guarded shard only when the shard's middleware ran for the
page's request, as the start of the page's own chain: `admin.stats`, created
in `admin/`, renders on the pages of `admin/` and below. Placed on a page whose
request did not run it (the root's page, a page of another guarded directory,
a public shard's render again), the render fails as a failing component does:
500, the error page if there is one, and the log says `ui: shard "admin.stats"
is behind the middleware of .../admin, which did not run for this request`.
The first render would otherwise show what a request for the shard refuses.
