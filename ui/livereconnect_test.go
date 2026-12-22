package ui

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/a-h/templ"
)

// Live shards with a Reconnect bound.
var (
	liveFast = NewShard0("uiLiveTest.fast", func() templ.Component { return text("<p>fast</p>") }, Live(Reconnect(5*time.Second)))
	_        = NewShard0("uiLiveTest.slow", func() templ.Component { return text("<p>slow</p>") }, Live(Reconnect(10*time.Second)))
)

// Scenarios "Bound outside the range" and "Bound given twice".
func TestLiveReconnectOption(t *testing.T) {
	for _, d := range []time.Duration{999 * time.Millisecond, 30*time.Second + time.Millisecond, time.Minute, 0, -time.Second} {
		mustPanic(t, d.String(), func() { Reconnect(d) }, "Reconnect", "1s to 30s")
	}
	for _, d := range []time.Duration{time.Second, 999500 * time.Microsecond, 30 * time.Second} {
		if got := Live(Reconnect(d)).(shardWord).ms; got != d.Round(time.Millisecond).Milliseconds() {
			t.Errorf("Reconnect(%v): %d ms", d, got)
		}
	}
	mustPanic(t, "twice", func() { Live(Reconnect(2*time.Second), Reconnect(5*time.Second)) }, "Reconnect", "twice")
	mustPanic(t, "nil", func() { Live(nil) }, "nil option")
	if o := Live().(shardWord); o.word != liveWord || o.ms != 0 {
		t.Errorf("Live() = %+v", o)
	}
}

// The bound reaches the page in the open frame: the smallest among the
// kept names (scenario "Two bounds on a page"), none without one
// (scenario "No bound"); the start comment is unchanged.
func TestLiveReconnectOpenFrame(t *testing.T) {
	withLiveTimes(t, time.Hour, time.Hour)
	server := liveServer(t)
	for body, want := range map[string]string{
		liveBody("uiLiveTest.fast", "uiLiveTest.slow"):   `["open",["uiLiveTest.fast","uiLiveTest.slow"],[],5000,"ID"]`,
		liveBody("uiLiveTest.public", "uiLiveTest.slow"): `["open",["uiLiveTest.public","uiLiveTest.slow"],[],10000,"ID"]`,
		liveBody("uiLiveTest.public"):                    `["open",["uiLiveTest.public"],[],30000,"ID"]`,
		liveBody("uiLiveTest.fast", "x.unknown"):         `["open",["uiLiveTest.fast"],[],5000,"ID"]`,
	} {
		c := connect(t, server, body, nil)
		if line := c.next(t, 5*time.Second); line != want {
			t.Errorf("%s: open %s, want %s", body, line, want)
		}
		c.cancel()
	}
	if words, _ := placedWords(context.Background(), liveFast.name); len(words) != 1 || words[0] != liveWord+"="+strconv.FormatUint(hub.generation(liveFast.name), 10) {
		t.Errorf("start comment words %v", words)
	}
}
