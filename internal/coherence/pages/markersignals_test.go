package pages_test

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"html"
	"reflect"
	"regexp"
	"slices"
	"testing"
)

// markerPayload matches the payload of each marker of a server's page
// region that the view writes as @N, in order: a reactive text, an effect
// and a block's start (comments, JSON as written), a data-ts-REF marker and
// a binding (attributes, JSON escaped). driver.js markerRe matches the same
// markers of the view's markup.
var markerPayload = regexp.MustCompile(`<!--ts\$ [^ >]+ [^ >]+ ([^>]*)-->|<!--ts! [^ >]+ [^ >]+ [^ >]+ ([^>]*)-->|<!--ts% [^ >]+ [^ >]+ ([^>]*)-->|` +
	`data-ts-[0-9a-f]+\.[0-9]+="[^" ]+ [^" ]+ [^" ]+ ([^"]*)"|data-ts-model="[^" ]+ ([^"]*?)(?: lazy| debounce:[0-9]+)?"`)

// signalID matches the identity of a state of the page region.
var signalID = regexp.MustCompile(`^0:[0-9]+$`)

// derivedIDs returns the identities of the derived values among entries,
// the state entries of a page's table: [ID, "=", ...].
func derivedIDs(entries []jsontext.Value) []string {
	var ids []string
	for _, e := range entries {
		var entry []jsontext.Value
		var id, kind string
		if json.Unmarshal(e, &entry) == nil && len(entry) > 1 && json.Unmarshal(entry[0], &id) == nil && json.Unmarshal(entry[1], &kind) == nil && kind == "=" {
			ids = append(ids, id)
		}
	}
	return ids
}

// markerSignals returns, for each marker of the server's region in order,
// the identities of the signals its payload captures, sorted, each once: a
// capture ["0:N"], a reference to the page's table, but for the derived
// values of the table, derived, or ["0:N", TYPE, ...], a signal written in
// place, whose type is not "=", a derived value's; at any depth inside a
// capture. A ref is its identity as a text, no list. sameIDs compares
// the identities as sets over the whole region, so two states that took
// each other's identity pass it; here each marker names the state the
// view's marker at the same place names.
func markerSignals(region string, derived []string) ([][]string, error) {
	out := [][]string{}
	for _, m := range markerPayload.FindAllStringSubmatch(region, -1) {
		payload := m[1] + m[2] + m[3]
		if payload == "" {
			payload = html.UnescapeString(m[4] + m[5])
		}
		var value any
		if err := json.Unmarshal([]byte(payload), &value); err != nil {
			return nil, err
		}
		ids := []string{}
		var gather func(v any)
		gather = func(v any) {
			list, ok := v.([]any)
			if !ok {
				return
			}
			if id, isText := first(list); isText && signalID.MatchString(id) && (len(list) == 1 || len(list) >= 3 && list[1] != "=") {
				if !slices.Contains(ids, id) && !slices.Contains(derived, id) {
					ids = append(ids, id)
				}
				return
			}
			for _, x := range list {
				gather(x)
			}
		}
		// The payload is a list of captures, an effect's a list of such
		// lists: a list is never itself a capture, so one that holds a
		// single ref, ["0:N"], is not taken for a signal.
		lists := []any{value}
		if m[2] != "" {
			lists, _ = value.([]any)
		}
		for _, l := range lists {
			captures, _ := l.([]any)
			for _, c := range captures {
				gather(c)
			}
		}
		slices.Sort(ids)
		out = append(out, ids)
	}
	return out, nil
}

// first returns the first element of list when it is a text.
func first(list []any) (string, bool) {
	if len(list) == 0 {
		return "", false
	}
	s, ok := list[0].(string)
	return s, ok
}

// markerSignals reads each kind of marker, and tells two states that took
// each other's identity apart, which sameIDs does not.
func TestMarkerSignals(t *testing.T) {
	region := `<button data-ts-ab12.0="T e click [[&#34;0:0&#34;]]">+</button><p data-ts-ab12.1="T c on [[&#34;0:2&#34;],7]">` +
		`<!--ts$ T ab12.2 [["0:1"],"0:9"]-->x<!--/ts$ T--></p><input data-ts-model="T [[&#34;0:1&#34;]] lazy"><i data-ts-ab12.6="T e click [&#34;0:7&#34;]"></i>` +
		`<!--ts! T ab12.3 ab12.4 [["r"],[["0:0"],"r"]]--><!--ts% T ab12.5 ["rows",["0:3","i","1"],["0:4","=","1"],["0:5"]]--><!--/ts% T ["0:3"]-->`
	want := [][]string{{"0:0"}, {"0:2"}, {"0:1"}, {"0:1"}, {}, {"0:0"}, {"0:3"}}
	got, err := markerSignals(region, []string{"0:5"})
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v (%v), want %v", got, err, want)
	}
	swapped := [][]string{{"0:1"}, {"0:2"}, {"0:0"}, {"0:0"}, {}, {"0:1"}, {"0:3"}}
	ids := []string{"0:0", "0:1", "0:2", "0:3"}
	if why := sameIDs(ids, ids, ids, ""); why != "" || reflect.DeepEqual(got, swapped) {
		t.Errorf("two states swapped: sameIDs %q; the markers' signals must differ", why)
	}
}
