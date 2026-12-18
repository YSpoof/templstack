package templgen_test

import (
	"strings"
	"testing"
)

// TestAriaStateKnownLimits: the warnings of the aria-* states read the
// template as written, before the types of its Go are known, so a
// templ.Attributes value the template does not build in place is not read:
// a variable, a function's result, and a literal's value that is no
// constant and no operator expression (a variable, a call: its type is
// unknown here). These are known limits of the check, not a promise: a test
// that fails here because the generator warns has found its limit lifted,
// and states the new warning.
func TestAriaStateKnownLimits(t *testing.T) {
	for name, attrs := range map[string]string{
		"spread of a variable":     `{ attrs... }`,
		"spread of a call":         `{ built()... }`,
		"literal with a variable":  `{ templ.Attributes{"aria-busy": busy}... }`,
		"literal with a call":      `{ templ.Attributes{"aria-busy": built()}... }`,
		"literal with a string":    `{ templ.Attributes{"aria-busy": "true"}... }`,
		"literal with other names": `{ templ.Attributes{"data-busy": true, "hidden": true}... }`,
		"literal with a computed":  `{ templ.Attributes{key: true}... }`,
		"bare, other attributes":   `data-x hidden`,
		"value of a boolean aria":  `aria-label="x" aria-busy=""`,
	} {
		t.Run(name, func(t *testing.T) {
			src := "package page\n\nimport \"github.com/a-h/templ\"\n\nvar attrs = templ.Attributes{\"aria-current\": true}\n\nvar busy, key = true, \"aria-busy\"\n\nfunc built() templ.Attributes { return attrs }\n\ntempl Page() {\n\t<p " + attrs + ">x</p>\n}\n"
			_, warnings, err := generateTemplate(t, src)
			if err != nil {
				t.Fatal(err)
			}
			if len(warnings) != 0 {
				t.Errorf("known limit lifted, warnings now:\n%s", strings.Join(warnings, "\n"))
			}
		})
	}
}
