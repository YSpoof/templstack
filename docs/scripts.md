# Scripts of your own

For someone who has read `docs/reactivity.md` and `docs/shards.md`. The
framework needs no JavaScript of yours, but an application may keep some: a
player, a chart, a library bound to elements. This page says what the browser
keeps of what such a script set when it renders content again, how the script
and handlers exchange values, and the one
event that tells the script that content is on screen. Loading a script:
`docs/files.md`.

## Talking to handlers

A script sends a value to a handler with `dispatchEvent(new CustomEvent("app:state",
{ detail: { State: "paired" } }))`, which `on.Window(on.Event("app:state", ...))` reads
with `DetailOf`, and hears a handler's `Dispatch("app:pair", value)` with
`document.addEventListener("app:pair", (e) => ... e.detail ...)`. The keys are the Go field
names, and the match is exact: `docs/handlers.md`, "Details that are not texts". Send
once the page is ready (`docs/files.md`): no handler hears an event before.

## What a block keeps when it renders again

A block morphs its new markup into the page, as a shard does (`docs/shardstate.md`),
so what a script of yours set on an element is gone unless it is kept:

| An element of a block when it renders again | Result |
| --- | --- |
| a row whose markup and values are the same | untouched: element, bindings, every attribute a script set |
| a row that changed, its key the same | morphed in place: focus, caret, typed text, form state and `open` stay; every attribute the render lacks is removed, `Keep` aside |
| a row with a new key | a new element: marks lost; so is a row removed and added again |
| the rows reordered | each element moves with its key, marks with it |
| the whole region rendered again (the number of lists changed, say) | morphed as a changed row is, every row of it |
| `Keep("class", "data-x")` on the element | morphed, but the listed attributes keep the page's values; the others follow the render |
| `Keep()` on the element | never morphed or bound: its children and attributes stay, and a change that would alter its content does not show |

The element needs a key, `data-templstack-key` or `id`, equal to its row's key;
without one it is not kept, and development mode reports it. `Keep` may name only
presentation attributes (`docs/shardstate.md`, "Elements that keep the visitor's version"),
not `style`. `Keep("class")` keeps the whole `class`: a class the render adds later
does not show on that element; to follow the render in `class`, keep a `data-*` mark
and style `[data-playing]`. Rows of a loop without a key are matched by position:
marks stay with the position, not with the data.

```templ
templ Tracks(tracks []Track) {
	{{ list := State(ctx, tracks) }}
	<ul>
		for _, t := range list.Get() {
			<li data-templstack-key={ t.ID } class="track" { Keep("class")... }>{ t.Title }</li>
		}
	</ul>
}
```

```js
// The player marks its row; the list may change under it.
player.addEventListener("play", (e) => document.querySelector(`[data-templstack-key="${e.detail.id}"]`)?.classList.add("playing"));
```

What `Keep` does not solve: a library that moves rows or adds elements of its own
inside a block's rows (a drag-and-drop list). Keep such a list in a shard, with
`Keep()` on its container (`docs/shardstate.md`), which then no longer follows its render.
A script that must set up or mark elements again after a block rendered listens
for `templstack:content` (below); marks that must survive without a script's help go
through `Keep` or through state (`runtime.blockKeep.test.mjs`,
`runtime.blockKeepLimits.test.mjs`).

## Running a script when content appears or changes

A script of the application's own (a tooltip library, a chart on a canvas, a
player that marks the playing row) sets up elements when they appear and
again when the browser changed them. One listener covers every moment:
`templstack:content` on `document`, with `detail: { cause, elements }`, fires
after the first load (`ready`), a navigation in place (`navigate`), a shard's
answer (`shard`) and the blocks the browser rendered again (`block`: the rows
added or changed, or the block's top-level elements when more than rows
rendered; an untouched row is not listed); `docs/reference.md`, Events. For
cause `shard` the detail also holds the shard's `name` and `instance`. No
listed element is inside another, so `setUp(root)` over each visits every
element once. Load the script with `ui.Script` (`docs/files.md`) and make its setup
idempotent: an element may be listed again. With no element to list there is
no event: a shard whose answer rendered no element (text only, or nothing)
and a navigation that swapped nothing (`swap: "none"`) fire none; a script
that must act on every shard answer or every navigation listens to
`templstack:shard` or `templstack:navigate`. A page shown in place runs no
script of its body; its `detail.status` tells a layout's script which answer
it came from, an error page's 404 or 500 (`docs/errorpage.md`).

```js
// setUp marks the playing track inside root, and root itself, every time
// (a render resets the attributes a script wrote), and gives each element
// its listener once (a render keeps the element, and its listeners).
const wired = new WeakSet();
const setUp = (root) => {
  for (const el of [root, ...root.querySelectorAll("[data-track]")]) {
    if (!el.matches("[data-track]")) continue;
    el.classList.toggle("playing", el.dataset.track === player.current);
    if (wired.has(el)) continue;
    wired.add(el);
    el.addEventListener("dblclick", () => player.play(el.dataset.track));
  }
};
document.addEventListener("templstack:content", (e) => e.detail.elements.forEach(setUp));
```

A row the browser renders again gets the render's attributes: a class or
`data-*` the script wrote on it is gone, and the row is listed, so the
script marks it again. A mark that must outlive a render without the
script is kept with `{ Keep("class")... }` on the element instead
(`docs/shardstate.md`, Elements that keep the visitor's version): `Keep` for
marks, the event for setting up. The listener may change the elements: the
runtime does not watch the page, so nothing renders again because of it;
moving rows of a loop is the block's to do.
