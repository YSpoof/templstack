package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"testing"
)

// The browser reads a view's path parameters as the generated readers do
// (browser/navigateView.js readParams): every string and rest row of
// browser/testdata/params.json, [KIND, ESCAPED, VALUE or null], read here
// by this tree's own readers, gives the value or refuses it alike. A
// string's reader gets the value the mux hands it (the segment decoded); a
// rest's, the request of /p/ESCAPED (of /p for none) after one segment.
// The int kind is read by internal/gate, whose tree has one.
func TestSharedParams(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/params.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][3]jsontext.Value
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	read := map[string]func(escaped string) ([]string, bool){
		"string": func(escaped string) ([]string, bool) {
			value, err := url.PathUnescape(escaped)
			if err != nil {
				return nil, false
			}
			s, ok := templstackString(value)
			return []string{s}, ok
		},
		"[]string": func(escaped string) ([]string, bool) {
			path := "/p"
			if escaped != "" {
				path += "/" + escaped
			}
			return templstackRest(httptest.NewRequest("GET", path, nil), 1)
		},
	}
	checked := 0
	for _, row := range rows {
		var kind, escaped string
		if json.Unmarshal(row[0], &kind) != nil || json.Unmarshal(row[1], &escaped) != nil {
			t.Fatalf("row %s", row)
		}
		reader := read[kind]
		if reader == nil {
			continue
		}
		var want []string
		switch kind {
		case "string":
			var one *string
			if err := json.Unmarshal(row[2], &one); err != nil {
				t.Fatalf("row %s: %v", row, err)
			}
			if one != nil {
				want = []string{*one}
			}
		default:
			if err := json.Unmarshal(row[2], &want); err != nil {
				t.Fatalf("row %s: %v", row, err)
			}
		}
		got, ok := reader(escaped)
		switch {
		case want == nil && ok:
			t.Errorf("%s %q: the server reads %q, the browser refuses it", kind, escaped, got)
		case want != nil && (!ok || !slices.Equal(got, want)):
			t.Errorf("%s %q: the server reads %q (%v), the browser %q", kind, escaped, got, ok, want)
		}
		checked++
	}
	if checked < 10 {
		t.Errorf("only %d rows of string and []string", checked)
	}
}
