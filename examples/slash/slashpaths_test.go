package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// muxPatterns returns the patterns the route handler registers for a page
// of pattern, as the page list writes it: each {} named, a final {...} a
// rest, which the page's address without its tail registers too, and the
// root as /{$}.
func muxPatterns(pattern string) (patterns, names []string) {
	if pattern == "/" {
		return []string{"/{$}"}, nil
	}
	parts := strings.Split(pattern, "/")
	for i, part := range parts {
		switch part {
		case "{}":
			names = append(names, "p"+strconv.Itoa(i))
			parts[i] = "{" + names[len(names)-1] + "}"
		case "{...}":
			names = append(names, "rest")
			parts[i] = "{rest...}"
			patterns = append(patterns, strings.Join(parts[:i], "/"))
		}
	}
	return append(patterns, strings.Join(parts, "/")), names
}

// The browser sends a view navigation of a slash tree to the address this
// tree's form step answers without a redirect, and reads the parameters
// its mux reads there (browser/navigateView.js addressOf, readParams):
// every row of browser/testdata/slashpaths.json, [PATTERN, PATH, ADDRESS or
// null, PARAMS or null], with an address, is answered by templstackForm at
// ADDRESS for PATH, through a mux of the rows' pages, each marked as a
// page, whose path values at the served path are PARAMS (a {...}'s joined
// by slashes). A row whose address is null is the server's to decide.
func TestSlashPaths(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/slashpaths.json")
	if err != nil {
		t.Fatal(err)
	}
	var rows [][4]jsontext.Value
	if err := json.Unmarshal(data, &rows); err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	registered := map[string]bool{}
	var values []any
	for _, row := range rows {
		var pattern string
		if json.Unmarshal(row[0], &pattern) != nil {
			t.Fatalf("row %s", row)
		}
		patterns, names := muxPatterns(pattern)
		for _, p := range patterns {
			if registered[p] {
				continue
			}
			registered[p] = true
			mux.Handle("GET "+p, templstackForms{http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				values = []any{}
				for _, name := range names {
					value := r.PathValue(name)
					if name != "rest" {
						values = append(values, value)
						continue
					}
					rest := []any{}
					for _, s := range strings.Split(value, "/") {
						if s != "" {
							rest = append(rest, s)
						}
					}
					values = append(values, rest)
				}
			}), true})
		}
	}
	checked := 0
	for _, row := range rows {
		var path string
		var address *string
		var want any
		if json.Unmarshal(row[1], &path) != nil || json.Unmarshal(row[2], &address) != nil || json.Unmarshal(row[3], &want) != nil {
			t.Fatalf("row %s", row)
		}
		if address == nil {
			continue
		}
		if canonical := templstackCanonical(path); canonical != path {
			t.Errorf("%s: not canonical (%s)", path, canonical)
		}
		form, served, route := templstackForm(mux, http.MethodGet, path)
		if form != *address || route == nil {
			t.Errorf("%s: the form %s (route %v), the browser's %s", path, form, route != nil, *address)
			continue
		}
		values = nil
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, served, nil))
		if !reflect.DeepEqual(values, want) {
			t.Errorf("%s: the server reads %v at %s, the browser %v", path, values, served, want)
		}
		checked++
	}
	if checked < 10 {
		t.Errorf("only %d rows with an address", checked)
	}
}
