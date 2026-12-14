package ui

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
)

// The shards of the tests of options.
var (
	optionsSearch = NewShard1("uiOptionsTest.search", func(q string) templ.Component { return text("<p>" + q + "</p>") },
		Debounce(300*time.Millisecond))
	optionsFeed = NewShard0("uiOptionsTest.feed", func() templ.Component { return text("<p>feed</p>") },
		Every(10*time.Second), Debounce(200*time.Millisecond))
	// optionsParent places the search, as a shard's content does.
	optionsParent = NewShard0("uiOptionsTest.parent", func() templ.Component {
		return templ.Join(optionsSearch.Component("go"), optionsSearch.Lazy("x", text("<p>wait</p>")))
	})
)

// readShardLimits reads the limits of browser/testdata/shards.json.
func readShardLimits(t *testing.T) map[string]int64 {
	t.Helper()
	data, err := os.ReadFile("../browser/testdata/shards.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Limits map[string]int64 `json:"limits"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	return table.Limits
}

// Scenarios "Polling too fast" and the limits of the shared table: each
// limit is accepted and one millisecond beyond it panics.
func TestShardOptionLimits(t *testing.T) {
	limits := readShardLimits(t)
	ms := func(n int64) time.Duration { return time.Duration(n) * time.Millisecond }
	for _, tc := range []struct {
		what   string
		option func(time.Duration) ShardOption
		min    int64
		max    int64
	}{
		{"Debounce", Debounce, limits["debounceMinMs"], limits["debounceMaxMs"]},
		{"Every", Every, limits["everyMinMs"], limits["everyMaxMs"]},
	} {
		if tc.min == 0 || tc.max == 0 {
			t.Fatalf("%s: limits %v", tc.what, limits)
		}
		tc.option(ms(tc.min))
		tc.option(ms(tc.max))
		mustPanic(t, tc.what+" below", func() { tc.option(ms(tc.min - 1)) }, tc.what)
		mustPanic(t, tc.what+" above", func() { tc.option(ms(tc.max + 1)) }, tc.what)
	}
	mustPanic(t, "fast polling", func() { Every(100 * time.Millisecond) }, "1s")
	if o := Debounce(1499 * time.Microsecond); o.ms != 1 {
		t.Errorf("rounded to %d ms", o.ms)
	}
}

// Scenario "Same option twice", and an option not made by the constructors.
func TestShardOptionsRefused(t *testing.T) {
	name := uniqueShardName("twice")
	mustPanic(t, "twice", func() {
		NewShard0(name, func() templ.Component { return nil }, Every(time.Second), Every(2*time.Second))
	}, name, "every")
	name = uniqueShardName("zero")
	mustPanic(t, "zero option", func() { NewShard0(name, func() templ.Component { return nil }, ShardOption{}) }, name)
}

// Scenarios "Registration with an option", "Marker of a debounced shard" and
// "In a render again": the words in every placement, none without options.
func TestShardOptionWords(t *testing.T) {
	withTokens(t, false)
	ctx := NewContext(context.Background())
	html := renderIn(t, ctx, templ.Join(
		optionsSearch.Component("go"),
		optionsFeed.Defer(nil),
		optionsFeed.Lazy(text("<i>wait</i>")),
		deferPlain.Component(),
	))
	want := `<!--ts# uiOptionsTest.search 1 debounce=300 ["go"]--><p>go</p><!--/ts#-->` +
		`<!--ts# uiOptionsTest.feed 2 defer debounce=200 every=10000 []--><!--/ts#-->` +
		`<!--ts# uiOptionsTest.feed 3 lazy debounce=200 every=10000 []--><i>wait</i><!--/ts#-->` +
		`<!--ts# uiDeferTest.plain 4 []--><p>plain</p><!--/ts#-->`
	if html != want {
		t.Errorf("rendered\n%s\nwant\n%s", html, want)
	}
	rw := postShard("uiOptionsTest.parent", `{"instance":"5","args":[],"signals":{}}`, nil)
	want = `<!--ts# uiOptionsTest.search 5.1 debounce=300 ["go"]--><p>go</p><!--/ts#-->` +
		`<!--ts# uiOptionsTest.search 5.2 debounce=300 ["x"]--><p>x</p><!--/ts#-->`
	if rw.Code != http.StatusOK || rw.Body.String() != want {
		t.Errorf("render again: %d\n%s\nwant\n%s", rw.Code, rw.Body, want)
	}
}

// The live shards of the tests of options: tool.cards as the shared table
// places it, and a live shard alone.
var (
	toolCards = NewShard0("tool.cards", func() templ.Component { return text("<p>cards</p>") },
		Every(5*time.Second), Live())
	liveCards = NewShard0("uiOptionsTest.liveCards", func() templ.Component { return text("<p>cards</p>") }, Live())
)

// setGeneration makes gen the generation of live shard name for the rest
// of the test.
func setGeneration(t *testing.T, name string, gen uint64) {
	t.Helper()
	hub.mu.Lock()
	defer hub.mu.Unlock()
	n := hub.name(name)
	epoch, counter := n.epoch, n.counter
	n.epoch, n.counter = gen>>32, uint32(gen)
	t.Cleanup(func() {
		hub.mu.Lock()
		defer hub.mu.Unlock()
		n.epoch, n.counter = epoch, counter
	})
}

// Scenarios "Live shard placed" and "Marker of a live polled shard": the
// generation is the last word, after every; the start of the shared table
// comes out as written.
func TestShardLiveWords(t *testing.T) {
	setGeneration(t, "uiOptionsTest.liveCards", 4294967300)
	setGeneration(t, "tool.cards", 4294967300)
	ctx := NewContext(context.Background())
	token := render.From(ctx).Token()
	html := renderIn(t, ctx, templ.Join(liveCards.Component(), toolCards.Lazy(text("<i>wait</i>"))))
	want := `<!--ts# ` + token + ` uiOptionsTest.liveCards 1 live=4294967300 []--><p>cards</p><!--/ts# ` + token + `-->` +
		`<!--ts# ` + token + ` tool.cards 2 lazy every=5000 live=4294967300 []--><i>wait</i><!--/ts# ` + token + `-->`
	if html != want {
		t.Errorf("rendered\n%s\nwant\n%s", html, want)
	}
	var table struct {
		Starts []struct {
			Name    string `json:"name"`
			Comment string `json:"comment"`
		} `json:"starts"`
	}
	data, err := os.ReadFile("../browser/testdata/shards.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, row := range table.Starts {
		if row.Name == "tool.cards" {
			found = true
			if want := "<!--" + strings.ReplaceAll(row.Comment, "TOKEN", token) + "-->"; !strings.Contains(html, want) {
				t.Errorf("the table's start %s is not what the page wrote", want)
			}
		}
	}
	if !found {
		t.Error("no tool.cards in the shared table")
	}
}

// Scenario "Live given twice".
func TestShardLiveTwice(t *testing.T) {
	name := uniqueShardName("liveTwice")
	mustPanic(t, "twice", func() { NewShard0(name, func() templ.Component { return nil }, Live(), Live()) }, name, "live")
	name = uniqueShardName("liveNil")
	mustPanic(t, "nil option", func() { NewShard0(name, func() templ.Component { return nil }, Live(nil)) }, "nil")
}
