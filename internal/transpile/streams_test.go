package transpile_test

import (
	"slices"
	"testing"
)

// Requirement "Translating Each": an awaited each with the arguments and
// the function, in handlers and Effect functions; Pending and Failed as for
// procedures; the stream a capture of code p.
func TestStreamSources(t *testing.T) {
	for key, want := range map[string]string{
		"streamEach":       `(feed, feedQuery, feedRows, feedDone) => async () => { (await feed.each(feedQuery.get(), (r) => { feedRows.set(r); })); feedDone.set(true); }`,
		"streamEachNoArgs": `(feedAll, count) => async () => { (await feedAll.each((n) => { count.set(n); })); }`,
		"streamState":      `(feed) => () => { return (feed.pending() && (feed.failed() === "")); }`,
		"streamEffect":     `(feed, feedRows) => async (q) => { (await feed.each(q, (r) => { feedRows.set(r); })); }`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
	js, err := apiCase(t, "streamEach")
	if err != nil || js.Codes != "psss" || !slices.Equal(js.Types, []string{"p", "st", "st", "sb"}) {
		t.Errorf("captures %q %v %v", js.Codes, js.Types, err)
	}
}
