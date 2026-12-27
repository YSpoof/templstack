package render

import (
	"encoding/json/v2"
	"net/url"
	"os"
	"strings"
	"testing"
)

// The action of a form, as the browser builds it for a render it makes
// (browser/formAction.js): browser/testdata/formaction.json, read here and
// by browser/test/formAction.test.mjs.

type formActionCase struct {
	Target string `json:"target"`
	Name   string `json:"name"`
	Key    string `json:"key"`
	Action string `json:"action"`
	Raw    bool   `json:"raw"`
	Fixed  bool   `json:"fixed"`
	Fill   int    `json:"fill"`
	Why    string `json:"why"`
}

func TestFormActionTable(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/formaction.json")
	if err != nil {
		t.Fatal(err)
	}
	var table struct {
		About string           `json:"about"`
		Cases []formActionCase `json:"cases"`
	}
	if err := json.Unmarshal(data, &table, json.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	if len(table.Cases) < 30 {
		t.Fatalf("%d cases", len(table.Cases))
	}
	for _, c := range table.Cases {
		fill := strings.Repeat("a", c.Fill)
		c.Target = strings.ReplaceAll(c.Target, "{fill}", fill)
		c.Action = strings.ReplaceAll(c.Action, "{fill}", fill)
		// What the server parses: the request target, which never holds
		// the fragment.
		target, _, _ := strings.Cut(c.Target, "#")
		u, err := url.ParseRequestURI(target)
		if err != nil {
			t.Errorf("%q: %v", c.Target, err)
			continue
		}
		if got := FormAction(u, c.Name, c.Key); got != c.Action {
			t.Errorf("FormAction(%q, %q, %q) = %q, want %q", c.Target, c.Name, c.Key, got, c.Action)
		}
		if got := FixedFormAction(c.Target, c.Name, c.Key); c.Fixed && got != c.Action {
			t.Errorf("FixedFormAction(%q, %q, %q) = %q, want %q", c.Target, c.Name, c.Key, got, c.Action)
		}
	}
}
