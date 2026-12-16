package render

import "testing"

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
