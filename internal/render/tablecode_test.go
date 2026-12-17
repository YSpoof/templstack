package render

import (
	"cmp"
	"os"
	"regexp"
	"testing"
)

// The code modules a render used (guard-translated-code): member m of its
// table, sorted, each once, also in a table that holds nothing else, and in
// ShownTable; a paused render and one without a table record none.
func TestTableCode(t *testing.T) {
	rc := tableRender(t)
	if got := rc.SignalTable(); got != "" {
		t.Fatalf("empty table: %q", got)
	}
	rc.UseCode("code-bbbbbbbbbbbbbbbbbbbbbbbb.js")
	rc.UseCode("code-aaaaaaaaaaaaaaaaaaaaaaaa.js")
	rc.UseCode("code-bbbbbbbbbbbbbbbbbbbbbbbb.js")
	resume := rc.PauseTable()
	rc.UseCode("code-cccccccccccccccccccccccc.js")
	resume()
	want := `<!--ts= {"m":["code\u002daaaaaaaaaaaaaaaaaaaaaaaa.js","code\u002dbbbbbbbbbbbbbbbbbbbbbbbb.js"]}-->`
	if got := rc.SignalTable(); got != want {
		t.Errorf("table %q, want %q", got, want)
	}
	if got := rc.ShownTable(); got != want {
		t.Errorf("shown table %q, want %q", got, want)
	}
	if got := rc.Code(); len(got) != 2 {
		t.Errorf("Code %v", got)
	}

	withFakes(t, map[int]any{0: "x"})
	rc = tableRender(t)
	payloadOf(t, rc, &fakeSignal{id: ID{Key: 0}})
	rc.UseCode("code-aaaaaaaaaaaaaaaaaaaaaaaa.js")
	if got, want := rc.SignalTable(), `<!--ts= {"s":[[0,"t","x"]],"m":["code\u002daaaaaaaaaaaaaaaaaaaaaaaa.js"]}-->`; got != want {
		t.Errorf("table %q, want %q", got, want)
	}

	(&Context{}).UseCode("code-aaaaaaaaaaaaaaaaaaaaaaaa.js") // no table: nothing, no panic
}

// The Go test reader reads a table with every member the writer writes:
// signals, forms and code modules; and it knows every member name that
// table.go writes, so a member added to the writer alone fails here.
func TestTableEveryMemberRead(t *testing.T) {
	withFakes(t, map[int]any{0: "x"})
	rc := tableRender(t)
	payloadOf(t, rc, &fakeSignal{id: ID{Key: 0}}, FormCapture{Name: "f"})
	rc.UseCode("code-aaaaaaaaaaaaaaaaaaaaaaaa.js")
	table := rc.SignalTable()
	if want := `<!--ts= {"s":[[0,"t","x"]],"f":[["f",{}]],"m":["code` + `\u002d` + `aaaaaaaaaaaaaaaaaaaaaaaa.js"]}-->`; table != want {
		t.Errorf("table %q, want %q", table, want)
	}
	if got := string(TableEntries(table, "")["0"]); got != `[0,"t","x"]` {
		t.Errorf("read back %q", got)
	}

	source, err := os.ReadFile("table.go")
	if err != nil {
		t.Fatal(err)
	}
	written := regexp.MustCompile(`writeMember\(&b, &sep, "(\w+)"`).FindAllStringSubmatch(string(source), -1)
	if len(written) < 4 {
		t.Fatalf("found %d members written in table.go", len(written))
	}
	// The smallest member of each name the writer writes.
	smallest := map[string]string{"v": `["view-000000000000000000000000.js",[],[]]`}
	for _, m := range written {
		if _, ok := parseTable(`{"` + m[1] + `":` + cmp.Or(smallest[m[1]], "[]") + `}`); !ok {
			t.Errorf("table.go writes member %q, which the reader (tableread.go) refuses", m[1])
		}
	}
}
