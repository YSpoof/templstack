package main

import "github.com/yspoof/templstack/ui"

// slides are the carousel's five slides: static content, so a resource the
// browser reads as the server does.
var slides = ui.NewResource0("carousel.slides", func(cx *ui.Cx) ([]string, error) {
	return []string{"Dawn", "Noon", "Dusk", "Night", "Storm"}, nil
})

// lyricLines are the lines of the lyrics panel.
var lyricLines = ui.NewResource0("carousel.lyrics", func(cx *ui.Cx) ([]string, error) {
	return []string{
		"Grey light on the harbour wall",
		"Gulls that will not land",
		"A kettle and a radio",
		"The tide that keeps its hand",
		"Ropes that creak at noon",
		"Paint that never dries",
		"A ferry late as always",
		"Salt in tired eyes",
		"Lamps along the jetty",
		"One more night, one more call",
	}, nil
})

// slideAt returns the slide a track scrolled to left shows, for slides as
// wide as the track's visible width: the nearest one. left is negative in
// a right-to-left track.
func slideAt(left, width int) int {
	if width <= 0 {
		return 0
	}
	if left < 0 {
		left = -left
	}
	return (left + width/2) / width
}

// step returns the slide by from at, wrapping around n slides.
func step(at, by, n int) int {
	return ((at+by)%n + n) % n
}
