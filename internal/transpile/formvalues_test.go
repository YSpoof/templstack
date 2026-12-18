package transpile_test

import "testing"

// f.Values(initial) reads the input of the failed submission the page
// shows, decoded by its type; f.At(key), as the whole expression, binds an
// instance.
func TestFormValuesAndAt(t *testing.T) {
	for key, want := range map[string]string{
		"formValues":        `(signup, s) => $.formValues(signup, ({Email: s}), "{Email:t}")`,
		"formValuesInExpr":  `(signup, t) => ($.formValues(signup, ({Email: ""}), "{Email:t}").Email + t)`,
		"formAt":            `(signup, s) => $.formAt(signup, s)`,
		"formAtComputedKey": `(signup, s, n) => $.formAt(signup, (s + $.text(n)))`,
	} {
		js, err := apiCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want)
		}
		if js.Reactive {
			t.Errorf("%s: reactive", key)
		}
	}
}
