# View transitions

Navigations in place and a shard's update animated from CSS alone:
`data-templstack-transition` on `html` runs every navigation in place in a
view transition of type `forward` or `back`, with `same` beside it when it
shows the path already shown; on an element around a shard,
each of its updates in one of type `shard`. The page's style animates them.

Run it from the repository's root and open <http://127.0.0.1:8080> in a
browser with view transitions (Chrome, Edge, Safari 18, Firefox 144):

```sh
scripts/capped.sh go run ./examples/transitions
```

Try: type `te` into the search; the list fades out and the new one slides in;
the field keeps its focus and caret. Follow "About": the page slides in from
the right; go back: from the left. Follow the link of the page you are on:
nothing slides. Turn on "reduce motion" in your system's
settings: the list changes at once. Without the attribute, or with
`data-templstack-transition="off"`, nothing is animated.

- `search.go`: the shard, `ui.NewShard1`, and its words.
- `app.templ`: the layout opts in on `html`; its `style` slides the page by
  type (`:active-view-transition-type(forward)`, `back`), stills it for
  `same` (those rules come last: they are as specific) and names the list
  for a shard transition; the search page's `section` opts its shard in.
- `about.templ`: the second page.
- `transitions_test.go`: both pages opt in and carry the style; the shard
  answers its request.

Read `docs/transitions.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/transitions`.
