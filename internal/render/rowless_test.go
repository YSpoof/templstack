package render

import (
	"encoding/json/v2"
	"os"
	"testing"
)

// rowless is the browser's (browser/testdata/rowless.json, which
// browser/test/form.test.mjs reads too): the index of a row goes, and a
// path outside the grammar of a field path stays as it is.
func TestRowlessFollowsTheSharedTable(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/rowless.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		About string `json:"about"`
		Cases []struct {
			Path    string `json:"path"`
			Rowless string `json:"rowless"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &table, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	for _, c := range table.Cases {
		if got := rowless(c.Path); got != c.Rowless {
			t.Errorf("rowless(%q) = %q, want %q", c.Path, got, c.Rowless)
		}
	}
}
