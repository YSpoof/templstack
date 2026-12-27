package render

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"encoding/json/jsontext"
)

// fakeResource stands for a resource value of package ui, with the words
// of its options.
type fakeResource struct {
	name  string
	words []string
}

// withFakeResources makes ResourceOf recognize fakeResource for the rest of
// the test.
func withFakeResources(t *testing.T) {
	t.Helper()
	withTokens(t, false)
	old := ResourceOf
	ResourceOf = func(c any) (string, []string, bool) {
		q, ok := c.(fakeResource)
		return q.name, q.words, ok
	}
	t.Cleanup(func() { ResourceOf = old })
}

type resourcePoint struct {
	X int
	Y string
}

func TestEncodeArgs(t *testing.T) {
	got, err := EncodeArgs([]any{-1, "a<-->", 1.5, true, resourcePoint{2, "&"}, []int{}})
	if want := `["-1","a<-->","1.5",true,{"X":"2","Y":"&"},[]]`; err != nil || string(got) != want {
		t.Errorf("EncodeArgs: %s %v, want %s", got, err, want)
	}
	if got, err := EncodeArgs(nil); err != nil || string(got) != "[]" {
		t.Errorf("no arguments: %s %v", got, err)
	}
	// Text that is not UTF-8 is no argument: the endpoint refuses it too.
	for _, bad := range [][]any{{"\xff"}, {[]string{"a", "b\xc3"}}, {resourcePoint{1, "\xff"}}} {
		if _, err := EncodeArgs(bad); !errors.Is(err, ErrNotUTF8) {
			t.Errorf("%q: %v, want ErrNotUTF8", bad, err)
		}
	}
	for _, bad := range [][]any{{nil}, {int8(1)}, {map[string]int{}}} {
		if _, err := EncodeArgs(bad); err == nil {
			t.Errorf("%#v: no error", bad)
		}
	}
}

// The memo keeps the first read of a name and arguments, in order.
func TestResourceMemo(t *testing.T) {
	rc := &Context{}
	one, two := jsontext.Value(`["1"]`), jsontext.Value(`["2"]`)
	rc.KeepResource(ResourceRead{Name: "a", Args: one, Value: "first"})
	rc.KeepResource(ResourceRead{Name: "a", Args: one, Value: "second"})
	rc.KeepResource(ResourceRead{Name: "a", Args: two, Stop: "stopped"})
	rc.KeepResource(ResourceRead{Name: "b", Args: one, Value: 3})
	if read, ok := rc.LookupResource("a", one); !ok || read.Value != "first" {
		t.Errorf("a [1]: %+v %v", read, ok)
	}
	if read, ok := rc.LookupResource("a", two); !ok || read.Stop != "stopped" {
		t.Errorf("a [2]: %+v %v", read, ok)
	}
	if _, ok := rc.LookupResource("b", two); ok {
		t.Error("b [2] was never read")
	}
}

// readRows records two reads of posts.list and one of other.
func readRows(rc *Context) {
	rc.KeepResource(ResourceRead{Name: "posts.list", Args: jsontext.Value(`["2"]`), Value: []resourcePoint{{1, "<!-- -->"}}})
	rc.KeepResource(ResourceRead{Name: "other", Args: jsontext.Value(`[]`), Value: 5})
	rc.KeepResource(ResourceRead{Name: "posts.list", Args: jsontext.Value(`["3"]`), Value: []resourcePoint{}})
	rc.KeepResource(ResourceRead{Name: "posts.list", Args: jsontext.Value(`["4"]`), Stop: "stopped"})
}

// consumeRows marks the reads of posts.list for 2, 3 and 4 as made by a
// browser consumer.
func consumeRows(rc *Context) {
	for _, args := range []string{`["2"]`, `["3"]`, `["4"]`} {
		rc.ConsumeResource("posts.list", jsontext.Value(args))
	}
}

// Scenarios "A reactive read", "A server-only read" and "Other arguments
// of a captured resource": the table carries the reads a consumer made, in
// order, escaped, once each; a capture of the resource in a payload alone,
// a read no consumer made and a stopped read are never carried.
func TestTableResources(t *testing.T) {
	withFakeResources(t)
	rc := &Context{}
	rc.KeepTable()
	readRows(rc)
	payload, err := rc.Payload([]any{fakeResource{name: "posts.list"}})
	if err != nil || payload != `["posts.list"]` {
		t.Fatalf("payload %s %v", payload, err)
	}
	if rc.SignalTable() != "" {
		t.Errorf("a capture without a consumer read: %s", rc.SignalTable())
	}
	consumeRows(rc)
	consumeRows(rc) // a second consumer read of the same sets
	want := `<!--ts= {` + CommentEscaper.Replace(`"r":[["posts.list",["2"],"[{X:i,Y:t}]",[{"X":"1","Y":"<!-- -->"}]],["posts.list",["3"],"[{X:i,Y:t}]",[]]]`) + `}-->`
	if got := rc.SignalTable(); got != want {
		t.Errorf("table\n got %s\nwant %s", got, want)
	}
	// Written once, the same each time; the shown table holds it too.
	if rc.SignalTable() != want || rc.ShownTable() != want {
		t.Errorf("again %s, shown %s", rc.SignalTable(), rc.ShownTable())
	}
	if strings.Count(want, "--") != 2 || strings.Count(want, "<") != 1 {
		t.Errorf("not escaped: %s", want)
	}
	if typ, value, ok := TableResult(want, "", "posts.list", jsontext.Value(`["2"]`)); !ok || typ != "[{X:i,Y:t}]" || !strings.HasPrefix(string(value), `[{"X":"1"`) {
		t.Errorf("TableResult: %q %s %v", typ, value, ok)
	}
	for _, args := range []string{`["4"]`, `["5"]`} {
		if _, _, ok := TableResult(want, "", "posts.list", jsontext.Value(args)); ok {
			t.Errorf("TableResult %s: carried", args)
		}
	}
	if _, _, ok := TableResult(want, "", "other", jsontext.Value(`[]`)); ok {
		t.Error("TableResult other: carried")
	}
}

