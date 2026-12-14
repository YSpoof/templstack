# Triggers

Triggers run a handler for something that is not an event: `on.Mount` once
for a new element, `on.Interval` for the time, `on.SizeChange` for an
element's size, `on.Visible` for the viewport. One page with one of each.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/triggers
```

Try: the name field has focus once the page is bound (`on.Mount` and an
element reference); watch the seconds count up (hide the tab and they wait);
drag the corner of the box and watch its size follow; scroll down to the last
line: it counts once, because of `on.Once`, however often you scroll past.
View the page's source: the server wrote zeros, it cannot know a size or the
viewport.

- `app.templ`: the page; each trigger is spread on its element like a handler.
- `triggers_test.go`: the marker of each trigger on the wire, with its
  options, and the starting state.

Read `docs/triggers.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/triggers`.
