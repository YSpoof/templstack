package main

// slides are the carousel's five slides.
var slides = []string{"Dawn", "Noon", "Dusk", "Night", "Storm"}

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
