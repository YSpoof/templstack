# Structure

An `if`, `for` or `switch` whose header reads state is rendered again in the
browser when that state changes, with no request: a **block**. This page has
five of them, and `/many` a list of 1000 rows. A layout, two pages.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/structure
```

Try:

- Filter: type into the field; the list follows at once, and the field keeps
  its caret. Type a note into a row, filter so the row stays: the note stays.
  Each row's `pick` picks its own word.
- Panel: open it; its content was never written by the server. Press `Save in
  a second` and close the panel at once: a handler's timer belongs to the
  page, so `Saved` still counts up. Press `Note in a second` and close it at
  once: that timer is an `Effect`'s, which goes with the panel, and `Noted`
  stays.
- Favourites: tap a fruit; the list is kept in `localStorage` and shows,
  stored, after a reload, before the page settles.
- Rows with their own state: count a row up, reverse the rows (each keeps its
  count), drop `b` and bring it back (it starts from 0).
- A block inside a shard: `Peek` opens without a request; `Grow the shelf`
  asks the server, whose answer keeps the shelf open.
- `/many`: `Render again` renders 1000 rows with two handlers each again.

View the page's source: each block's markup stands between
`<!--ts% ...-->` and `<!--/ts% ...-->`, as templ wrote it.

- `words.go`: the words, `matching`, `toggled`, `reversed` and `first`, plain Go
  that the browser runs too, and the shard `shelf`. `word` is a view type: it
  holds only what the page shows, an id and a text. A block puts every value it
  reads into the page whole, so a block over a slice of a type with a field it
  does not show is refused (`docs/structure.md`, "What reaches the browser").
- `app.templ`: the page `Structure`: `Filter`, `Panel`, `Favourites`,
  `Counters` and `Shelves` with the shard `Shelf`.
- `many.templ`: the page `Many`.
- `structure_test.go`: the page as the server renders it.
- `structure_e2e_test.go`: each scenario in Chrome; `TestManyRowsCost`, with
  `STRUCTURE_COST=1`, measures a render again of 100 and 1000 rows.

Read `docs/structure.md`. After editing a template, regenerate:
`go run ./cmd/templstack generate examples/structure`.
