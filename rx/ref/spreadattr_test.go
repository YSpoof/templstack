package ref_test

import (
	"context"
	"encoding/json/v2"
	"os"
	"strings"
	"testing"

	"github.com/a-h/templ"
	templruntime "github.com/a-h/templ/runtime"
)

// spreadEntry is an entry of a templ.Attributes literal in browser/
// testdata/spreads.json: its key, the static type of its value and the
// value.
type spreadEntry struct {
	Key   string `json:"key"`
	Kind  string `json:"kind"`
	Value any    `json:"value"`
}

// value returns the entry's value as the Go value of its kind.
func (e spreadEntry) value() any {
	switch e.Kind {
	case "safeURL":
		return templ.SafeURL(e.Value.(string))
	case "int":
		return int(e.Value.(float64))
	case "kv":
		kv := e.Value.([]any)
		return templ.KV(kv[0].(string), kv[1].(bool))
	}
	return e.Value // string, float64, bool
}

// The spreads of the shared table's cases (browser/testdata/spreads.json,
// which browser/test/blockRender.spread.test.mjs checks the forms the
// generator emits against) are what templ writes for <div { attrs... }>,
// byte for byte.
func TestSpreadTwins(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/spreads.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		Cases []struct {
			Name    string        `json:"name"`
			Entries []spreadEntry `json:"entries"`
			Server  string        `json:"server"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &table); err != nil {
		t.Fatal(err)
	}
	for _, c := range table.Cases {
		attrs := templ.Attributes{}
		for _, e := range c.Entries {
			attrs[e.Key] = e.value()
		}
		var b strings.Builder
		b.WriteString("<div")
		if err := templruntime.RenderAttributes(context.Background(), &b, &b, "div", attrs); err != nil {
			t.Fatal(err)
		}
		b.WriteString("></div>")
		if got := b.String(); got != c.Server {
			t.Errorf("%s:\ngot  %s\nwant %s", c.Name, got, c.Server)
		}
	}
}
