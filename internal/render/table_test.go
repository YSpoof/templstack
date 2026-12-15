package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"strings"
	"testing"
)

// fakeSignal is a signal for the payload writer's hooks: values holds the
// value of each by name, so a test changes one between two markers.
type fakeSignal struct {
	id      ID
	binding []any
}

// fakeDerived is a derived value of expression ref reading captures.
type fakeDerived struct {
	id       ID
	ref      string
	captures []any
}

// withFakes makes the writer's hooks read fakeSignal and fakeDerived, with
// values by identity key.
func withFakes(t *testing.T, values map[int]any) {
	t.Helper()
	oldSignal, oldBinding, oldDerived := SignalOf, BindingOf, DerivedOf
	t.Cleanup(func() { SignalOf, BindingOf, DerivedOf = oldSignal, oldBinding, oldDerived })
	SignalOf = func(c any) (ID, any, bool) {
		s, ok := c.(*fakeSignal)
		if !ok {
			return ID{}, nil, false
		}
		return s.id, values[s.id.Key], true
	}
	BindingOf = func(c any) []any {
		if s, ok := c.(*fakeSignal); ok {
			return s.binding
		}
		return nil
	}
	DerivedOf = func(c any) (ID, any, string, []any, bool) {
		d, ok := c.(*fakeDerived)
		if !ok {
			return ID{}, nil, "", nil, false
		}
		return d.id, values[d.id.Key], d.ref, d.captures, true
	}
}

// tableRender returns a render context that keeps a table, with tokens off.
func tableRender(t *testing.T) *Context {
	t.Helper()
	old := MarkerTokens
	MarkerTokens = false
	t.Cleanup(func() { MarkerTokens = old })
	rc := &Context{}
	rc.KeepTable()
	return rc
}

