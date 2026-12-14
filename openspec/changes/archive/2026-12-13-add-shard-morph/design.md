# Design

## Context

`bindShard` in `browser/runtime.js` keeps a `content` owner for the bindings
between a shard's comments. `replace(html, sent, token)` parses the answer
through a `template` element, disposes `content`, removes every old node,
inserts the new ones, creates a new owner and walks the new nodes with the
response's own token (`X-Templstack-Token`) and a `redeclaration` record, so
the server's values win for the scope's signals unless the visitor changed
them during the request (`kept`, then one follow-up request). Two-way
bindings (`bind.js`) write a field's property only when it differs from the
signal, so a focused field whose signal already equals its text is not
touched; `numberModel` leaves a number field alone while the visitor types.
Every marker, attribute or comment, starts with the render's token; a marker
without the token in force is ignored (fail closed). Nested shards are bound
by the walk under the content owner, so disposing it disposes them.

Status: the questions at the end are **decided**; the project owner took
every recommendation.

## Goals / Non-Goals

**Goals:** an element the visitor works in survives a render again of its
shard (focus, caret, selection, IME composition, scroll, a typed value); the
binding, owner, signal and token rules stay exactly those of replacement.

**Non-Goals:** keeping bindings alive across a render; morphing pages on
navigation in place; a virtual DOM; per-shard configuration.

## Decisions

### 1. Morph the DOM, rebind everything

The update has three steps, in one synchronous task (no event can run
between them):

1. dispose `content` (every binding of the old content, nested shards
   included, stops: effects, listeners, two-way listeners, procedure calls
   under way);
2. morph the old nodes between the comments into the parsed new nodes;
3. create a new owner and walk the content with the response's token and the
   `redeclaration` record, as today.

Reason: a binding's marker payload holds the token, which every answer
changes, so "keep the bindings of unchanged markers" would need token-free
comparison of payloads, of captures decoded into the registry, and of
owners: a second binding life cycle. Rebinding is the one that exists, costs
what replacement costs, and keeps every rule of the `redeclaration` record,
`readsKept` and the follow-up request untouched.

Answer to "a binding whose element survived but whose marker changed": no
binding survives; the element is bound from its new attributes.

### 2. The morphed content equals the new render, except live state

After step 2 every node's type, tag, attributes, text and comment data equal
the parsed answer's, with two exceptions: the live state of form controls
(decision 4) and the live attributes of decision 5. Consequences:

- every `data-ts-*` attribute and marker comment carries the new token; an
  attribute the old element had and the new one lacks (an old marker
  included) is removed, so nothing with the old token is left to bind;
- nested shard comments are ordinary comments for the morph; their content
  is morphed like any other and bound by the walk;
- class names added by toggles or by other code, inline styles and attributes
  that scripts added are reset to the render, as replacement does today.

### 3. Matching

Per parent, over its child nodes, in one pass over the new children:

- A **key** is the element's `data-templstack-key` attribute, else its `id`,
  compared among siblings only. Keys need not be unique on the page: two
  instances of a shard may repeat their rows' keys.
- A new child with a key takes the unused old sibling with the same key, the
  same tag and namespace (for `input`, the same `type`), moving it to the
  current place when it is not there. Without such a sibling it is inserted.
- A new child without a key takes the next unused old sibling at the current
  place when that sibling has no key and has the same node type, and for an
  element the same tag, namespace and `input` type. When it does not, one
  step of look-ahead decides: if that old sibling fits the next new child,
  the new child is inserted and the old one waits; else if the old sibling
  after it fits the new child, the first old one counts as removed and the
  second is taken; else the new node replaces the old one. An old keyed
  element is never matched by position. (Added while building: without the
  look-ahead, a removed or inserted node of another kind, such as an error
  message above a field or the empty text node a reactive text leaves,
  shifted every later sibling and replaced the focused field.) The
  look-ahead steps over text nodes of white space only, on both sides:
  templ writes `" "` between inline siblings, so an inserted or removed
  element comes with its space, and one step would otherwise see the space
  and replace the field after it. (Added after review.)
- Old siblings left unused are removed, before any node is placed, so a
  kept node is moved only to reorder.
- Keys repeated among the new or old siblings of one parent: that parent's
  children match by position only, and in development one console error per
  update names the shard and the parent's tag, not the key: a key is content
  (an e-mail address, say).
