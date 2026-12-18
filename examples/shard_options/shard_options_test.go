package main

import (
	"net/http"
	"regexp"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/uitest"
)

// marker finds a shard's start comment: its name, instance, words and
// arguments, whatever the render's token.
var marker = regexp.MustCompile(`<!--ts# \S+ (shardoptions\.\w+) ([\d.]+) ((?:[a-z]+(?:=\d+)? )*)(\[[^>]*\])-->`)

// TestPageCarriesTheOptions checks the options in the shards' comments: the
// debounce and the interval in milliseconds, the lazy part's placeholder in
// place of its content. The comments are the point, so they are read from
// Body.
func TestPageCarriesTheOptions(t *testing.T) {
	answer := uitest.New(t, Handler()).Get("/")
	if answer.Status != http.StatusOK {
		t.Fatalf("GET /: status %d", answer.Status)
	}
	page := answer.Body
	got := map[string]string{}
	for _, m := range marker.FindAllStringSubmatch(page, -1) {
		got[m[1]] = strings.TrimSpace(m[3])
	}
	want := map[string]string{"shardoptions.results": "debounce=300", "shardoptions.clock": "every=1000", "shardoptions.comments": "lazy"}
	for name, words := range want {
		if got[name] != words {
			t.Errorf("%s: words %q, want %q", name, got[name], words)
		}
	}
	if !strings.Contains(answer.Body, `class="placeholder"`) || strings.Contains(answer.Body, `class="comments"`) {
		t.Errorf("the lazy part is rendered in the page:\n%s", answer.Body)
	}
}

// TestShardsAnswer asks for each shard as the browser does.
func TestShardsAnswer(t *testing.T) {
	c := uitest.New(t, Handler())
	page := c.Get("/")
	for name, tc := range map[string]struct {
		shard any
		args  []any
		want  string
	}{
		"shardoptions.results":  {results, []any{"go"}, "<li>golang</li><li>gopher</li>"},
		"shardoptions.clock":    {clock, nil, `<p class="clock">Rendered `},
		"shardoptions.comments": {comments, nil, "Loaded when it came near."},
	} {
		content := c.Refresh(page.Shard(tc.shard, 1), tc.args...)
		if content.Status != http.StatusOK || !strings.Contains(content.Body, tc.want) {
			t.Errorf("%s: status %d, want 200 with %s:\n%s", name, content.Status, tc.want, content.Body)
		}
	}
}
