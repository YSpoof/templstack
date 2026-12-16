package main

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/yspoof/templstack/examples/live_layout/player"
)

var (
	framePattern = regexp.MustCompile(`data-templstack-frame="([0-9a-f]+)"`)
	posPattern   = regexp.MustCompile(`<span class="pos"><!--ts\$ [^>]*-->([0-9.]+)<!--`)
)

// render returns the page at path, rendered when playback is at seconds,
// with its frame digest and the position it shows.
func render(t *testing.T, path string, seconds int) (page, frame, pos string) {
	t.Helper()
	start := time.Now()
	old := player.Clock
	player.Clock = func() time.Time { return start.Add(time.Duration(seconds) * time.Hour) }
	defer func() { player.Clock = old }()
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: %d", path, rec.Code)
	}
	page = rec.Body.String()
	f, p := framePattern.FindStringSubmatch(page), posPattern.FindStringSubmatch(page)
	if f == nil || p == nil {
		t.Fatalf("%s: no frame or position:\n%s", path, page)
	}
	return page, f[1], p[1]
}

// TestFrameKeepsTheBar: the two pages of the root layout, rendered at
// other positions, share the frame digest, as the position is live state
// the stream keeps current; the pages of /plain, whose layout declares it
// with State, do not.
func TestFrameKeepsTheBar(t *testing.T) {
	_, home, at1 := render(t, "/", 1)
	_, queue, at2 := render(t, "/queue", 2)
	if at1 == at2 {
		t.Fatalf("the same position %s", at1)
	}
	if home != queue {
		t.Errorf("the root layout's frames differ: %s %s", home, queue)
	}
	_, plain, _ := render(t, "/plain", 1)
	_, more, _ := render(t, "/plain/more", 2)
	if plain == more {
		t.Errorf("the plain layout's frames are equal: %s", plain)
	}
	if _, again, _ := render(t, "/plain/more", 1); again != plain {
		t.Errorf("the plain layout's frames differ at one position: %s %s", plain, again)
	}
}

// TestBarParts: the bar starts the position stream once on screen, binds
// the slider, which the full player places again, places the live shard,
// and the page's scroll container holds the page region.
func TestBarParts(t *testing.T) {
	page, _, _ := render(t, "/", 3)
	if n := strings.Count(page, `<input class="seek"`); n != 2 {
		t.Errorf("%d sliders, want 2", n)
	}
	for _, want := range []string{`t mount [`, `data-ts-model=`, `liveLayout.now 1 live=`, `<main class="page"><!--ts&`, `data-templstack-visitor="`} {
		if !strings.Contains(page, want) {
			t.Errorf("no %q in\n%s", want, page)
		}
	}
}