- A matched element: attributes synced (set changed and new, remove missing),
  each named by its namespace and local name (`setAttributeNS`), so a kept
  SVG element that gains `xlink:href` has it in the XLink namespace as the
  parser gives it; then its children matched the same way. A `textarea`'s
  text child is synced as text, which changes its default value only.
- Never kept, always replaced by the answer's element, because keeping it
  would run, load or show what replacement does not (added after review):
  - `template` (its content is a fragment the walk does not bind);
  - `script`, HTML or SVG: a script the page's parser left unstarted (a
    non-JavaScript type, empty, no `src`) runs when a kept one gains a
    JavaScript type and text, or a `src` (confirmed in headless Chrome);
    parsed answers are inert, so a replaced one never runs;
  - an `iframe` whose `sandbox`, `allow`, `allowfullscreen`,
    `referrerpolicy`, `credentialless`, `src` or `srcdoc` differs. Writing
    the attributes in a safe order (policy first, then `src`/`srcdoc`) was
    rejected: whether a sandbox or policy written before the navigation
    holds for it depends on when each browser takes it (headless Chrome
    loaded a new `srcdoc` under the old, looser sandbox with source order);
    a policy changed without a new document does not apply to the document
    already loaded, which replacement would load anew; and a changed `src`
    on a kept frame navigates it, adding a history entry, where replacement
    adds none. Replacing gives exactly what replacement gives;
  - an element hosting a shadow root (`shadowRoot` not null) or whose answer
    declares one (a `template` child with `shadowrootmode`): the morph does
    not reach shadow content, which would show the old render. A closed
    root a script attached is invisible to the runtime; its host needs a
    key that changes.
- Text and comments: `data` written when it differs.

Reason for keys among siblings: lists are where rows are inserted above the
edited one; ids are page-wide and two instances of one shard would collide.
Reason for `data-templstack-key`: the framework's attributes that authors
write are `data-templstack-*` (`-reload`, `-preload`), which the shared
protocol table pins in Go and JavaScript; `data-ts-*` is reserved for
markers. Reason for `id` too: lists that already carry ids work unchanged.
To force a fresh element (a widget that must start over), change its key.

An empty key is a key; an element is unkeyed only without both attributes.

Moves use `moveBefore` where the browser has it (it keeps focus, selection,
scroll, iframes and running media) and `insertBefore` elsewhere. Inserting a
row above another moves nothing; only reorders move.

All DOM access goes through `dom.js` (`get`, `call`, `getAttribute`), since
markup can shadow members (`<input name="nextSibling">`). `dom.js` gains
`moveBefore(parent, node, ref)`, which looks the method up on every call
rather than through the member cache, so a test can remove it from the
prototype to be a browser without it. `browser/embed.go` lists `morph.js`
in its `//go:embed` line (the module list the server serves).

### 4. Form controls keep their live state by the browser's own rules

The morph never writes `value`, `checked`, `selected` or
`selectionStart`/`End`. It writes the `value` and `checked` attributes, an
`option`'s `selected` attribute and a `textarea`'s text, which are defaults.
HTML's dirty flags then decide: a control the visitor changed keeps its live
value; one the visitor did not touch shows the new default. A bound control
follows its signal through the new two-way binding, which writes only a value
that differs (so a focused field whose signal holds its text keeps caret and
composition). The server still resets a bound field by rendering another value
for its signal (requirement "Server values win inside a rendered-again
shard").

Alternatives rejected: "skip the focused element entirely" (the server could
never change its attributes, `disabled` or `aria-*` included); "keep the
value of every field whose value differs from its old default" (reimplements
the dirty flag, worse).

### 5. Live attributes

