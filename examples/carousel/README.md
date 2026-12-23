# Carousel

A carousel with no script: five slides in a track that snaps to a slide,
Previous and Next buttons, a dot per slide, and autoplay every 3.5 seconds
that pauses while the pointer is over it. The buttons scroll the track with
`ScrollToChild`, and a scroll by hand moves the current dot when it ends.
The space key stops and starts the autoplay, except while typing in the
note field; a right click on the track opens a menu at the pointer; a button
shows the carousel in fullscreen. Below it, a playlist whose one click
handler knows the row clicked, a ⋮ menu anchored to its button, and lyrics
whose current line is centred in their panel.

Run it from the repository's root and open <http://127.0.0.1:8080>:

```sh
scripts/capped.sh go run ./examples/carousel
```

Try: press `Next` and `Previous`, or a dot: the track scrolls smoothly to
that slide, and the page itself does not move. Swipe or scroll the track by
hand: the current dot follows when the scroll ends. Leave the pointer off
the carousel and it goes on by itself; rest it on the carousel and it waits.
With reduced motion asked for in the system's settings, the track jumps
instead of scrolling smoothly: a CSS media query, no Go.

Press space: the autoplay stops, and the page does not scroll; press it
again to go on. Type a space in the note field: it goes into the field, and
the autoplay keeps its state. Right-click the track: a menu opens where the
pointer is; `Centre on the screen` scrolls the page smoothly until the
carousel is in the middle, `First slide` goes back to slide 1. A click on an
item closes the menu, one between the items does not, and one elsewhere on
the page does. Press
`Fullscreen`, and `Exit fullscreen` or Escape to come back.

In the playlist, press a `Play` button: `Picked:` names its track, read from
the row's `data-track` by the list's one handler, wherever in the button the
click landed. Press `⋮`: its menu opens right below it (Chrome 133, Firefox
141, Safari 18.4 and later; elsewhere in the middle of the window). Press
`Next line`: the lyrics panel scrolls until the line is in its middle, and
the page does not move.

- `app.templ`: `Ref(ctx)` names the track, `track.ScrollToChild(i)` scrolls
  it to slide `i`; `on.ScrollEnd` reads `e.ScrollLeft()` and
  `e.ClientWidth()`; `on.Interval` with `on.PointerEnter` and
  `on.PointerLeave` is the autoplay. `on.Window(on.KeyDown(...,
  on.Keys("space"), on.Prevent, on.NotEditable))` is the shortcut;
  `on.ContextMenu` reads `e.ClientX()` and `e.ClientY()` into the menu's
  `Style`, and one click handler on the menu closes it when
  `e.TargetMatches("button")`; `stage.ScrollIntoView(AlignCenter, Smooth)` centres the carousel;
  `stage.RequestFullscreen()` and `ui.ExitFullscreen()` with a signal flipped
  in `on.Document(on.FullscreenChange(...))`. The playlist's list reads
  `e.TargetData("li", "track")`; `more.ShowPopoverAt(opener)` anchors the
  menu, placed by its CSS (`position-anchor: auto; position-area: ...`);
  `lyrics.ScrollToChild(line.Get(), AlignCenter, Smooth)` centres a line.
- `slides.go`: the slides and the lyrics, two resources without arguments
  (the template reads them with `Get(ctx)`, so the browser renders the page
  as the server does), and `slideAt` and `step`, package functions the
  handlers call in the browser.
- `carousel_test.go`: the page the server renders, and the package functions.
- `differ_e2e_test.go`: the page looks the same rendered by the server and by
  the browser.
- `carousel_e2e_test.go`: the buttons, a dot, a scroll of the track and the
  autoplay in headless Chrome, the track below the fold; then the menu at
  the pointer, the centred scroll, a refused fullscreen request, and the
  space key in the field and on the page; then the playlist's picked row,
  the anchored menu and the centred line.

Read `docs/refs.md` ("Scrolling a container to a child", "Scrolling an
element into view", "Fullscreen", "A popover beside its opener"),
`docs/expressionhandlers.md` ("Events") and
`docs/handleroptions.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/carousel`.
