# State in a shard

For someone who has read `docs/shards.md`. A shard's update changes the page
in place, so an element the visitor works in keeps its focus, caret and typed
text, and the state made inside a shard keeps its value across the renders;
this page covers what an update keeps, what a script of the page does around
it, `Keep()`, and `State` inside a shard.

## Updated in place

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
  rebuilt. A shard whose template declares a shadow root has it on the page's
  load and loses it at its first re-render, which leaves the `<template>`
  without effect, and one placed with `Defer` or `Lazy` never has it: only a
  document's own parser attaches a declared root. Attach it from a script
  instead (below, "Scripts and shards"). An element whose inline handler
  (`onclick="..."`, such as `templ.JSFuncCall`) the answer adds or changes is
  new too, so it loses focus; one that only loses its handler is kept (writing a
  handler is a Trusted Types sink, `docs/security.md`).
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
  visitor changed keeps what they typed, ticked or chose, an untouched one
  shows the new default. What a script set in a field counts as the visitor's.
  That holds for every kind of control. For radio
  buttons and a single `<select>` it holds for the whole group: the radio or
  the option the visitor chose stays chosen whatever other one the answer
  marks `checked` or `selected`, newly or not, added or already there. Radio
  buttons are one group when they share a name and a form, also across
  shards. When the answer drops the radio or the option the visitor chose, the
  group is untouched again: it shows what a page loaded now would (the last
  one marked, else no radio, and in a select the first enabled option), and
  follows the answers after that (checked in Chrome; another browser may count
  a radio button the answer adds then as chosen). A field bound to a signal shows
  the signal, as everywhere; to clear it after a save, set the signal the
  server renders (a field bound to a state inside the shard is reset when the
  server renders another value for it, `State inside a shard` below).
- What the runtime gave a sensitive field back after a refused form or
  `cx.Stay(ui.KeepValues)` (`ui.Sensitive`, `docs/forms.md`) does not count as
  the visitor's choice: a radio group or a single `<select>` follows the next
  answer's mark, until the visitor chooses again. Two selects may not: one with
  a `size` above 1 that went back to no option can stay empty when the mark
  lands on the option the visitor had chosen, and one whose `value` a signal
  writes one way shows the option of its signal's value while there is one
  (`docs/bindings.md`). Any other field that the
  runtime had to change, but a hidden input, whose value is its attribute,
  keeps what it was given, and so does, changed or not, a
  number, date or time field and a range or color input without a `value`; an
  untouched text field, checkbox or `multiple` select shows the new default.
- A `<select>` keeps the option the visitor chose when the answer adds, moves,
  marks or removes others around it, also when it disables that option: give
  the options a key, since without keys the choice stays at its position (so
  it does for radio buttons). In a `multiple` select an option the answer
  newly marks `selected` is added to the chosen ones when the visitor chose
  with the modifier key (ctrl or shift), and not after a plain click, which
  also settles the options it deselected. A select the visitor never changed,
  or a single one whose chosen option the answer drops, shows what a page
  loaded now would: the last option marked `selected`, else the first enabled
  one (none with `multiple` or a `size` above 1). A select bound to a signal
  shows the signal's option instead; one with a block or shard inside it is in
  `docs/bindings.md`. The same rules hold for options and radio buttons that a
  block renders again in the browser, the rows of a `for` included: there too a
  radio group or a select whose `checked` or `value` a signal writes
  (`checked?={ … }`, `BindGroup`, `Bind`, `value={ … }`) shows the signal, not
  the visitor's earlier choice. The reactive form for a radio button or a
  checkbox is `checked?={ bool }`; `checked={ … }` writes the text.
  A signal writes the control only when it has `Bind` or `BindGroup`, or when
  the expression in `checked?={ … }` or `value={ … }` itself reads state
  (`checked?={ pick.Get() == v }`). An expression over a local or a row's value
  is plain markup the block writes, though that value came from state:
  `{{ cur := pick.Get() }}` with `checked?={ cur == v }`, or `for _, q := range
  qs.Get()` with `checked?={ q.Answer == v }`. Such a group is unbound, so the
  visitor's pick stays when the data marks another radio. To have the data win,
  read the state in the expression or bind the group.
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
  listener. Signals do not: identities follow render order (`docs/shards.md`, "The request
  on the wire"), with keys or without, so after rows were added, removed or
  moved, a write to a `State` made per row lands on the row now at that
  position. Keep a row's state in the list's signal, bound with `BindAt`
  (`docs/formrows.md`, "Rows"), and write it by the row's key, or refresh the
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
  dropped by the render (`docs/handleroptions.md` has the way to keep a value
  that must not be lost). Leaving the page stops every handler at its next
  wait, a call's or `ui.CopyText`'s: a navigation in place, and a refresh of
  the page in place (`ui.RefreshPage()`, `cx.RefreshPage()`) too
  (`examples/live`, `/plans`).
- If the update fails, the content is replaced by the answer and one console
  error names the shard.

## Scripts and shards

A hand-written script that sets up elements (a date picker, a chart) does so
again when a shard's markup changes. One listener of `templstack:content`
covers that, navigations, the first load and the blocks the browser renders
again (`docs/scripts.md`, Running a script when content appears or changes);
for a shard its `detail` is `{ cause: "shard", elements, name, instance }`.
The event of the shard alone is `templstack:shard` on `document`, fired after
each update with `detail: { name, instance, elements }`; `templstack:navigate`
tells of a page shown in place, with its `swap` and `refresh`
(`docs/runtimeevents.md`, `examples/runtime_events`). `elements` holds the
shard's top-level elements on the page, after the update (a shard has no
element of its own around its content): set up inside them instead of
searching the whole document. Make the setup idempotent: an element kept by the
update is still set up, so mark it (`el.dataset.ready`) or check before adding
listeners. An update resets the text, classes, styles and attributes a script
wrote on a kept element to the answer's; `Keep` (below) protects the
attributes it names, or the whole element. `templstack:beforeshard` fires before
the update, and `e.detail.hold(promise)` makes it wait, for a script that must
finish first (`docs/runtimeevents.md`, `examples/runtime_events`). No script is
needed for a press: while the visitor holds a pointer down on something inside
the shard, or after it in the document, the update waits for the release and
its click, 5 seconds at most. A key, but for a modifier alone, ends that wait
too.
An update in a view transition does not wait for a press that begins between
the answer's arrival and the update (`docs/runtimeevents.md`).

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
  development mode reports, once per document, a kept element that holds any
  marker, a block's, its rows', a shard's or the page region's too. So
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
  by key anywhere in the page: `docs/keptelements.md`.

### Kept elements and content from user data

[`browser/keep.js`, `browser/keepPage.js`; `docs/keptelements.md`]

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

## State inside a shard

A signal made with `State` inside the shard (`likes` in the first example of
`docs/shards.md`) belongs to the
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
carries the value (`docs/formrows.md`, "Rows"; `docs/bindings.md`, "A field of a
struct").

