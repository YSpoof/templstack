package differ

import (
	"strings"
	"testing"
)

// An entry of knownDifferences excuses what it reads and nothing else: two
// runs that differ in the count alone are equal as the entry reads them; a
// difference beside it, a failed run, and a render the entry does not
// excuse stay.
func TestKnownExcusesOnlyWhatItReads(t *testing.T) {
	run := func(mode, count, rest string) outcome {
		markup := `<p class="count">Rendered ` + count + ` times.</p><p>` + rest + `</p>`
		o := outcome{before: &snap{Raw: markup, Markup: new(markup), Title: "t", Path: "/"}}
		o.nav.Render = new(mode)
		return o
	}
	counted := known{why: "counts its renders", reads: []reading{renders}}
	a := run("server", "4", "same")
	if got := beyond(counted, a, run("browser", "5", "same"), false); len(got) != 0 {
		t.Errorf("the count alone: %v", got)
	}
	if got := beyond(counted, a, run("browser", "5", "other"), false); len(got) != 1 || !strings.HasPrefix(got[0], "markup: ") {
		t.Errorf("a difference beside the count: %v", got)
	}
	failed := run("browser", "5", "same")
	failed.failure = "no templstack:navigate in 20 seconds"
	if got := beyond(counted, a, failed, false); len(got) != 1 || !strings.Contains(got[0], "browser run failed") {
		t.Errorf("a failed run: %v", got)
	}
	if got := beyond(counted, a, run("server", "5", "same"), false); len(got) != 1 || !strings.HasPrefix(got[0], "render: ") {
		t.Errorf("the browser run rendered by the server, which the entry does not excuse: %v", got)
	}
	byServer := known{why: "the server answers the full page", render: true}
	if got := beyond(byServer, a, run("server", "4", "same"), false); len(got) != 0 {
		t.Errorf("the render alone: %v", got)
	}
	if got := beyond(byServer, a, run("server", "5", "same"), false); len(got) != 1 || !strings.HasPrefix(got[0], "markup: ") {
		t.Errorf("an entry of the render excuses no markup: %v", got)
	}
}

// Every entry says why, and excuses something: what it reads, or the
// render.
func TestKnownEntriesAreNarrow(t *testing.T) {
	for key, k := range knownDifferences {
		if k.why == "" || (len(k.reads) == 0) == !k.render {
			t.Errorf("%s: an entry gives why and either what it reads or render: %+v", key, k)
		}
	}
}

// The time-driven entries may be equal in a run; the entries whose
// difference is by design stay strict.
func TestKnownTimeDrivenEntries(t *testing.T) {
	want := map[string]bool{"streams /{$}": true, "runtime_events /{$}": true, "shard_options /{$}": true, "triggers /{$}": true}
	for key, k := range knownDifferences {
		if k.sometimes != want[key] {
			t.Errorf("%s: sometimes is %t, want %t", key, k.sometimes, want[key])
		}
	}
}

// The triggers entry reads the seconds the page counts and nothing else:
// two captures that differ in the count alone are equal as it reads them,
// in the region's raw form and in the development check's markup; a
// difference in the line at the end of the page stays.
func TestKnownTriggersReadsTheTicks(t *testing.T) {
	run := func(mode, ticks, seen string) outcome {
		raw := `<p><span class="ticks"><!--ts$ T 0bd5.2 [["0:0"]]-->` + ticks + `<!--/ts$ T--></span></p><p><span class="seen"><!--ts$ T 0bd5.7 [["0:3"]]-->` + seen + `<!--/ts$ T--></span></p>`
		markup := `<p><span class="ticks">` + ticks + `</span></p><p><span class="seen">` + seen + `</span></p>`
		o := outcome{before: &snap{Raw: raw, Markup: &markup, Title: "t", Path: "/"}}
		o.nav.Render = new(mode)
		return o
	}
	k := knownDifferences["triggers /{$}"]
	if got := beyond(k, run("server", "0", "0"), run("browser", "1", "0"), false); len(got) != 0 {
		t.Errorf("the ticks alone: %v", got)
	}
	if got := beyond(k, run("server", "0", "0"), run("browser", "12", "0"), false); len(got) != 0 {
		t.Errorf("the ticks alone, two digits: %v", got)
	}
	if got := beyond(k, run("server", "0", "0"), run("browser", "1", "1"), false); len(got) != 1 || !strings.HasPrefix(got[0], "markup: ") {
		t.Errorf("a difference in seen beside the ticks: %v", got)
	}
}
