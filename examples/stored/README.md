# Stored state

`LocalStorage` declares a signal whose value lives in the browser's
`localStorage`, `SessionStorage` one in the tab's `sessionStorage`, `Memory`
one in the document's memory alone, shared by the layout and its pages. The
server never knows the value: it renders the initial one, and the browser
shows the stored one as soon as the page is bound. Here: favourites of a
visitor without an account, a heart on every card, and a tip closed for the
tab.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/stored
```

Try: tap a few hearts, reload: they stay. The featured product's two hearts
change together, and so does a second tab. "Favourites" shows a grid of them:
a deferred shard, whose request carries the stored ids. "Save to my account"
sends them to a procedure and clears the key. Close the tip: it stays closed
in this tab, also after a reload, and shows again in a new tab. "Mark seen"
on a card stays for the tab too: one key per product (`stored:seen:p1`),
computed at render from its id. In the
developer tools, Application, Local storage: the key `favorites` holds a
plain JSON array of ids. "Play p3" in the player bar sets a `Memory` signal:
"Favourites" shows it from its first paint; a reload starts again from
nothing, and no storage holds it.

- `app.templ`: the layout, with the style that hides the hearts and the tip
  until the runtime has read storage (`html:not([data-templstack-stored])`),
  the tip, `Heart` and the listing.
- `favorites.templ`: the favourites page, the grid's fallback and the grid.
- `products.go`: the catalogue and `catalogue`, the resource the listing
  reads (so the browser renders it as the server does), the shard, the
  procedure, and `has`,
  `pressed` and `toggle`, which expressions call: they run in the browser
  too, so they loop instead of calling `slices.Contains`.
- `stored_test.go`: what the server renders, the grid for stored ids, and
  the procedure's checks.
- `stored_e2e_test.go`: Chrome with two tabs, storage seeded before the page
  loads, and storage blocked; `memory_e2e_test.go`: the player's `Memory`
  signal on a page reached by a navigation in place.

The stored ids are the visitor's input wherever the server receives them:
the grid and the procedure ignore unknown ids and count each once. Read
`docs/storedstate.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/stored`.