func payloadOf(t *testing.T, rc *Context, captures ...any) string {
	t.Helper()
	p, err := rc.Payload(captures)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// Scenario "Set between two markers": the entry holds the value of the
// first capture, also after a change in place of a slice.
func TestTableFirstWrittenValue(t *testing.T) {
	values := map[int]any{0: 1, 1: []int{1, 2}}
	withFakes(t, values)
	rc := tableRender(t)
	n, list := &fakeSignal{id: ID{Key: 0, N: 0}}, &fakeSignal{id: ID{Key: 1, N: 1}}
	if got := payloadOf(t, rc, n, list); got != `[[0],[1]]` {
		t.Errorf("first payload %s", got)
	}
	values[0] = 2
	values[1].([]int)[0] = 9 // a change in place
	values[1] = append(values[1].([]int), 3)
	if got := payloadOf(t, rc, list, n); got != `[[1],[0]]` {
		t.Errorf("second payload %s", got)
	}
	if got, want := rc.SignalTable(), `<!--ts= {"s":[[0,"i","1"],[1,"[i]",["1","2"]]]}-->`; got != want {
		t.Errorf("table %s, want %s", got, want)
	}
}

// A derived chain is written once, its slot before what it captures; a
// derived value without a reference is a signal entry; forms by name, in
// order of first capture, with their errors at that capture.
func TestTableEntries(t *testing.T) {
	values := map[int]any{0: 2, 1: 4, 2: 8, 3: 5}
	withFakes(t, values)
	rc := tableRender(t)
	a := &fakeSignal{id: ID{Key: 0, N: 0}, binding: []any{"q", "n", "0"}}
	b := &fakeDerived{id: ID{Key: 1, N: 1}, ref: "ab.1", captures: []any{a, "3"}}
	c := &fakeDerived{id: ID{Key: 2, Instance: "1", N: 0}, ref: "ab.2", captures: []any{b, a}}
	plain := &fakeDerived{id: ID{Key: 3, N: 3}}
	errs := map[string]string{"Name": "is required"}
	f := FormCapture{Name: "shop.order", Errors: errs}
	if got := payloadOf(t, rc, c, b, f, plain); got != `[["1:0"],[1],"shop.order",[3]]` {
		t.Errorf("payload %s", got)
	}
	errs["Name"] = "changed after the first capture"
	if got := payloadOf(t, rc, FormCapture{Name: "shop.order", Errors: errs}, FormCapture{Name: "other"}, c); got != `["shop.order","other",["1:0"]]` {
		t.Errorf("second payload %s", got)
	}
	want := `<!--ts= {"s":[["1:0","=","ab.2",[[1],[0]]],[1,"=","ab.1",[[0],"3"]],[0,"i","2",["q","n","0"]],[3,"i","5"]],` +
		`"f":[["shop.order",{"Name":"is required"}],["other",{}]]}-->`
	if got := rc.SignalTable(); got != want {
		t.Errorf("table\n%s\nwant\n%s", got, want)
	}
	// The same render again writes the same bytes.
	again := tableRender(t)
	errs["Name"] = "is required"
	payloadOf(t, again, c, b, FormCapture{Name: "shop.order", Errors: errs}, plain)
	payloadOf(t, again, FormCapture{Name: "other"})
	if got := again.SignalTable(); got != want {
		t.Errorf("a second render: %s", got)
	}
}

// Without a table the writer's bytes are today's; a paused table records
// nothing and writes inline; with the token the comment carries it.
func TestTableInlineAndPaused(t *testing.T) {
	values := map[int]any{0: 3, 1: 4}
	withFakes(t, values)
	n := &fakeSignal{id: ID{Key: 0, N: 0}}
	d := &fakeDerived{id: ID{Key: 1, N: 1}, ref: "ab.1", captures: []any{n}}
	inline := &Context{}
	if got := payloadOf(t, inline, n, d, d, FormCapture{Name: "f"}); got != `[[0,"i","3"],[1,"=","ab.1",[[0,"i","3"]]],[1,"="],["f",{}]]` {
		t.Errorf("inline payload %s", got)
	}
	if inline.SignalTable() != "" {
		t.Error("a render without a table wrote one")
	}
	rc := tableRender(t)
	resume := rc.PauseTable()
	if got := payloadOf(t, rc, n); got != `[[0,"i","3"]]` {
		t.Errorf("paused payload %s", got)
	}
	resume()
	if rc.SignalTable() != "" {
		t.Errorf("a paused capture was recorded: %s", rc.SignalTable())
	}
	MarkerTokens = true
	payloadOf(t, rc, n)
	if got, want := rc.SignalTable(), `<!--ts= `+rc.Token()+` {"s":[[0,"i","3"]]}-->`; got != want {
		t.Errorf("with tokens %s, want %s", got, want)
	}
}

// signalTableData is browser/testdata/signaltable.json, which the browser's
// reader tests too.
type signalTableData struct {
	Accepted []struct {
		Name  string `json:"name"`
		Data  string `json:"data"`
		Table struct {
			S []jsontext.Value `json:"s"`
		} `json:"table"`
	} `json:"accepted"`
	Refused []struct {
		Name string `json:"name"`
		Data string `json:"data"`
	} `json:"refused"`
	Hostile []struct {
		Value string `json:"value"`
		Data  string `json:"data"`
	} `json:"hostile"`
}

func readSignalTableData(t *testing.T) signalTableData {
	t.Helper()
	raw, err := os.ReadFile("../../browser/testdata/signaltable.json")
	if err != nil {
		t.Fatal(err)
	}
	var data signalTableData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return data
}

// Scenario "Hostile signal value": the table of a signal holding each
// hostile string is the shared table's, which holds no "-->", "<" or ">",
// and reads back the string.
func TestTableHostileStrings(t *testing.T) {
	values := map[int]any{}
	withFakes(t, values)
	for _, c := range readSignalTableData(t).Hostile {
		values[0] = c.Value
		rc := tableRender(t)
		payloadOf(t, rc, &fakeSignal{id: ID{Key: 0, N: 0}})
		got := rc.SignalTable()
		if want := "<!--ts= " + c.Data + "-->"; got != want {
			t.Errorf("%q: table\n%s\nwant\n%s", c.Value, got, want)
		}
		inner := strings.TrimSuffix(strings.TrimPrefix(got, "<!--"), "-->")
		if strings.ContainsAny(inner, "<>") || strings.Contains(inner, "--") || strings.HasSuffix(inner, "-") {
			t.Errorf("%q: the comment can end early: %s", c.Value, got)
		}
		entries := TableEntries(got, "")
		var entry []any
		if err := json.Unmarshal(entries["0"], &entry); err != nil || len(entry) != 3 || entry[2] != c.Value {
			t.Errorf("%q: read back %q (%v)", c.Value, entry, err)
		}
	}
}

// The Go reader reads every accepted table of the shared data.
func TestTableEntriesShared(t *testing.T) {
	data := readSignalTableData(t)
	for _, c := range data.Accepted {
		entries := TableEntries("<p>x</p><!--ts= TOKEN "+c.Data+"-->", "TOKEN")
		if entries == nil || len(entries) != len(c.Table.S) {
			t.Errorf("%s: %d entries, want %d", c.Name, len(entries), len(c.Table.S))
		}
		for _, e := range c.Table.S {
			var m []jsontext.Value
			_ = json.Unmarshal(e, &m)
			key, _ := IdentityKey(m[0])
			want := e.Clone()
			_ = want.Compact()
			if got := entries[key]; string(got) != string(want) {
				t.Errorf("%s: entry %s is %s, want %s", c.Name, key, got, want)
			}
		}
	}
	// Every table the browser refuses whole gives nothing, as none.
	for _, c := range data.Refused {
		if entries := TableEntries("<p>x</p><!--ts= TOKEN "+c.Data+"-->", "TOKEN"); entries != nil {
			t.Errorf("refused %s: read %v", c.Name, entries)
		}
	}
	// The last comment with the token counts, also one that is refused.
	if TableEntries(`<!--ts= TOKEN {"s":[[0,"i","1"]]}--><!--ts= TOKEN [1]-->`, "TOKEN") != nil {
		t.Error("a refused last table: an earlier one was read")
	}
	// A comment in raw text of the browser's set is text, not a table.
	if got := string(TableEntries(`<!--ts= TOKEN {"s":[[0,"i","1"]]}--><noscript><!--ts= TOKEN {"s":[[0,"i","2"]]}--></noscript>`, "TOKEN")["0"]); got != `[0,"i","1"]` {
		t.Errorf("a table in noscript was read: %s", got)
	}
	if TableEntries(`<!--ts= OTHER {"s":[[0,"i","1"]]}-->`, "TOKEN") != nil {
		t.Error("a table of another token was read")
	}
	two := `<!--ts= TOKEN {"s":[[0,"i","1"]]}--><!--ts= TOKEN {"s":[[0,"i","2"]]}-->`
	if got := string(TableEntries(two, "TOKEN")["0"]); got != `[0,"i","2"]` {
		t.Errorf("of two tables the last counts: %s", got)
	}
}

// A derived value whose payload fails leaves no empty slot in the table, and
// a later capture records it: a component that swallows the error renders a
// table the browser reads.
func TestTableDerivedPayloadFails(t *testing.T) {
	values := map[int]any{0: 2, 1: 4}
	withFakes(t, values)
	rc := tableRender(t)
	a := &fakeSignal{id: ID{Key: 0, N: 0}}
	broken := &fakeDerived{id: ID{Key: 1, N: 1}, ref: "ab.1", captures: []any{a, nil}}
	if _, err := rc.Payload([]any{broken}); err == nil {
		t.Fatal("a nil capture was written")
	}
	broken.captures = []any{a}
	if got := payloadOf(t, rc, broken); got != `[[1]]` {
		t.Errorf("payload %s", got)
	}
	if got, want := rc.SignalTable(), `<!--ts= {"s":[[0,"i","2"],[1,"=","ab.1",[[0]]]]}-->`; got != want {
		t.Errorf("table %s, want %s", got, want)
	}
}

// Requirement "Uncaptured shard state in the table": a signal held in a
// shard scope that no marker captures follows the captured entries, with
// the value it has at the table's end; one a marker captures keeps its
// place and its first value; a page signal, a signal held while the table
// is paused, and one whose value the codec cannot carry get no entry.
func TestTableHeldState(t *testing.T) {
	values := map[int]any{0: 1, 1: 2, 2: 3, 3: 4, 4: nil, 5: 6}
	withFakes(t, values)
	rc := tableRender(t)
	page := &fakeSignal{id: ID{Key: 0, N: 0}}
	first := &fakeSignal{id: ID{Key: 1, Instance: "1", N: 0}}
	shown := &fakeSignal{id: ID{Key: 2, Instance: "1", N: 1}}
	nested := &fakeSignal{id: ID{Key: 3, Instance: "1.1", N: 0}}
	broken := &fakeSignal{id: ID{Key: 4, Instance: "1", N: 2}}
	discarded := &fakeSignal{id: ID{Key: 5, Instance: "1", N: 3}}
	for _, s := range []*fakeSignal{page, first, shown, nested, broken} {
		rc.HoldState(s.id, s)
	}
	resume := rc.PauseTable()
	rc.HoldState(discarded.id, discarded)
	resume()
	if got := payloadOf(t, rc, shown); got != `[["1:1"]]` {
		t.Errorf("payload %s", got)
	}
	values[1], values[2] = 5, 9 // set later in the render
	want := `<!--ts= {"s":[["1:1","i","3"],["1:0","i","5"],["1.1:0","i","4"]]}-->`
	if got := rc.SignalTable(); got != want {
		t.Errorf("table\n%s\nwant\n%s", got, want)
	}
	if got := rc.SignalTable(); got != want {
		t.Errorf("read twice: %s", got)
	}
	if got, shown := rc.ShownTable(), `<!--ts= {"s":[["1:1","i","3"]]}-->`; got != shown {
		t.Errorf("shown table %s, want %s", got, shown)
	}
	inline := &Context{}
	inline.HoldState(first.id, first)
	if inline.SignalTable() != "" {
		t.Error("a render without a table wrote one")
	}
	only := tableRender(t)
	only.HoldState(first.id, first)
	if got := only.SignalTable(); got != `<!--ts= {"s":[["1:0","i","5"]]}-->` || only.ShownTable() != "" {
		t.Errorf("a table of held state only: %s, shown %q", got, only.ShownTable())
	}
}