`open` on `details` and `dialog` is state the browser changes on its own (a
click on the summary, `showModal`). On a kept element the morph leaves `open`
as it is. One small list in `morph.js`, `liveAttributes`; nothing on the
server reads it. A bound `open` still follows its signal: on its first run
the attribute binding writes `open` on `details` and `dialog` when its
presence differs from the value (as it syncs a form control's live state),
since the signal already holds the server's value and no later change would
write it. (Added after review.)

The runtime's own marks (`current.js`) are state the browser side adds too:
`data-templstack-pending` on the link being followed and `aria-current` on
links to the page on screen. A kept element keeps such a mark the runtime
owns when the answer lacks the attribute, so the pending mark does not drop
out in the middle of a navigation; when the answer writes the attribute, it
is the application's, and the runtime forgets its record (`forgetMark`), so
a later marking pass does not remove it. (Added after review.)

### 6. Focus put back

Before step 2 the runtime notes the active element when it lies between the
shard's comments, with its selection when it has one. After step 3, when that
element is still in the document and no longer focused (a move without
`moveBefore`), it is focused again with `preventScroll` and its selection
restored. A focused element that was removed is not replaced by another:
focus goes where the browser puts it, as today. Putting focus back is best
effort: an element whose `focus` or `setSelectionRange` throws leaves the
update standing, neither failed nor without its follow-up request. (Added
after review: a throw there failed the whole update.)

### 7. Fallback to replacement

The morph replaces content as today when it throws (a bug, or a DOM
exception from a node it cannot handle). One console error names the shard;
bindings are then made as after any replacement. The morph may have moved
nodes of the parsed answer into kept elements, so the replacement parses the
answer again. There is no size limit: the
pass is linear in old plus new nodes, with one key map per parent that has
keyed children, and recursion as deep as the existing walk; parsing and
binding the answer, which replacement already does, cost as much.

### 8. Always on

No switch per shard: a page part whose elements survive is what a visitor
expects, the key is the escape hatch for a fresh element, and a switch is a
name to learn and test. Replacement stays only as the fallback.

### 9. Topcoat

The project models Topcoat (tokio-rs). From the brief and general knowledge:
its shards morph by position, tag and `id`. **Unverified**: whether it has a
key attribute besides `id`, how it treats focused or dirty fields, moves and
live attributes, and whether it falls back to replacement. morphdom and
idiomorph, which are known, key by `id`, offer hooks to skip focused fields,
and do not use `moveBefore` everywhere; this design takes the
position-tag-key matching and leaves the field rule to the browser.

### 10. Tests

- Node, fake DOM (`browser/runtime.morph.test.mjs`): the cases of the specs,
  with element identity (`===`) as the proof that an element was kept; the
  existing shard, rerender and identity tests unchanged and passing.
- `browser/fakeDom.mjs` gains the dirty value and checkedness flags, `focus`,
  `activeElement`, `selectionStart/End`, `moveBefore` (switchable, to test both
  paths), and keeps every existing behaviour.
- Headless Chrome (`examples/hello`, a `filter` page): typing in the middle of
  the text of a search field that sits inside its own results shard keeps
  focus and caret; a row added above the focused row keeps focus, caret and
  the row's unbound field; a scrolled list keeps its scroll; a reorder keeps
  focus. Run once with `moveBefore` removed from the prototype, so the
  `insertBefore` path and the focus restore are covered in a real browser.

## Risks / Trade-offs

- [Visitor text kept where replacement cleared it] An unbound field the
  server renders empty after a save keeps the typed text. → Bind it to a
  signal the server resets, or change its key; documented.
- [Wrong match without keys] A list without keys that gains a row above an
  edited row: the edited field's dirty value stays at its position, now in
  another row. → Keys; documented with the example; tested as the known
  behaviour.
- [Awaited calls still abandoned] A handler of the shard awaiting a procedure
  when the shard renders again is stopped as today, though its element
  stays. → Unchanged; a later change may keep owners of kept elements.
- [Third-party widgets] Attributes and children a script added inside a
  shard are reset. → As today with replacement; change the key to rebuild.
- [Older browsers] Without `moveBefore`, a reordered row loses scroll inside
  it and an iframe in it reloads. → Focus and selection are put back; the
  rest only on reorders.

## Migration Plan

No wire or server change. Pages keep working; a shard that relied on fresh
elements is listed under Risks. Rollback: restore `replace`.

## Decided Questions

The project owner approved every recommendation.

1. **Key attribute name.** Decided: `data-templstack-key`, and `id` when an
   element has none. Consistent with the other author-written attributes and
   pinned by the protocol table; `data-key` may clash with application
   scripts; `id` alone breaks with two instances of one shard.
2. **`open` on `details` and `dialog`.** Decided: a kept element keeps the
   browser's `open`. Following the render would close what the visitor
   opened on every render of the shard.
3. **Opt-out of morphing.** Decided: none; changing an element's key
   rebuilds it.
4. **Generator warning for keyless rows with form fields.** Decided: no;
   documentation and the example. A heuristic warning on templates is noisy
   and the morph is correct without keys, only less precise.
5. **Size limit above which the content is replaced.** Decided: none; the
   pass is linear (decision 7).
