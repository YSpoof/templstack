# Carousel

A carousel with no script: five slides in a track that snaps to a slide,
Previous and Next buttons, a dot per slide, and autoplay every 3.5 seconds
that pauses while the pointer is over it. The buttons scroll the track with
`ScrollToChild`, and a scroll by hand moves the current dot when it ends.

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

- `app.templ`: `Ref(ctx)` names the track, `track.ScrollToChild(i)` scrolls
  it to slide `i`; `on.ScrollEnd` reads `e.ScrollLeft()` and
  `e.ClientWidth()`; `on.Interval` with `on.PointerEnter` and
  `on.PointerLeave` is the autoplay.
- `slides.go`: the slides, and `slideAt` and `step`, package functions the
  handlers call in the browser.
- `carousel_test.go`: the page the server renders, and the package functions.
- `carousel_e2e_test.go`: the buttons, a dot, a scroll of the track and the
  autoplay in headless Chrome, the track below the fold.

Read `docs/refs.md` ("Scrolling a container to a child") and
`docs/expressions.md` ("Events"). After editing, regenerate:
`go run ./cmd/templstack generate examples/carousel`.
