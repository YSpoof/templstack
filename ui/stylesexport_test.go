package ui

import "testing"

// ResetStyles empties the program's stylesheet for a test of package
// ui_test and returns what restores it.
func ResetStyles(t *testing.T) func() {
	t.Helper()
	stylesheet.Lock()
	defer stylesheet.Unlock()
	oldFile, oldName := stylesheet.file, stylesheet.name
	stylesheet.file, stylesheet.name = nil, ""
	return func() {
		stylesheet.Lock()
		defer stylesheet.Unlock()
		stylesheet.file, stylesheet.name = oldFile, oldName
	}
}
