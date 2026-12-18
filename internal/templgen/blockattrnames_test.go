package templgen

import (
	"encoding/json/v2"
	"os"
	"testing"
)

// The generator refuses a reactive attribute's name by the rule the server
// (rx/ref checkAttrName) and the browser (bind.js mayBind) follow, the shared
// table's boundAttributes: a name one side refuses and another writes would
// be a page that renders on one side only.
func TestAttrProblemFollowsTheSharedTable(t *testing.T) {
	data, err := os.ReadFile("../../browser/testdata/names.json")
	if err != nil {
		t.Fatal(err)
	}
	var names struct {
		BoundAttributes []struct {
			Value string `json:"value"`
			Valid bool   `json:"valid"`
		} `json:"boundAttributes"`
	}
	if err := json.Unmarshal(data, &names, json.RejectUnknownMembers(false)); err != nil {
		t.Fatal(err)
	}
	if len(names.BoundAttributes) < 10 {
		t.Fatalf("%d cases", len(names.BoundAttributes))
	}
	for _, c := range names.BoundAttributes {
		if problem := attrProblem(c.Value, ""); (problem == "") != c.Valid {
			t.Errorf("attribute %q: the generator says %q, the table valid=%v", c.Value, problem, c.Valid)
		}
	}
}

// A name the rule refuses is refused in every context templ writes a
// marker's attribute by a rule of its own (templContext): the builder
// writes the default and the URL contexts only (attrPart).
func TestAttrProblemCoversTheContexts(t *testing.T) {
	for _, name := range []string{
		"onclick", "ONCLICK", "hx-on:click", "data-hx-on-click", "style", "STYLE",
		"srcdoc", "data-srcdoc", "x:srcdoc", "srcset", "imagesrcset", "data-srcset", "x:srcset",
		"to", "from", "values", "by", "TO",
		"href", "title", "data-x", "xlink:href", "xmlns:srcdoc", "data-to",
	} {
		for _, element := range []string{"", "p", "set", "animate"} {
			context := templContext(element, name)
			if built := context == "default" || context == "url"; !built && attrProblem(name, element) == "" {
				t.Errorf("attribute %q on <%s>: the generator takes it, templ writes it in the %s context", name, element, context)
			}
		}
	}
}
