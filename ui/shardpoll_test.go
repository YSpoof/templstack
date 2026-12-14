package ui

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"
)

// The shards of the tests of PollIn: asks is what each render asks for.
var (
	pollAsks   []time.Duration
	pollShard  = NewShard0("uiPollTest.jobs", func() templ.Component { return pollComponent(pollAsks) }, Every(10*time.Second))
	pollNested = NewShard0("uiPollTest.outer", func() templ.Component {
		return templ.Join(text("<p>outer</p>"), pollShard.Component())
	}, Every(10*time.Second))
	pollUnpolled = NewShard0("uiPollTest.unpolled", func() templ.Component { return PollIn(time.Second) })
)

// pollComponent renders an ask of each of asks, then text.
func pollComponent(asks []time.Duration) templ.Component {
	var parts []templ.Component
	for _, d := range asks {
		parts = append(parts, PollIn(d))
	}
	return templ.Join(append(parts, text("<p>jobs</p>"))...)
}

// withAsks makes the renders of uiPollTest.jobs ask asks for the rest of
// the test.
func withAsks(t *testing.T, asks ...time.Duration) {
	t.Helper()
	old := pollAsks
	pollAsks = asks
	t.Cleanup(func() { pollAsks = old })
}

const emptyShardBody = `{"instance":"1","args":[],"signals":{}}`

// Scenarios "Running job", "Two asks", "Below the minimum", and the other
// bounds and rounding of decision 11.
func TestPollInHeader(t *testing.T) {
	for _, tc := range []struct {
		what string
		asks []time.Duration
		want string // "" for no header
	}{
		{"running job", []time.Duration{time.Second}, "1000"},
		{"two asks", []time.Duration{0, 5 * time.Second}, "5000"},
		{"shortest positive", []time.Duration{5 * time.Second, 0, 2 * time.Second}, "2000"},
		{"below the minimum", []time.Duration{200 * time.Millisecond}, "1000"},
		{"above the maximum", []time.Duration{25 * time.Hour}, "86400000"},
		{"rounded", []time.Duration{1500*time.Millisecond + 600*time.Microsecond}, "1501"},
		{"positive below a millisecond", []time.Duration{400 * time.Microsecond}, "1000"},
		{"zero", []time.Duration{0, 0}, "0"},
		{"no ask", nil, ""},
	} {
		withAsks(t, tc.asks...)
		rw := postShard("uiPollTest.jobs", emptyShardBody, nil)
		if rw.Code != http.StatusOK {
			t.Fatalf("%s: %d %s", tc.what, rw.Code, rw.Body)
		}
		if got, ok := rw.Header()[pollHeader]; tc.want == "" && ok || tc.want != "" && (len(got) != 1 || got[0] != tc.want) {
			t.Errorf("%s: %s = %q, want %q", tc.what, pollHeader, got, tc.want)
		}
	}
}

// Scenario "Page's first render": the page renders, and the marker keeps
// the interval of Every.
func TestPollInFirstRender(t *testing.T) {
	withTokens(t, false)
	withAsks(t, time.Second)
	html := renderIn(t, NewContext(context.Background()), pollShard.Component())
	if want := `<!--ts# uiPollTest.jobs 1 every=10000 []--><p>jobs</p><!--/ts#-->`; html != want {
		t.Errorf("rendered %s, want %s", html, want)
	}
}

// Scenario "Nested shard asks": the ask of a shard placed in the requested
// one does not count.
func TestPollInNested(t *testing.T) {
	withAsks(t, time.Second)
	rw := postShard("uiPollTest.outer", emptyShardBody, nil)
	if rw.Code != http.StatusOK || !strings.Contains(rw.Body.String(), "<p>jobs</p>") {
		t.Fatalf("%d %s", rw.Code, rw.Body)
	}
	if got, ok := rw.Header()[pollHeader]; ok {
		t.Errorf("%s = %q for a nested shard's ask", pollHeader, got)
	}
}

// Scenario "Shard without Every", and the other failures: outside every
// shard, a negative wait, in a page's render and in a render again.
func TestPollInFails(t *testing.T) {
	page := func(c templ.Component) error {
		return c.Render(NewContext(context.Background()), new(strings.Builder))
	}
	for _, tc := range []struct {
		what  string
		err   error
		wants []string
	}{
		{"without Every", page(pollUnpolled.Component()), []string{"uiPollTest.unpolled", "ui.Every"}},
		{"outside every shard", page(PollIn(time.Second)), []string{"outside every shard"}},
		{"negative", page(PollIn(-time.Second)), []string{"negative"}},
	} {
		if tc.err == nil {
			t.Errorf("%s: no error", tc.what)
			continue
		}
		for _, want := range tc.wants {
			if !strings.Contains(tc.err.Error(), want) {
				t.Errorf("%s: %v does not name %q", tc.what, tc.err, want)
			}
		}
	}
	captureCallLog(t)
	if rw := postShard("uiPollTest.unpolled", emptyShardBody, nil); rw.Code != http.StatusInternalServerError {
		t.Errorf("render again without Every: %d", rw.Code)
	}
	withAsks(t, -time.Second)
	if rw := postShard("uiPollTest.jobs", emptyShardBody, nil); rw.Code != http.StatusInternalServerError || rw.Header().Get(pollHeader) != "" {
		t.Errorf("negative in a render again: %d %q", rw.Code, rw.Header().Get(pollHeader))
	}
}
