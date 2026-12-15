package render

import (
	"testing"
)

// The query rule of URL state, by the shared table the browser reads too
// (browser/testdata/query.json; the browser side:
// browser/test/urlState.test.mjs).
func TestSharedQuery(t *testing.T) {
	var table struct {
		Parse []struct {
			Query   string `json:"query"`
			Key     string `json:"key"`
			Type    string `json:"type"`
			Initial string `json:"initial"`
			Value   string `json:"value"`
			Why     string `json:"why"`
		} `json:"parse"`
		Write []struct {
			Type  string  `json:"type"`
			Value string  `json:"value"`
			Text  *string `json:"text"`
			Why   string  `json:"why"`
		} `json:"write"`
		Flag []struct {
			Query string `json:"query"`
			Key   string `json:"key"`
			Value bool   `json:"value"`
			Why   string `json:"why"`
		} `json:"flag"`
	}
	readShared(t, "query.json", &table)
	if len(table.Parse) < 40 || len(table.Write) < 10 {
		t.Fatalf("too few cases: %d, %d", len(table.Parse), len(table.Write))
	}
	for _, c := range table.Parse {
		var got string
		switch c.Type {
		case "t":
			got = ReadQuery(c.Query, c.Key, c.Initial)
		case "i":
			got = Format(ReadQuery(c.Query, c.Key, mustInt(t, c.Initial)))
		case "f":
			f, _ := parseFloat(c.Initial)
			got = FloatEntry(ReadQuery(c.Query, c.Key, f))
		case "b":
			got = Format(ReadQuery(c.Query, c.Key, c.Initial == "true"))
		default:
			t.Fatalf("%s: type %q", c.Why, c.Type)
		}
		if got != c.Value {
			t.Errorf("%s: %q as %s: got %q, want %q", c.Why, c.Query, c.Type, got, c.Value)
		}
	}
	if len(table.Flag) < 10 {
		t.Fatalf("too few flag cases: %d", len(table.Flag))
	}
	for _, c := range table.Flag {
		if got := QueryHas(c.Query, c.Key); got != c.Value {
			t.Errorf("flag, %s: %.40q: got %v", c.Why, c.Query, got)
		}
	}
	for _, c := range table.Write {
		text, ok := queryText(c.Value)
		if want := c.Text; ok != (want != nil) || ok && text != *want {
			t.Errorf("%s: %q gives %q, %v", c.Why, c.Value, text, ok)
		}
	}
}

func mustInt(t *testing.T, s string) int {
	t.Helper()
	n, err := parseInt(s, 64)
	if err != nil {
		t.Fatal(err)
	}
	return int(n)
}
