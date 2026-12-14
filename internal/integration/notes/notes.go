// Package notes is the part of the application that guards unsaved input and
// navigates without new history entries: a search form followed in place,
// a tab bar that replaces the entry, and an edit page with a leave guard.
package notes

import "strings"

var all = []string{"Buy bread", "Call Ada", "Water the plants", "Read the docs", "Write a page"}

// matching returns the notes that contain q, ignoring case.
func matching(q string) []string {
	var found []string
	for _, n := range all {
		if strings.Contains(strings.ToLower(n), strings.ToLower(q)) {
			found = append(found, n)
		}
	}
	return found
}
