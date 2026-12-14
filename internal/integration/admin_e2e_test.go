//go:build e2e

package integration

import "testing"

// TestAdminInTheBrowser runs the admin part with the Navigation API driver
// and with the History driver: the middleware's redirect is followed for a
// link, a procedure call and a shard request.
func TestAdminInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		compareSeen(t, inBrowser(t, app(), d, "/", "admin"), map[string]any{
			"linkGuard":      true,
			"linkEntries":    1.0,
			"signedIn":       true,
			"who":            "ada",
			"purged":         true,
			"refreshed":      true,
			"expired":        true,
			"pendingHeld":    true,
			"procedureGuard": true,
			"signedInAgain":  true,
			"expiredAgain":   true,
			"shardGuard":     true,
			"shardReplaced":  true,
		}, true)
	})
}
