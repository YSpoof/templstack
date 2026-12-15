package ref_test

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/render"
	"github.com/yspoof/templstack/rx"
	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui"
)

// intRow and strRow are the two row types of browser/testdata/keyedbind.json,
// whose descriptors are [{Key:i,Note:t,Cost:t,Qty:i,Price:f,Done:b}] and
// the same with Key:t.
type intRow struct {
	Key        int
	Note, Cost string
	Qty        int
	Price      float64
	Done       bool
}

type strRow struct {
	Key        string
	Note, Cost string
	Qty        int
	Price      float64
	Done       bool
}

// keyedCase is a row of browser/testdata/keyedbind.json, which the browser's
// tests read too (browser/test/runtime.keyedmodel.test.mjs). A refused case
// is a marker only the browser sees.
type keyedCase struct {
	Name    string         `json:"name"`
	KeyType string         `json:"keyType"`
	Rows    jsontext.Value `json:"rows"`
	Key     string         `json:"key"`
	Field   string         `json:"field"`
	Element string         `json:"element"`
	Value   string         `json:"value"`
	Checked *bool          `json:"checked"`
	Refused bool           `json:"refused"`
}

func keyedCases(t *testing.T) []keyedCase {
	t.Helper()
	data, err := os.ReadFile("../../browser/testdata/keyedbind.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Cases []keyedCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	return table.Cases
}

// bindAtOf returns BindAtRef of the case, over its rows and the key as the
// case's key type reads it.
func bindAtOf(t *testing.T, ctx context.Context, c keyedCase, content bool) templ.Attributer {
	t.Helper()
	if c.KeyType == "t" {
		rows := decodeRows[strRow](t, c)
		if content {
			return ref.BindAtContentRef(ctx, rx.State(ctx, rows), c.Key, c.Field)
		}
		return ref.BindAtRef(ctx, rx.State(ctx, rows), c.Key, c.Field)
	}
	rows := decodeRows[intRow](t, c)
	key, err := strconv.Atoi(c.Key)
	if err != nil {
		t.Fatal(err)
	}
	if content {
		return ref.BindAtContentRef(ctx, rx.State(ctx, rows), key, c.Field)
	}
	return ref.BindAtRef(ctx, rx.State(ctx, rows), key, c.Field)
}

func decodeRows[R any](t *testing.T, c keyedCase) []R {
	t.Helper()
	v, err := render.DecodeValue(c.Rows, reflect.TypeFor[[]R]())
	if err != nil {
		t.Fatalf("%s: %v", c.Name, err)
	}
	return v.Interface().([]R)
}

// Requirements "Server rendering of a keyed binding" and "A missing key": the
// field's state comes from the row, the zero value for a key no row has.
func TestBindAtRendersTheRow(t *testing.T) {
	for _, c := range keyedCases(t) {
		if c.Refused {
			continue
		}
		ctx := ui.NewContext(context.Background())
		items := bindAtOf(t, ctx, c, false).Items()
		if len(items) != 2 || items[1].Key != "data-ts-model" {
			t.Errorf("%s: %v", c.Name, items)
			continue
		}
		if c.Checked != nil {
			if items[0].Key != "checked" || items[0].Value != *c.Checked {
				t.Errorf("%s: %v, want checked %v", c.Name, items[0], *c.Checked)
			}
			continue
		}
		if items[0].Key != "value" || items[0].Value != c.Value {
			t.Errorf("%s: %v, want value %q", c.Name, items[0], c.Value)
		}
	}
}

// BindAtContentRef writes the marker alone, with the same panics.
func TestBindAtContentRef(t *testing.T) {
	for _, c := range keyedCases(t) {
		if c.Refused {
			continue
		}
		ctx := ui.NewContext(context.Background())
		if items := bindAtOf(t, ctx, c, true).Items(); len(items) != 1 || items[0].Key != "data-ts-model" {
			t.Errorf("%s: %v", c.Name, items)
		}
	}
}

// Requirement "The marker of a keyed binding": the signal's entry, the key,
// the field and the options, no index.
func TestBindAtMarker(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	rows := rx.State(ctx, []intRow{{Key: 3, Price: 2.5}, {Key: 7}})
	strs := rx.State(ctx, []strRow{{Key: `a"b`}})
	for _, c := range []struct {
		a    templ.Attributer
		want string
	}{
		{ref.BindAtRef(ctx, rows, 3, "Price"), `[[0,"[{Key:i,Note:t,Cost:t,Qty:i,Price:f,Done:b}]",[{"Key":"3","Note":"","Cost":"","Qty":"0","Price":"2.5","Done":false},{"Key":"7","Note":"","Cost":"","Qty":"0","Price":"0","Done":false}]],"3","Price"]`},
		{ref.BindAtRef(ctx, rows, 3, "Price", rx.Lazy), `[[0,"[{Key:i,Note:t,Cost:t,Qty:i,Price:f,Done:b}]",[{"Key":"3","Note":"","Cost":"","Qty":"0","Price":"2.5","Done":false},{"Key":"7","Note":"","Cost":"","Qty":"0","Price":"0","Done":false}]],"3","Price"] lazy`},
		{ref.BindAtContentRef(ctx, rows, 99, "Note", rx.Debounce(300*time.Millisecond)), `[[0,"[{Key:i,Note:t,Cost:t,Qty:i,Price:f,Done:b}]",[{"Key":"3","Note":"","Cost":"","Qty":"0","Price":"2.5","Done":false},{"Key":"7","Note":"","Cost":"","Qty":"0","Price":"0","Done":false}]],"99","Note"] debounce:300`},
		{ref.BindAtRef(ctx, strs, `a"b`, "Note"), `[[1,"[{Key:t,Note:t,Cost:t,Qty:i,Price:f,Done:b}]",[{"Key":"a\"b","Note":"","Cost":"","Qty":"0","Price":"0","Done":false}]],"a\"b","Note"]`},
	} {
		items := c.a.Items()
		last := items[len(items)-1]
		if last.Key != "data-ts-model" || last.Value != render.Marker(ctx, c.want) {
			t.Errorf("got %v\nwant %q", last, c.want)
		}
	}
}

type named string
type namedKeyRow struct {
	Key  named
	Note string
}

type keyless struct{ Note string }
type floatKey struct {
	Key  float64
	Note string
}
type wrongKey struct {
	Key  string
	Note string
}
type Label string
type exportedEmbedded struct {
	Key int
	Label
}
type oddFields struct {
	Key  int
	Tags []string
	Pair struct{ A string }
	Big  int64
	Note string
	Open bool
}

// A named key type is a key; the panics name BindAt and the cause.
func TestBindAtPanics(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	good := rx.State(ctx, []intRow{{Key: 1}})
	other := rx.State(ui.NewContext(context.Background()), []intRow{{Key: 1}})
	for _, c := range []struct {
		name string
		f    func()
		want string
	}{
		{"a signal of another render", func() { ref.BindAtRef(ctx, other, 1, "Note") }, "another render"},
		{"rows that are no structs", func() { ref.BindAtRef(ctx, rx.State(ctx, []string{"a"}), 1, "Note") }, "must be structs"},
		{"a row without a Key", func() { ref.BindAtRef(ctx, rx.State(ctx, []keyless{{}}), 1, "Note") }, "needs a Key field of type int"},
		{"a Key of type float64", func() { ref.BindAtRef(ctx, rx.State(ctx, []floatKey{{}}), 1, "Note") }, "needs a Key field of type int"},
		{"a Key of another type than the key", func() { ref.BindAtRef(ctx, rx.State(ctx, []wrongKey{{}}), 1, "Note") }, "needs a Key field of type int"},
		{"a named key type and an unnamed key", func() { ref.BindAtRef(ctx, rx.State(ctx, []namedKeyRow{{}}), "a", "Note") }, "needs a Key field of type string"},
		{"an unknown field", func() { ref.BindAtRef(ctx, good, 1, "Prize") }, `has no field "Prize"`},
		{"an unexported field", func() { ref.BindAtRef(ctx, good, 1, "note") }, `has no field "note"`},
		{"a field name with quotes and a line break", func() { ref.BindAtRef(ctx, good, 1, "a\"b\nc") }, `has no field "a\"b\nc"`},
		{"an embedded field, named by a variable", func() {
			name := "Label"
			ref.BindAtRef(ctx, rx.State(ctx, []exportedEmbedded{{}}), 0, name)
		}, `has no field "Label"`},
		{"Key as the field", func() { ref.BindAtRef(ctx, good, 1, "Key") }, "Key field cannot be bound"},
		{"a slice field", func() { ref.BindAtRef(ctx, rx.State(ctx, []oddFields{{}}), 0, "Tags") }, "holds no string, bool, int or float64"},
		{"a struct field", func() { ref.BindAtRef(ctx, rx.State(ctx, []oddFields{{}}), 0, "Pair") }, "holds no string, bool, int or float64"},
		{"an int64 field", func() { ref.BindAtContentRef(ctx, rx.State(ctx, []oddFields{{}}), 0, "Big") }, "holds no string, bool, int or float64"},
		{"an option on a bool field", func() { ref.BindAtRef(ctx, good, 1, "Done", rx.Lazy) }, "a checkbox or details element writes its signal at once"},
		{"an option on a bool field, content form", func() { ref.BindAtContentRef(ctx, good, 1, "Done", rx.Debounce(time.Second)) }, "a checkbox or details element writes its signal at once"},
		{"two options", func() { ref.BindAtRef(ctx, good, 1, "Note", rx.Lazy, rx.Lazy) }, "takes one option"},
		{"an empty option", func() { ref.BindAtRef(ctx, good, 1, "Note", rx.BindOption{}) }, "rx.BindAt"},
		{"a refused delay", func() { ref.BindAtRef(ctx, good, 1, "Note", rx.Debounce(0)) }, "rx.BindAt"},
	} {
		if msg := recoverText(c.f); !strings.HasPrefix(msg, "rx.BindAt: ") || !strings.Contains(msg, c.want) {
			t.Errorf("%s: panic %q, want one naming BindAt and %q", c.name, msg, c.want)
		}
	}
	// A named key type is a key when the key has it too.
	rows := rx.State(ctx, []namedKeyRow{{Key: "k", Note: "x"}})
	if items := ref.BindAtRef(ctx, rows, named("k"), "Note").Items(); items[0].Value != "x" {
		t.Errorf("named key: %v", items)
	}
}

func recoverText(f func()) (message string) {
	defer func() {
		if p := recover(); p != nil {
			message, _ = p.(string)
		}
	}()
	f()
	return ""
}

// The first row with the key counts, on the server too.
func TestBindAtFirstRowCounts(t *testing.T) {
	ctx := ui.NewContext(context.Background())
	rows := rx.State(ctx, []intRow{{Key: 1, Note: "first"}, {Key: 1, Note: "second"}})
	if items := ref.BindAtRef(ctx, rows, 1, "Note").Items(); items[0].Value != "first" {
		t.Errorf("got %v", items[0])
	}
}
