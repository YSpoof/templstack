package templgen_test

import (
	"strings"
	"testing"
)

// TestAriaStateWithoutValue: an aria-* attribute written name?={ ... } is a
// warning at its name, also inside a conditional attribute and in upper
// case; one with a value, and a boolean HTML attribute written with ?=, are
// not.
func TestAriaStateWithoutValue(t *testing.T) {
	warning := func(name string) string {
		return name + "?={ ... } writes " + name + " with no value, which assistive technology reads as false: write " + name + "={ strconv.FormatBool(...) }"
	}
	for name, c := range map[string]struct {
		attrs string
		want  []string
	}{
		"busy":        {`aria-busy?={ true }`, []string{"page.templ:8:5: " + warning("aria-busy")}},
		"two":         {`aria-current?={ true } aria-hidden?={ false }`, []string{"page.templ:8:5: " + warning("aria-current"), "page.templ:8:28: " + warning("aria-hidden")}},
		"upper case":  {`ARIA-Disabled?={ true }`, []string{"page.templ:8:5: " + warning("ARIA-Disabled")}},
		"conditional": {"if true {\n\t\taria-expanded?={ true }\n\t}", []string{"page.templ:9:3: " + warning("aria-expanded")}},
		"value":       {`aria-busy={ strconv.FormatBool(true) } aria-current="page"`, nil},
		"boolean":     {`hidden?={ true } disabled?={ false }`, nil},
	} {
		t.Run(name, func(t *testing.T) {
			_, warnings, err := generateTemplate(t, "package page\n\nimport \"strconv\"\n\nvar _ = strconv.Itoa\n\ntempl Page() {\n\t<p "+c.attrs+">x</p>\n}\n")
			if err != nil {
				t.Fatal(err)
			}
			if strings.Join(warnings, "\n") != strings.Join(c.want, "\n") {
				t.Errorf("warnings:\n%s\nwant:\n%s", strings.Join(warnings, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}
