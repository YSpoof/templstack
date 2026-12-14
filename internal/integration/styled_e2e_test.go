//go:build e2e

package integration

import "testing"

// TestStyledInTheBrowser: under the application's policy, the stylesheet
// built from styles/app.css is loaded, its utility classes apply, the class
// that Class toggles, an arbitrary value, applies once the signal changes,
// and a navigation in place and back keeps it all; the policy refuses
// nothing on any page the run visits.
func TestStyledInTheBrowser(t *testing.T) {
	compareSeen(t, inBrowser(t, app(), "api", "/styled", "styled"), map[string]any{
		"sectionPadding":   "16px",
		"sectionRadius":    "8px",
		"boxBorder":        "4px",
		"framedBefore":     false,
		"borderAfter":      "rgb(232, 89, 12)",
		"classAfter":       "mt-2 border-4 p-2 border-[#e8590c]",
		"home":             true,
		"back":             true,
		"keptDocument":     true,
		"links":            1.0,
		"paddingAfterBack": "16px",
	}, true)
}
