package differ

import (
	"cmp"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/yspoof/templstack/internal/differ/testdata/drift"
)

// innerEnv, set in a child of the test binary, runs the TestDifferInner
// tests, which must fail: the parent reads how.
const innerEnv = "TEMPLSTACK_DIFFER_INNER"

// runInner runs the test of pattern (-test.run) in a child of the test
// binary with innerEnv and env set, and returns its output and whether it
// passed.
func runInner(t *testing.T, pattern string, env ...string) (string, bool) {
	t.Helper()
	command := exec.Command(os.Args[0], "-test.run="+pattern, "-test.v", "-test.count=1", "-test.timeout=0")
	command.Env = append(append(os.Environ(), innerEnv+"=1"), env...)
	out, err := command.CombinedOutput()
	return string(out), err == nil
}

// text returns a pointer to s, a snapshot's markup.
func text(s string) *string { return &s }

// differs returns the differences compareSnaps finds, each with its
// field's name, joined by " | ".
func differs(a, b *snap) string {
	markup, ids, title := compareSnaps(a, b)
	var out []string
	for _, d := range []string{prefixed("markup", markup), prefixed("ids", ids), prefixed("title", title)} {
		if d != "" {
			out = append(out, d)
		}
	}
	return strings.Join(out, " | ")
}