// A read kept with its result already written (Typed, as TypedResult
// writes it) is carried as those bytes, the same entry as its value's.
func TestTableResourceTyped(t *testing.T) {
	value := []resourcePoint{{1, "a"}}
	entryOf := func(read ResourceRead) string {
		entry, err := resourceEntry(read)
		if err != nil {
			t.Fatal(err)
		}
		return string(entry)
	}
	typed, _ := TypedResult(reflect.ValueOf(value))
	read := ResourceRead{Name: "posts.list", Args: jsontext.Value(`["2"]`), Value: value}
	want := entryOf(read)
	read.Typed = append(jsontext.Value{}, typed...)
	if got := entryOf(read); got != want || got != `["posts.list",["2"],"[{X:i,Y:t}]",[{"X":"1","Y":"a"}]]` {
		t.Errorf("entry %s, want %s", got, want)
	}
	read.Value = []resourcePoint{{2, "b"}} // the bytes win
	if got := entryOf(read); got != want {
		t.Errorf("entry %s, want %s", got, want)
	}
}

// Members come in the order s, f, r, each after a comma.
func TestTableResourcesAfterForms(t *testing.T) {
	withFakeResources(t)
	rc := &Context{}
	rc.KeepTable()
	rc.KeepResource(ResourceRead{Name: "q", Args: jsontext.Value(`[]`), Value: true})
	rc.ConsumeResource("q", jsontext.Value(`[]`))
	if _, err := rc.Payload([]any{FormCapture{Name: "f"}}); err != nil {
		t.Fatal(err)
	}
	if got, want := rc.SignalTable(), `<!--ts= {"f":[["f",{}]],"r":[["q",[],"b",true]]}-->`; got != want {
		t.Errorf("table %s, want %s", got, want)
	}
}

// The payload entry of a resource: its name, with its words; one never
// created, a zero handle, is null. A consumer read in a paused table (a discarded
// fallback) or in a render without a table carries nothing.
func TestResourcePayload(t *testing.T) {
	withFakeResources(t)
	if got, err := Payload([]any{fakeResource{name: "shop.quote", words: []string{"debounce=300"}}}); err != nil || got != `[["shop.quote","debounce=300"]]` {
		t.Errorf("payload %s %v", got, err)
	}
	if got, err := Payload([]any{fakeResource{}}); err != nil || got != "[null]" {
		t.Errorf("never created: %s %v", got, err)
	}
	rc := &Context{}
	rc.KeepTable()
	readRows(rc)
	resume := rc.PauseTable()
	consumeRows(rc)
	resume()
	if rc.SignalTable() != "" {
		t.Errorf("a paused consumer read was recorded: %s", rc.SignalTable())
	}
	inline := &Context{}
	readRows(inline)
	consumeRows(inline)
	if inline.SignalTable() != "" {
		t.Errorf("no table: %s", inline.SignalTable())
	}
}

// A context marked by WithConsumer says so, and one derived from it too.
func TestConsumerContext(t *testing.T) {
	ctx := context.Background()
	if Consumer(ctx) || !Consumer(WithConsumer(ctx)) || !Consumer(context.WithValue(WithConsumer(ctx), struct{}{}, 1)) {
		t.Error("Consumer")
	}
}

// The reader of tables takes the member r and refuses a malformed entry
// or one given twice, as it refuses any malformed table.
func TestParseTableResources(t *testing.T) {
	good := `{"s":[[0,"i","1"]],"r":[["a",[],"t","x"],["a",["1"],"i","2"]]}`
	tbl, ok := parseTable(good)
	if !ok || len(tbl.resources) != 2 || len(tbl.signals) != 1 {
		t.Fatalf("good: %+v %v", tbl, ok)
	}
	for _, bad := range []string{
		`{"r":{}}`,
		`{"r":[["",[],"t","x"]]}`,
		`{"r":[["a",{},"t","x"]]}`,
		`{"r":[["a",[],1,"x"]]}`,
		`{"r":[["a",[],"t"]]}`,
		`{"r":[["a",[],"t","x"],["a",[],"t","y"]]}`,
		`{"r":["a"]}`,
	} {
		if _, ok := parseTable(bad); ok {
			t.Errorf("%s: accepted", bad)
		}
	}
}
