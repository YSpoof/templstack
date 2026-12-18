package transpile_test

import "testing"

// TestFormatSources pins the twins of browser/format.js: the case and
// escape calls, templ.URL, the conversion to templ.SafeURL, which keeps the
// value as it is, and the functions of package format, whose constants
// reach the browser as their values.
func TestFormatSources(t *testing.T) {
	for key, want := range map[string]string{
		"stdCase":       "(s, label) => ($.toUpper(s) + $.toLower(label.get()))",
		"stdEscape":     `(s, t) => ((("/q/" + $.pathEscape(s)) + "?q=") + $.queryEscape(t))`,
		"stdURL":        "(s) => $.url(s)",
		"safeURL":       "(s) => s",
		"formatDate":    `(n) => $.date(n, "dmy", (-180n))`,
		"formatLayout":  "(n, s) => $.date(n, s, 0n)",
		"formatNumbers": `(n, x) => (($.decimal(n, 2n, "pt") + $.money(n, "brl")) + $.fixed(x, 2n, "en"))`,
		"formatWords":   `(n, s) => (($.number(n, "plain") + $.plural(n, "item", "itens")) + $.upperFirst(s))`,
		"formatAlias":   `(n) => $.number(n, "pt")`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
	}
}
