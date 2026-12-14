//go:build e2e

package integration

// notesWant is what notes.js sees with the navigation driver d.
func notesWant(d string) map[string]any {
	// A back while guarded: the Navigation API driver asks, as Chrome makes
	// the traversal cancelable here; the History driver cannot.
	backAsked := map[string][]any{"api": {"Discard your unsaved note?"}, "history": {}}
	return map[string]any{
		"guardRefused":     true,
		"guardAccepted":    true,
		"guardAsked":       []any{"Discard your unsaved note?", "Discard your unsaved note?"},
		"tabReplaced":      true,
		"preventedStayed":  true,
		"searchInPlace":    true,
		"searchEntries":    1.0,
		"backWhileGuarded": true,
		"backAsked":        backAsked[d],
		"noscrollKept":     600.0,
		"plainScrolled":    0.0,
	}
}
