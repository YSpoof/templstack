package templgen

import "testing"

// A constant value attribute is decoded as the browser decodes an
// attribute: a named reference without its ; followed by = or an ASCII
// letter or digit stays as written (the examples of the HTML standard).
func TestBoundSelectAttrValue(t *testing.T) {
	for in, want := range map[string]string{
		"?a=1&copy=2": "?a=1&copy=2",
		"&copy2":      "&copy2",
		"&copy;":      "©",
		"&copy ":      "© ",
		"&copy":       "©",
		"&amp=":       "&amp=",
		"&amp;=":      "&=",
		"&notit;":     "&notit;",
		"&not;it":     "¬it",
		"&notin;":     "∉",
		"&nope;":      "&nope;",
		"a&#39;b&lt":  "a'b<",
		"&":           "&",
	} {
		if got := attrValue(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
