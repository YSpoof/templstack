package transpile_test

import (
	"slices"
	"testing"
)

// TestElementByID pins rx.ElementByID(id).Method(): the id is a string
// literal of the output, escaped as any constant, and no capture; in a
// handler, an effect function and a shared handler function alike.
func TestElementByID(t *testing.T) {
	for key, want := range map[string]struct {
		source   string
		captures []string
	}{
		"byIDHandler":       {`(count) => () => { $.byID("loadButton").focus(); count.set(1n); }`, []string{"count"}},
		"byIDEscaped":       {`() => () => { $.byID("a\"b</script>\u2028").click(); }`, []string{}},
		"byIDEffect":        {`() => (v) => { if ((v > 0n)) { $.byID("list").scrollIntoView(); } }`, []string{}},
		"byIDScrollToChild": {`() => () => { $.byID("track").scrollToChild(2n); }`, []string{}},
		"refScrollToChild":  {`(field, count) => () => { field.scrollToChild($.add(count.get(), 1n)); }`, []string{"field", "count"}},
		"sharedByID":        {`(done) => () => { const refocus = () => { $.byID("loadButton").focus(); }; done.set(false); refocus(); }`, []string{"done"}},
	} {
		js, err := sharedCase(t, key)
		if err != nil {
			t.Errorf("%s: %v", key, err)
			continue
		}
		if js.Source != want.source {
			t.Errorf("%s:\n got %s\nwant %s", key, js.Source, want.source)
		}
		if got := captureNames(js); !slices.Equal(got, want.captures) {
			t.Errorf("%s: captures %v, want %v", key, got, want.captures)
		}
	}
}
