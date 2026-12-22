package render

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// limitedProc is how withLimitedProcs declares a fakeProc.
type limitedProc struct {
	policy            string
	shards, resources []string
	limit             int64 // as ProcTimeLimit returns it: -1 for none, 0 for the default
}

// withLimitedProcs makes the writer's hooks take fakeProc (withProcFakes)
// declared as procs says, for the rest of the test.
func withLimitedProcs(t *testing.T, procs map[string]limitedProc) {
	t.Helper()
	withProcFakes(t)
	policy, refreshes, limit := ProcPolicy, ProcRefreshes, ProcTimeLimit
	t.Cleanup(func() { ProcPolicy, ProcRefreshes, ProcTimeLimit = policy, refreshes, limit })
	ProcPolicy = func(name string) string { return procs[name].policy }
	ProcRefreshes = func(name string) ([]string, []string) { return procs[name].shards, procs[name].resources }
	ProcTimeLimit = func(name string) int64 { return procs[name].limit }
}

// withFormLimits makes FormTimeLimit return limits[name], for the rest of
// the test.
func withFormLimits(t *testing.T, limits map[string]int64) {
	t.Helper()
	old := FormTimeLimit
	t.Cleanup(func() { FormTimeLimit = old })
	FormTimeLimit = func(name string) int64 { return limits[name] }
}

// commentBody returns the JSON of the table comment, as the browser reads
// it: the comment's text after "ts= ", whose escapes JSON.parse decodes.
// It fails the test when the text is not one comment or not JSON.
func commentBody(t *testing.T, comment string) string {
	t.Helper()
	body, ok := strings.CutPrefix(comment, "<!--ts= ")
	body, closed := strings.CutSuffix(body, "-->")
	switch {
	case !ok || !closed || strings.ContainsAny(body, "-<>&"):
		t.Fatalf("not one comment: %s", comment)
	case notJSON(body) != nil:
		t.Fatalf("the comment's text is not JSON: %v", notJSON(body))
	}
	return body
}

// notJSON returns why text is not JSON, with the text around the place.
func notJSON(text string) error {
	var v any
	err := json.Unmarshal([]byte(text), &v)
	var semantic *jsontext.SyntacticError
	if errors.As(err, &semantic) {
		at := int(semantic.ByteOffset)
		return fmt.Errorf("%w: at %q", err, text[max(at-40, 0):min(at+20, len(text))])
	}
	return err
}

// limitProcs are procedures of every shape of a time limit.
var limitProcs = map[string]limitedProc{
	"a": {policy: "drop", limit: -1},
	"b": {limit: 180000},
	"c": {policy: "queue", resources: []string{"s"}, limit: -1},
	"d": {shards: []string{"sh"}, limit: -1},
	"e": {policy: "latest", limit: math.MaxInt32},
	"f": {policy: "drop"},
}

// limitEntries are the entries of limitProcs, in their order: no limit is
// 0, never a negative number.
const limitEntries = `[["a","drop",0],["b","overlap",180000],["c","queue",[],["s"],0],["d","overlap",["sh"],0],["e","latest",2147483647],["f","drop"]]`

// A procedure declared with ui.TimeLimit(ui.NoLimit) writes 0 last in its
// entry: in a table comment, where CommentEscaper escapes every "-", the
// entry is JSON the browser parses, and so is every other limit's.
func TestProcLimitInComment(t *testing.T) {
	withFakes(t, map[int]any{})
	withLimitedProcs(t, limitProcs)
	captures := []any{fakeProc("a"), fakeProc("b"), fakeProc("c"), fakeProc("d"), fakeProc("e"), fakeProc("f")}
	if got := payloadOf(t, nil, captures...); got != limitEntries {
		t.Errorf("inline: %s, want %s", got, limitEntries)
	}
	rc := tableRender(t)
	payloadOf(t, rc, &fakeDerived{id: ID{Key: 3, N: 3}, ref: "ab.1", captures: captures})
	body := commentBody(t, rc.SignalTable())
	var table struct {
		S [][]jsontext.Value `json:"s"`
	}
	if err := json.Unmarshal([]byte(body), &table); err != nil || len(table.S) != 1 || len(table.S[0]) != 4 {
		t.Fatalf("table %s: %v", body, err)
	}
	if got := string(table.S[0][3]); got != limitEntries {
		t.Errorf("derived payload %s, want %s", got, limitEntries)
	}
	if _, ok := parseTable(body); !ok {
		t.Errorf("the reader refuses %s", body)
	}
}

