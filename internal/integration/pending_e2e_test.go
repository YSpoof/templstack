//go:build e2e

package integration

import "testing"

// TestPendingInTheBrowser runs the loading demo and the search with state
// with the Navigation API driver, which Chrome has, and with the History
// driver, the API hidden: both mark the same links and the same document,
// and the shard's state reads the same. The marks are rules of the built
// stylesheet, under the policy.
func TestPendingInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		compareSeen(t, inBrowser(t, app(), d, "/", "pending"), map[string]any{
			"loading":           true,
			"fastDocumentMarks": []any{},
			"currentOnLoading":  []any{"section", "index"},
			"slowLinkMarked":    "",
			"slowLinkSpinner":   `" …"`,
			"slow":              true,
			"marksAfterSlow":    []any{false, false},
			"currentOnSlow":     []any{"section", "slow"},
			"back":              true,
			"markedAfterBack":   0.0,
			"currentAfterBack":  []any{"section", "index"},

			"searching":                 true,
			"spinnerInitially":          false,
			"spinnerWhileSearching":     true,
			"searched":                  true,
			"matches":                   []any{"go", "gopher", "goroutine", "golang"},
			"failed":                    true,
			"spinnerAfterFailure":       false,
			"matchesAfterFailure":       4.0,
			"failureKeptWhileSearching": "status 500",
			"cleared":                   true,
		}, true)
	})
}