// Each difference of two snapshots of the region is found, under its
// field: one text node, one attribute, the order of two state identities
// with the markup equal, the title, the path, a kept element that is
// another node, a region on one side only.
func TestDifferSnapshotDifferences(t *testing.T) {
	raw := `<!--ts% T 1a2b.0 [[0]]--><p class="a">1</p><p>2</p><!--/ts% T ["0:1","0:2"]-->`
	server := &snap{Raw: raw, Markup: text(`<p class="a">1</p><p>2</p>`), Title: "Page", Path: "/p", Kept: []string{"panel"}}
	with := func(edit func(s *snap)) *snap {
		s := *server
		edit(&s)
		return &s
	}
	for _, c := range []struct {
		name, want string
		browser    *snap
	}{
		{"equal", "", with(func(*snap) {})},
		{"text node", "markup at byte 21:", with(func(s *snap) { s.Markup = text(`<p class="a">1</p><p>3</p>`) })},
		{"attribute", "markup at byte 10:", with(func(s *snap) { s.Markup = text(`<p class="b">1</p><p>2</p>`) })},
		{"order of ids", `ids state identities: server [0:1 0:2], browser [0:2 0:1]`, with(func(s *snap) { s.Raw = strings.Replace(raw, `["0:1","0:2"]`, `["0:2","0:1"]`, 1) })},
		{"title", `title server "Page" at /p, browser "Other" at /p`, with(func(s *snap) { s.Title = "Other" })},
		{"path", `title server "Page" at /p, browser "Page" at /q`, with(func(s *snap) { s.Path = "/q" })},
		{"kept node", "ids kept nodes: server [panel], browser []", with(func(s *snap) { s.Kept = nil })},
		{"no region", "markup a region on one side only (server true, browser false)", nil},
		{"no markup", "markup block.js markup unavailable", with(func(s *snap) { s.Markup = nil })},
	} {
		if got := differs(server, c.browser); c.want == "" && got != "" || !strings.HasPrefix(got, c.want) {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if got := differs(nil, nil); got != "" {
		t.Errorf("no region in either run: %q", got)
	}
}

// A difference after the interaction alone, or in what the interaction
// did, is a defect of its own; equal runs have none.
func TestDifferAfterInteraction(t *testing.T) {
	serverRender, browserRender := "server", "browser"
	before := &snap{Raw: `<p>1</p>`, Markup: text(`<p>1</p>`), Title: "Page", Path: "/p"}
	run := func(render *string, acted, after string) outcome {
		return outcome{nav: navigation{Swap: "region", Render: render}, before: before, acted: acted,
			after: &snap{Raw: after, Markup: text(after), Title: "Page", Path: "/p"}}
	}
	a := run(&serverRender, "click button", `<p>2</p>`)
	if got := compare(a, run(&browserRender, "click button", `<p>2</p>`), false).defects(); len(got) != 0 {
		t.Errorf("equal runs: %q", got)
	}
	got := compare(a, run(&browserRender, "click button", `<p>3</p>`), false).defects()
	if len(got) != 1 || !strings.HasPrefix(got[0], "after interaction: at byte 3:") {
		t.Errorf("after the interaction only: %q", got)
	}
	got = compare(a, run(&browserRender, "", `<p>2</p>`), false).defects()
	if len(got) != 1 || got[0] != `after interaction: the interaction differs: server "click button", browser ""` {
		t.Errorf("the interaction: %q", got)
	}
	got = compare(a, run(&serverRender, "click button", `<p>2</p>`), false).defects()
	if len(got) != 1 || !strings.HasPrefix(got[0], "render: the browser run was rendered by server") {
		t.Errorf("a browser run the server rendered: %q", got)
	}
}

// What is set aside by design stays aside, and only that: a render token
// and a shard token, a block's payload, an island's start comment and a
// field marker's capture are equal; next to each, a near case that must
// still differ does. A 26-character word of A-Z and 2-7 is a token only
// where tokens sit (tokenSlots): in text, in an island's body or in
// another attribute it is compared as written.
func TestDifferSetAside(t *testing.T) {
	const tokenA, tokenB = "ABCDEFGHIJKLMNOPQRSTUVWXYZ", "234567ABCDEFGHIJKLMNOPQRST"
	for _, c := range []struct {
		name                        string
		server, browser             string // the raw markup of each run
		serverMarkup, browserMarkup string // "" for <p>x</p>
		differs                     bool
	}{
		{"render token", `<!--ts$ ` + tokenA + ` 1a.0 [[0]]-->x<!--/ts$ ` + tokenA + `-->`, `<!--ts$ ` + tokenB + ` 1a.0 @0-->x<!--/ts$ ` + tokenB + `-->`, "", "", false},
		{"marker reference", `<!--ts$ T 1a.0 [[0]]-->x`, `<!--ts$ T 1a.1 @0-->x`, "", "", true},
		{"shard token", `<!--ts# ` + tokenA + ` kit.s 0.1 [1]-->`, `<!--ts# ` + tokenB + ` kit.s 0.1 @0-->`, "", "", false},
		{"shard name", `<!--ts# T kit.s 0.1 [1]-->`, `<!--ts# T kit.t 0.1 @0-->`, "", "", true},
		{"island fallback", `<!--ts# T kit.s 0.1 [1]--><p>Counting</p><!--/ts#-->`, `<!--ts# T kit.s 0.1 [1]--><p>Loading</p><!--/ts#-->`, "", "", true},
		{"field capture", `<input data-ts-field="T [&quot;f&quot;,&quot;A&quot;,&quot;ts:f:A&quot;]">`, `<input data-ts-field="T [[&quot;f&quot;,{}],&quot;A&quot;,&quot;ts:f:A&quot;]">`, "", "", false},
		{"marker kind", `<p data-ts-1a.1="T e click [[0]]">`, `<p data-ts-1a.1="T e input [[0]]">`, "", "", true},
		{"word in text", `<p>` + tokenA + `</p>`, `<p>` + tokenB + `</p>`, `<p>` + tokenA + `</p>`, `<p>` + tokenB + `</p>`, true},
		{"word in an island's body", `<!--ts# T kit.s 0.1 [1]--><p>` + tokenA + `</p><!--/ts#-->`, `<!--ts# T kit.s 0.1 [1]--><p>` + tokenB + `</p><!--/ts#-->`, "", "", true},
		{"word in text, markup equal", `<p>` + tokenA + `</p>`, `<p>` + tokenB + `</p>`, "", "", true},
		{"word in another attribute", `<p title="` + tokenA + `">`, `<p title="` + tokenB + `">`, "", "", true},
		{"keep token", `<p data-templstack-keep="` + tokenA + ` class">`, `<p data-templstack-keep="` + tokenB + ` class">`, "", "", false},
		{"keep names", `<p data-templstack-keep="` + tokenA + ` class">`, `<p data-templstack-keep="` + tokenB + ` open">`, "", "", true},
		{"block end token", `<!--ts% ` + tokenA + ` 1a.0 [[0]]--><!--/ts% ` + tokenA + ` ["0:1"]-->`, `<!--ts% ` + tokenB + ` 1a.0 @0--><!--/ts% ` + tokenB + ` ["0:1"]-->`, "", "", false},
		{"word in an island's body, markup", `<!--ts# T kit.s 0.1 [1]-->x<!--/ts#-->`, `<!--ts# T kit.s 0.1 [1]-->x<!--/ts#-->`, `<p>` + tokenA + `</p>`, `<p>` + tokenB + `</p>`, true},
	} {
		markup := func(m string) *string { return text(cmp.Or(m, `<p>x</p>`)) }
		got := differs(&snap{Raw: c.server, Markup: markup(c.serverMarkup)}, &snap{Raw: c.browser, Markup: markup(c.browserMarkup)})
		if (got != "") != c.differs {
			t.Errorf("%s: %q, want a difference %t", c.name, got, c.differs)
		}
	}
}

// A page the scout cannot start from, or reach, fails unless the tree's
// list gives it a Skip: then it is skipped with the reason, which the
// report's table prints; a page with a Skip that could be compared fails.
func TestDifferSkipIsListed(t *testing.T) {
	out, passed := runInner(t, "^TestDifferInner$/^skipped$")
	if passed || !strings.Contains(out, "--- FAIL: TestDifferInner/skipped") || !strings.Contains(out, "/b cannot be compared: no start page: no other page") {
		t.Errorf("an unlisted skip: passed %t:\n%s", passed, out)
	}
	out, passed = runInner(t, "^TestDifferInner$/^listedSkip$")
	if !passed || !strings.Contains(out, "--- SKIP: TestDifferInner/listedSkip") || !strings.Contains(out, `Skip "a cause": no start page`) {
		t.Errorf("a listed skip: passed %t:\n%s", passed, out)
	}
	out, passed = runInner(t, "^TestDifferInner$/^staleSkip$")
	if passed || !strings.Contains(out, `/b can be compared now: remove its Skip "a cause"`) {
		t.Errorf("a stale skip: passed %t:\n%s", passed, out)
	}
	for _, c := range []struct {
		r    row
		want string
	}{
		{row{page: "/p", skip: "no start page"}, "NOT COMPARED, no Skip in the list: no start page"},
		{row{page: "/p", skip: "no start page", listed: "a cause"}, "skipped (a cause): no start page"},
	} {
		if got := c.r.line("tree"); !strings.Contains(got, c.want) {
			t.Errorf("report row: %q, want %q", got, c.want)
		}
	}
}

// checkRow fails a difference knownDifferences does not list, naming the
// page and the difference, a listed page that is equal now, naming the
// entry to remove, and a listed page that differs beyond what its entry
// reads.
func TestDifferCheckRowFails(t *testing.T) {
	for name, want := range map[string]string{
		"unlisted":    "/a -> /b differs:\n          markup: markup at byte 3",
		"knownEqual":  `/b is equal now: remove its entry "tree /b" from knownDifferences (internal/differ/known.go)`,
		"knownBeyond": `/a -> /b differs beyond its entry "tree /b" of knownDifferences (a cause), which excuses only what it reads:` + "\n          markup: at byte 12",
	} {
		out, passed := runInner(t, "^TestDifferInner$/^"+name+"$")
		if passed || !strings.Contains(out, "--- FAIL: TestDifferInner/"+name) || !strings.Contains(out, want) {
			t.Errorf("%s: passed %t:\n%s", name, passed, out)
		}
	}
}

// An entry marked sometimes lists a difference driven by time: its page
// passes equal (the report says equal, and keeps the entry's reason) and
// passes when it differs in what the entry reads, and fails when it
// differs elsewhere. An entry without it still fails equal, as above.
func TestDifferTimeDrivenEntry(t *testing.T) {
	for _, name := range []string{"sometimesEqual", "sometimesKnown"} {
		out, passed := runInner(t, "^TestDifferInner$/^"+name+"$")
		if !passed || !strings.Contains(out, "--- PASS: TestDifferInner/"+name) {
			t.Errorf("%s: passed %t:\n%s", name, passed, out)
		}
	}
	out, passed := runInner(t, "^TestDifferInner$/^sometimesBeyond$")
	if passed || !strings.Contains(out, `differs beyond its entry "tree /b" of knownDifferences (a cause)`) {
		t.Errorf("sometimesBeyond: passed %t:\n%s", passed, out)
	}
	out, passed = runInner(t, "^TestDifferInner$/^knownEqual$")
	if passed || !strings.Contains(out, `remove its entry "tree /b" from knownDifferences`) {
		t.Errorf("a strict entry, equal: passed %t:\n%s", passed, out)
	}
	r := row{page: "/b", target: "/b", start: "/a", linked: true, known: "a cause", sometimes: true}
	if got := r.line("tree"); !strings.HasSuffix(got, "\tequal (time-driven known entry)") {
		t.Errorf("report row of an equal time-driven entry: %q", got)
	}
	r.sometimes = false
	if got := r.line("tree"); !strings.HasSuffix(got, "\tEQUAL: remove its known entry") {
		t.Errorf("report row of an equal strict entry: %q", got)
	}
}

// scoutTree fails the test for a page whose view pages.js names and the
// tree's list lacks: the drift tree's /stamp, left out of the list.
func TestDifferScoutUnlisted(t *testing.T) {
	out, passed := runInner(t, "^TestDifferInnerScout$")
	want := "pages.js names the view of /stamp, which the tree's list in differ_e2e_test.go lacks: add it"
	if passed || !strings.Contains(out, want) {
		t.Errorf("passed %t:\n%s", passed, out)
	}
}

// TestDifferInner holds the cases the tests above expect to fail; it runs
// only in their child.
func TestDifferInner(t *testing.T) {
	if os.Getenv(innerEnv) == "" {
		t.Skip("runs in a child of TestDifferCheckRowFails, TestDifferTimeDrivenEntry and TestDifferSkipIsListed")
	}
	equal := func() row {
		r := row{page: "/b", start: "/a", target: "/b", key: "tree /b"}
		r.a.nav.Render, r.b.nav.Render = new("server"), new("browser")
		return r
	}
	t.Run("skipped", func(t *testing.T) {
		checkRow(t, row{page: "/b", skip: "no start page: no other page of the tree has the frame of /b"})
	})
	t.Run("listedSkip", func(t *testing.T) {
		checkRow(t, row{page: "/b", skip: "no start page: no other page of the tree has the frame of /b", listed: "a cause"})
	})
	t.Run("staleSkip", func(t *testing.T) {
		r := equal()
		r.listed = "a cause"
		checkRow(t, r)
	})
	t.Run("unlisted", func(t *testing.T) {
		r := equal()
		r.cmp.markup = "markup at byte 3"
		checkRow(t, r)
	})
	t.Run("knownEqual", func(t *testing.T) {
		r := equal()
		r.known = "a cause"
		checkRow(t, r)
	})
	t.Run("sometimesEqual", func(t *testing.T) {
		r := equal()
		r.known, r.sometimes = "a cause", true
		checkRow(t, r)
	})
	t.Run("sometimesKnown", func(t *testing.T) {
		r := equal()
		r.known, r.sometimes = "a cause", true
		r.cmp.markup = "at byte 3"
		checkRow(t, r)
	})
	t.Run("sometimesBeyond", func(t *testing.T) {
		r := equal()
		r.known, r.sometimes = "a cause", true
		r.cmp.markup = "at byte 3"
		r.beyond = []string{"markup: at byte 12"}
		checkRow(t, r)
	})
	t.Run("knownBeyond", func(t *testing.T) {
		r := equal()
		r.known = "a cause"
		r.cmp.markup = "at byte 3"
		r.beyond = []string{"markup: at byte 12"}
		checkRow(t, r)
	})
}

// TestDifferInnerScout scouts the drift tree with /stamp left out of its
// list; in the child startServer starts, it serves the tree.
func TestDifferInnerScout(t *testing.T) {
	tree := Tree{Name: "drift", Handler: drift.Handler, Pages: []Page{{Pattern: "/{$}"}}}
	if mode := os.Getenv(serveEnv); mode != "" {
		serve(t, tree, mode)
		return
	}
	if os.Getenv(innerEnv) == "" {
		t.Skip("runs in a child of TestDifferScoutUnlisted")
	}
	scoutTree(t, tree)
}
