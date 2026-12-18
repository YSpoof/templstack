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
		if got := varNames(js.Captures); !slices.Equal(got, want.captures) {
			t.Errorf("%s: captures %v, want %v", key, got, want.captures)
		}
	}
}

// Requirement "Translating the ScrollIntoView options": the options become
// their words, the alignment first; RequestFullscreen is a method like
// Focus. ScrollToChild takes the same options after its index, start
// without an alignment. Requirement "Translating ShowPopoverAt": the anchor is a ref or
// ElementByID(id), passed as its decoded object. Requirement "Translating FocusFirst":
// the selector is a constant string, written as is.
func TestScrollIntoViewOptions(t *testing.T) {
	for key, want := range map[string]string{
		"refScrollCenter":  `(field) => () => { field.scrollIntoView("center", "smooth"); }`,
		"refScrollEnd":     `(field) => () => { field.scrollIntoView("end"); }`,
		"byIDScrollSmooth": `() => () => { $.byID("list").scrollIntoView("nearest", "smooth"); }`,
		"refFullscreen":    `(field, count) => () => { field.requestFullscreen(); count.set(1n); }`,
		"refPopoverAt":     `(field, opener) => () => { field.showPopoverAt(opener); }`,
		"refChildCenter":   `(field, count) => () => { field.scrollToChild(count.get(), "center", "smooth"); }`,
		"byIDChildSmooth":  `() => () => { $.byID("track").scrollToChild(2n, "start", "smooth"); }`,
		"refChildNearest":  `(field) => () => { field.scrollToChild(1n, "nearest"); }`,
		"byIDPopoverAt":    `() => () => { $.byID("menu").showPopoverAt($.byID("open")); }`,
		"refFocusFirst":    `(field) => () => { field.focusFirst("[role=menuitem]:not([hidden])"); }`,
		"refFocusLast":     `(field) => () => { field.focusLast("[role=menuitem]"); }`,
		"byIDFocusFirst":   `() => () => { $.byID("menu").focusFirst("a, button"); }`,
		"refHandler":       "(field, count) => () => { field.focus(); field.scrollIntoView(); count.set(1n); }",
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
