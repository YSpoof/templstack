package main

import (
	"net/http"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestCarousel checks the page the server renders: five slides, the first
// dot current, the track, the carousel, the ⋮ button, its menu and the lyrics
// named by refs, the menu and the exit button hidden, the space shortcut
// that leaves typing alone, and the playlist's rows with their track.
func TestCarousel(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Body
	if got := strings.Count(page, `class="slide"`); got != 5 {
		t.Errorf("%d slides, want 5", got)
	}
	if got := strings.Count(page, `class="dot current"`); got != 1 {
		t.Errorf("%d current dots, want 1", got)
	}
	if !strings.Contains(page, `aria-label="Slide 1" class="dot current"`) {
		t.Errorf("the first dot is not the current one:\n%s", page)
	}
	if got := strings.Count(page, `data-ts-ref=`); got != 5 {
		t.Errorf("%d refs, want 5 (the track, the carousel, the ⋮ button, its menu and the lyrics):\n%s", got, page)
	}
	for _, want := range []string{
		`<menu class="menu" hidden`,
		`<button class="exit" hidden`,
		`Playing: press space to stop`,
		`keydown/prevent,keys:space,notEditable`,
		`<li data-templstack-key="Dusk" data-track="Dusk"><button>Play <b>Dusk</b></button></li>`,
		`<menu class="more" popover`,
		`Picked: `,
		`<li>One more night, one more call</li>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
	if strings.Contains(page, `<button class="fullscreen" hidden`) {
		t.Errorf("the fullscreen button is hidden:\n%s", page)
	}
}

// TestSlideAt checks the package functions the handlers call in the
// browser, the same Go: the nearest slide of a scroll position, right to
// left included, and the step that wraps around.
func TestSlideAt(t *testing.T) {
	for _, c := range []struct{ left, width, want int }{{0, 320, 0}, {320, 320, 1}, {470, 320, 1}, {490, 320, 2}, {-640, 320, 2}, {100, 0, 0}} {
		if got := slideAt(c.left, c.width); got != c.want {
			t.Errorf("slideAt(%d, %d) = %d, want %d", c.left, c.width, got, c.want)
		}
	}
	for _, c := range []struct{ at, by, want int }{{4, 1, 0}, {0, -1, 4}, {2, 1, 3}} {
		if got := step(c.at, c.by, 5); got != c.want {
			t.Errorf("step(%d, %d, 5) = %d, want %d", c.at, c.by, got, c.want)
		}
	}
}
