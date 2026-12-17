package gate

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/url"
	"os"
	"strconv"
	"testing"
)

// The browser reads a view's path parameters as the generated readers do
// (browser/navigateView.js readParams): every row of
// browser/testdata/params.json, [KIND, ESCAPED, VALUE or null], read here
// by this tree's own readers from the value the mux hands them (the
// segment decoded), gives the value or refuses it alike. The rest kind is
// read by examples/params, whose tree has one.
func TestSharedParams(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/params.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][3]jsontext.Value
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	read := map[string]func(string) (string, bool){
		"string": templstackString,
		"int": func(s string) (string, bool) {
			v, ok := templstackInt(s)
			return strconv.Itoa(v), ok
		},
	}
	checked := 0
	for _, row := range rows {
		var kind, escaped string
		var want *string
		if json.Unmarshal(row[0], &kind) != nil || json.Unmarshal(row[1], &escaped) != nil {
			t.Fatalf("row %s", row)
		}
		reader := read[kind]
		if reader == nil {
			continue
		}
		if err := json.Unmarshal(row[2], &want); err != nil {
			t.Fatalf("row %s: %v", row, err)
		}
		got, ok := "", false
		if value, err := url.PathUnescape(escaped); err == nil {
			got, ok = reader(value)
		}
		switch {
		case want == nil && ok:
			t.Errorf("%s %q: the server reads %q, the browser refuses it", kind, escaped, got)
		case want != nil && (!ok || got != *want):
			t.Errorf("%s %q: the server reads %q (%v), the browser %q", kind, escaped, got, ok, *want)
		}
		checked++
	}
	if checked < 10 {
		t.Errorf("only %d rows of string and int", checked)
	}
}
