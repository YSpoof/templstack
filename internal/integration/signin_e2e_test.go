//go:build e2e

package integration

import "testing"

// TestSignInInTheBrowser runs the sign-in with the Navigation API driver,
// which Chrome has, and with the History driver, the API hidden: both show
// the same pages, addresses and history.
func TestSignInInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		compareSeen(t, inBrowser(t, app(), d, "/", "signin"), map[string]any{
			"guard":                true,
			"guardEntries":         1.0,
			"wrongShown":           true,
			"prefetchedSignedOut":  true,
			"disabledWhilePending": true,
			"signedIn":             true,
			"fetchedAgain":         true,
			"who":                  "ada",
			"signedInEntries":      2.0,
			"settings":             true,
			"settingsEntries":      3.0,
			"back":                 true,
			"signedOut":            true,
			"signedOutEntries":     3.0,
			"notPrivateAfterBack":  true,
			// Back to /account after the sign-out ends on its guard's page,
			// /signin?next=%2Faccount, under both drivers: a traversal whose
			// fetch answers a redirect is followed.
			"backSignedOut": true,
			"home":          true,
			"chain":         true,
			"callSignedIn":  true,
			// The fetch ahead that the sign-out in another tab makes stale.
			"prefetchedSignedIn": true,
			"otherTab":           true,
		}, true)
	})
}