// A form declared with ui.TimeLimit(ui.NoLimit) writes 0 as the time limit
// of its marker and of its descriptor, which member d of a table comment
// holds: JSON the browser parses.
func TestFormLimitInComment(t *testing.T) {
	withFormLimits(t, map[string]int64{"f": -1, "g": 300})
	rc := tableRender(t)
	rc.UseForm("f")
	rc.UseForm("g")
	rc.UseForm("h")
	body := commentBody(t, rc.SignalTable())
	if want := `{"d":[["f",false,0,null,null,null,null,0],["g",false,0,null,null,null,null,300],["h",false,0,null,null,null,null]]}`; body != want {
		t.Errorf("table %s, want %s", body, want)
	}
	if _, ok := parseTable(body); !ok {
		t.Errorf("the reader refuses %s", body)
	}
	if got := DescribeForm("f").Marker(""); len(got) != 8 || got[7] != int64(0) {
		t.Errorf("marker %v", got)
	}
}

// The guard of CommentEscaper's rule, a "-" only inside a JSON string: a
// render that keeps a table, with captures of every kind that writes a
// number (signals and plain values of every encoded kind, negative and
// special floats among them, procedures of every limit, resources with
// their words, references, forms, derived values) in markers and in the
// page view, resource results, form descriptors with upload and time
// limits, and a failed submission's input, writes a table comment that is
// JSON, and each marker payload stays JSON once escaped as a comment.
func TestCommentPayloadsStayJSON(t *testing.T) {
	type input struct {
		Count int
		Rate  float64
	}
	values := map[int]any{1: -5, 2: -2.5, 3: math.Copysign(0, -1), 4: 1e-7, 5: math.Inf(-1), 6: []int{-1, math.MinInt}, 7: math.MaxInt}
	withFakes(t, values)
	withFakeResources(t)
	withLimitedProcs(t, limitProcs)
	withFormLimits(t, map[string]int64{"f": -1, "g": math.MaxInt32, "fa": -1, "ha": 300})
	// Forms declared with ui.Action, in each shape of the limit before it:
	// none, the default (null), declared.
	fixed := FormFixedAction
	t.Cleanup(func() { FormFixedAction = fixed })
	actions := map[string]string{"fa": "/a-b", "ga": "/", "ha": "/x?y=-1"}
	FormFixedAction = func(name string) string { return actions[name] }
	withOutcomeSpec[input](t)
	withFormsInBrowser(t, true, nil)
	withViewFile(t)
	t.Cleanup(SwitchDev(true))
	upload := FormUpload
	t.Cleanup(func() { FormUpload = upload })
	FormUpload = func(name string) (int64, bool) { return 1 << 40, name == "g" }

	rc, page, region := viewRender(t)
	var captures []any
	for key := range values {
		captures = append(captures, &fakeSignal{id: ID{Key: key, N: key}})
	}
	captures = append(captures, encodeValues()...)
	captures = append(captures, -1, math.MinInt, -0.5, math.NaN(), fakeRef(ID{N: 9}), fakeShard("cart"),
		fakeResource{name: "r.x", words: []string{"debounce=5", "limit=0", "live"}}, FormCapture{Name: "f", Errors: map[string]string{"Count": "-1"}})
	for name := range limitProcs {
		captures = append(captures, fakeProc(name))
	}
	captures = append(captures, &fakeDerived{id: ID{Key: 8, N: 8}, ref: "ab.1", captures: captures})
	var markers []string
	for name, last := range map[string]string{"fa": `[],0,"/a-b"]`, "ga": `[],null,"/"]`, "ha": `[],300,"/x?y=-1"]`} {
		raw, err := json.Marshal(DescribeForm(name).Marker(""))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasSuffix(string(raw), last) {
			t.Errorf("marker %s, want it to end in %s", raw, last)
		}
		markers = append(markers, string(raw))
	}
	for _, p := range append(markers, payloadOf(t, nil, captures...), payloadOf(t, rc, captures...)) {
		if err := notJSON(CommentEscaper.Replace(p)); err != nil {
			t.Errorf("a marker payload escaped as a comment is not JSON: %v", err)
		}
	}
	err := InRegion(region, func() error {
		if err := RecordView(region, "x.Index", captures); err != nil {
			return err
		}
		rc.UseForm("f")
		rc.UseForm("g")
		for name := range actions {
			rc.UseForm(name)
		}
		rc.KeepResource(ResourceRead{Name: "posts.list", Args: jsontext.Value(`["-1"]`), Value: []resourcePoint{{-1, "-"}}})
		rc.ConsumeResource("posts.list", jsontext.Value(`["-1"]`))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	o := &FormOutcome{Name: "f", Input: reflect.ValueOf(input{Count: -1, Rate: -1e-7}), Errors: map[string]string{"Count": "-"}, Texts: map[string][]string{"Count": {"-"}}}
	r := httptest.NewRequest("POST", "/p", nil)
	rc.Request = r.WithContext(WithFormOutcome(r.Context(), o))
	_ = page

	body := commentBody(t, rc.SignalTable())
	for _, member := range []string{`"s":[`, `"f":[`, `"r":[`, `"v":[`, `"d":[`, `"o":[`, `null,0,"/a\u002db"]`, `null,null,"/"]`, `null,300,"/x?y=\u002d1"]`} {
		if !strings.Contains(body, member) {
			t.Errorf("no member %s in %s", member, body)
		}
	}
}
