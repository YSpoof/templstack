# Carousel

A carousel with no script: five slides in a track that snaps to a slide,
Previous and Next buttons, a dot per slide, and autoplay every 3.5 seconds
that pauses while the pointer is over it. The buttons scroll the track with
`ScrollToChild`, and a scroll by hand moves the current dot when it ends.
The space key stops and starts the autoplay, except while typing in the
note field; a right click on the track opens a menu at the pointer; a button
shows the carousel in fullscreen.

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

- `app.templ`: `Ref(ctx)` names the track, `track.ScrollToChild(i)` scrolls
  it to slide `i`; `on.ScrollEnd` reads `e.ScrollLeft()` and
  `e.ClientWidth()`; `on.Interval` with `on.PointerEnter` and
  `on.PointerLeave` is the autoplay. `on.Window(on.KeyDown(...,
  on.Keys("space"), on.Prevent, on.NotEditable))` is the shortcut;
  `on.ContextMenu` reads `e.ClientX()` and `e.ClientY()` into the menu's
  `Style`, and one click handler on the menu closes it when
  `e.TargetMatches("button")`; `stage.ScrollIntoView(AlignCenter, Smooth)` centres the carousel;
  `stage.RequestFullscreen()` and `ui.ExitFullscreen()` with a signal flipped
  in `on.Document(on.FullscreenChange(...))`.
- `slides.go`: the slides, and `slideAt` and `step`, package functions the
  handlers call in the browser.
- `carousel_test.go`: the page the server renders, and the package functions.
- `carousel_e2e_test.go`: the buttons, a dot, a scroll of the track and the
  autoplay in headless Chrome, the track below the fold; then the menu at
  the pointer, the centred scroll, a refused fullscreen request, and the
  space key in the field and on the page.

Read `docs/refs.md` ("Scrolling a container to a child", "Scrolling an
element into view", "Fullscreen"), `docs/expressions.md` ("Events") and
`docs/handleroptions.md`. After editing, regenerate:
`go run ./cmd/templstack generate examples/carousel`.
