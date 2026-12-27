# Live layout

A layout fed by live data: a player bar whose position a stream keeps
current, and whose "now playing" is a live shard. A navigation between the
pages of its layout replaces the page alone: the bar keeps playing, and the
page's own scroll container scrolls as the window does (`docs/layouts.md`,
Layouts fed by live data).

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/live_layout
```

Try: watch the position run, scroll the page, then follow Queue: the page
changes and goes to the top, the position runs on without a jump, and the
network tab shows no second `POST` to `/_templstack/stream/liveLayout.position`.
Go back: the page comes back where you left it. Press Next: every window
showing the bar shows the next title. Follow "Without LiveState": the bar
under a layout that declares the position with `State`; there each
navigation replaces the body and the stream starts again.

- `app.templ`: the root layout. `{{ pos := LiveState(ctx, player.At()) }}`
  starts from where playback is when it renders, so the first paint is
  right; the stream keeps it current, so its value does not decide whether
  the layout stays.
- `player/`: the bar (`bar.templ`), whose slider the full player (a
  dialog) places again over the same position, the position stream, declared with
  `ui.Restart` and no limits, the live shard `liveLayout.now` and the
  procedure `liveLayout.next`, which invalidates it.
- `visitor.go`: the middleware that names one visitor for everyone, as an
  application without accounts does: only a page that names its visitor has
  its frame leave out the live shard's content and the live state's value.
- `plain/`: the same bar under `State`, for contrast.
- `live_layout_test.go`: the frame digests of the two layouts' pages;
  `live_layout_e2e_test.go` plays it in Chrome under both drivers;
  `views_test.go`: `/plain` names its view's module in development only.

After editing, regenerate:
`go run ./cmd/templstack generate examples/live_layout`.
