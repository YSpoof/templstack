package transpile_test

import (
	"strings"
	"testing"
)

// A form's input with a stored file field and a file field travels without
// them: f.Values builds, and so does a literal that leaves them out; a read
// or a literal of such a field stops, saying it does not reach the browser,
// and so does ==, which compares them in Go.
func TestLeftOutFields(t *testing.T) {
	for key, want := range map[string]string{
		"leftOutValues": `(upload, upIn) => $.formValues(upload, upIn, "{Title:t}").Title`,
		"leftOutZero":   `(s) => ({Title: s})`,
	} {
		js, err := apiCase(t, key)
		if err != nil || js.Source != want {
			t.Errorf("%s:\n got %s, %v\nwant %s", key, js.Source, err, want)
		}
	}
	for key, want := range map[string]string{
		"leftOutStoredRead": "reads Doc of upload.Values(upIn), a stored file field, which does not reach the browser: show it from a resource",
		"leftOutFileRead":   "reads Avatar of upload.Values(upIn), a file field, which does not reach the browser: show it from a resource",
		"leftOutPathRead":   "reads Doc of upIn, a stored file field, which does not reach the browser: show it from a resource",
		"leftOutLiteral":    "sets Doc of api.Upload, a stored file field, which does not reach the browser: leave it out of the literal",
		"leftOutCompare":    "",
	} {
		_, err := apiCase(t, key)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", key, err, want)
		}
	}
}
