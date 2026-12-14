package main

import (
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/yspoof/templstack/ui/uitest"
)

// TestClockPage checks that the page starts the clock without a click,
// when its paragraph first comes into view, and that the payload tells the
// browser to start it again: ["streams.clock","latest","restart"].
func TestClockPage(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/").Body
	for _, want := range []string{`class="clock"`, ` t visible/once `, `streams.clock`, `restart`, `class="reconnecting" hidden`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page lacks %s:\n%s", want, page)
		}
	}
}

// TestClock reads the clock's first three values and then goes away, as a
// page does: the clock never ends by itself. In a synctest bubble the
// clock starts at midnight UTC and waiting takes no real time. The first
// value comes at once.
func TestClock(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := uitest.New(t, Handler())
		answer := c.StreamFirst(3, clock)
		values, failed := uitest.Frames[string](answer)
		if answer.Status != http.StatusOK || failed || !slices.Equal(values, []string{"00:00:00", "00:00:01", "00:00:02"}) {
			t.Errorf("%d, failed %v, %q", answer.Status, failed, values)
		}
	})
}
