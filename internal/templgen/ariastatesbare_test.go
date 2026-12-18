package templgen_test

import (
	"strings"
	"testing"
)

// ariaPage returns a template file whose Page has body, from line 8: the
// templ package is imported for the attributes the bodies write, and the
// variables they read are declared.
func ariaPage(body string) string {
	return "package page\n\nimport \"github.com/a-h/templ\"\n\nvar busy = true\n\ntempl Page() {\n\t" + body + "\n}\n\ntempl Card(attrs templ.Attributes) {\n\t<div { attrs... }></div>\n}\n"
}

// TestAriaStateBare: an aria-* attribute written with no value is a warning
// at its name, in any case and beside others; a bare attribute of another
// name is not.
func TestAriaStateBare(t *testing.T) {
	warning := func(name string) string {
		return name + " is written with no value, which assistive technology reads as false: write " + name + `="true"`
	}
	for name, c := range map[string]struct {
		attrs string
		want  []string
	}{
		"hidden":      {`aria-hidden`, []string{"page.templ:8:5: " + warning("aria-hidden")}},
		"upper case":  {`ARIA-Hidden`, []string{"page.templ:8:5: " + warning("ARIA-Hidden")}},
		"beside":      {`aria-label="x" aria-busy`, []string{"page.templ:8:20: " + warning("aria-busy")}},
		"conditional": {"if true {\n\t\taria-expanded\n\t}", []string{"page.templ:9:3: " + warning("aria-expanded")}},
		"other":       {`hidden data-x`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, ariaPage("<p "+c.attrs+">x</p>"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(warnings, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(warnings, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

// TestAriaStateLiteral: a templ.Attributes literal written in the template,
// spread or passed to a component, with an aria-* key whose value is a
// constant bool or an expression that is a bool by its operator, is a
// warning at the key: templ writes the bare name for true and nothing for
// false. Another value is left to the Go compiler and the reader.
func TestAriaStateLiteral(t *testing.T) {
	true_ := `"aria-busy": true writes aria-busy with no value, which assistive technology reads as false: write "aria-busy": "true"`
	false_ := `"aria-busy": false writes no aria-busy, which assistive technology reads as unset: write "aria-busy": "false"`
	upper := strings.Replace(true_, "aria-busy", "ARIA-Busy", -1)
	expr := func(x string) string {
		return `"aria-busy": ` + x + ` writes aria-busy with no value when it holds and no aria-busy when it does not, which assistive technology reads as false: write "aria-busy": strconv.FormatBool(` + x + `)`
	}
	for name, c := range map[string]struct {
		body string
		want []string
	}{
		"spread of true":  {`<p { templ.Attributes{"aria-busy": true}... }>x</p>`, []string{"page.templ:8:24: " + true_}},
		"spread of false": {`<p { templ.Attributes{"aria-busy": false}... }>x</p>`, []string{"page.templ:8:24: " + false_}},
		"comparison":      {`<p { templ.Attributes{"aria-busy": busy == true}... }>x</p>`, []string{"page.templ:8:24: " + expr("busy == true")}},
		"negation":        {`<p { templ.Attributes{"aria-busy": !busy}... }>x</p>`, []string{"page.templ:8:24: " + expr("!busy")}},
		"upper case key":  {`<p { templ.Attributes{"ARIA-Busy": true}... }>x</p>`, []string{"page.templ:8:24: " + upper}},
		"second key":      {`<p { templ.Attributes{"id": "a", "aria-busy": true}... }>x</p>`, []string{"page.templ:8:35: " + true_}},
		"passed on":       {`@Card(templ.Attributes{"aria-busy": true})`, []string{"page.templ:8:25: " + true_}},
		"in a condition":  {"if busy {\n\t\t<p { templ.Attributes{\n\t\t\t\"aria-busy\": true}... }>x</p>\n\t}", []string{"page.templ:10:4: " + true_}},
		"data key":        {`<p { templ.Attributes{"data-busy": true}... }>x</p>`, nil},
		"string value":    {`<p { templ.Attributes{"aria-busy": "true"}... }>x</p>`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, ariaPage(c.body))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(warnings, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(warnings, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
