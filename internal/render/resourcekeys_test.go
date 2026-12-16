package render

import (
	"encoding/json/v2"
	"math"
	"os"
	"reflect"
	"testing"
)

// resourceKeyValues are the Go arguments of each case of
// browser/testdata/resourcekeys.json, whose browser test checks that the
// browser's key of the same values equals the key of these arguments.
var resourceKeyValues = map[string][]any{
	"none":       {},
	"int limits": {math.MaxInt64, math.MinInt64, 0, -1},
	"floats":     {math.NaN(), math.Inf(1), math.Inf(-1), math.Copysign(0, -1), 1e21, 1e-7, 0.1, 5e-324, 123456789.0},
	"strings":    {`& < > " '`, "ſ", "", "日本", "a b"},
	"bools":      {true, false},
	"struct fields in another order": {struct {
		Z int
		A string
		M bool
	}{1, "x", true}},
	"slices empty, one, many": {[]int{}, []string{"a"}, []float64{1, 2.5, math.Copysign(0, -1)}},
	"nested": {[]struct {
		ID   int
		Tags []string
		At   struct{ X, Y float64 }
	}{{ID: 4, Tags: []string{"b", "a"}, At: struct{ X, Y float64 }{1, -2}}}},
}

// Coherence of resource keys: the shared table's args are what EncodeArgs
// writes for the Go values, and its types their descriptors.
func TestResourceKeysShared(t *testing.T) {
	raw, err := os.ReadFile("../../browser/testdata/resourcekeys.json")
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		Cases []struct {
			Name  string   `json:"name"`
			Types []string `json:"types"`
			Args  string   `json:"args"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	if len(data.Cases) != len(resourceKeyValues) {
		t.Errorf("%d cases, %d Go values", len(data.Cases), len(resourceKeyValues))
	}
	for _, c := range data.Cases {
		values, ok := resourceKeyValues[c.Name]
		if !ok {
			t.Errorf("%s: no Go values", c.Name)
			continue
		}
		got, err := EncodeArgs(values)
		if err != nil || string(got) != c.Args {
			t.Errorf("%s: EncodeArgs %s (%v), want %s", c.Name, got, err, c.Args)
		}
		types := make([]string, len(values))
		for i, v := range values {
			types[i], _ = Descriptor(reflect.TypeOf(v))
		}
		if !reflect.DeepEqual(types, c.Types) {
			t.Errorf("%s: types %q, want %q", c.Name, types, c.Types)
		}
	}
}
