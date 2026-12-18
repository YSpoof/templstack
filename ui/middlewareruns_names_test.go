package ui

import (
	"net/http"
	"slices"
	"testing"
)

// An update of a live connection's names is an HTTP request of its own: it
// runs the root middleware once for each live shard, live resource and
// server event it lists, at the item's own path, and not for the update
// itself, as a connect does (TestMiddlewareRunsLiveConnectShardAndEvent).
func TestMiddlewareRunsLiveNamesUpdate(t *testing.T) {
	setDev(t, false)
	var log runsLog
	tree := cookieTree(t, counting(&log))
	withLink(t, eventKey, "uiEventTest:public", tree.root)
	server := liveServer(t)
	_, id := openRaw(t, server, `{"shards":{"uiLiveCookieTest.one":0}}`, withToken)
	log.take()
	res := postNames(t, server, `{"conn":"`+id+`","token":"`+namesToken+`","shards":{"uiLiveCookieTest.one":0,"uiLiveCookieTest.two":0},"resources":{"uiRunsTest.live":0},"events":["uiEventTest:public"]}`, withToken)
	if res.StatusCode != http.StatusNoContent {
		t.Fatalf("update: %d", res.StatusCode)
	}
	got := log.take()
	slices.Sort(got)
	want := []string{
		"POST " + eventPath + "uiEventTest:public old",
		"POST " + resourcePath + "uiRunsTest.live old",
		"POST " + shardPath + "uiLiveCookieTest.one old",
		"POST " + shardPath + "uiLiveCookieTest.two old",
	}
	if !slices.Equal(got, want) {
		t.Errorf("runs\n%q\nwant\n%q", got, want)
	}
}
