//go:build e2e

package integration

import "testing"

// TestMoreInTheBrowser runs more.js, then notes.js, with the Navigation API
// driver and with the History driver, signed in as ada, who does not lead
// the team: the staff room answers 403.
func TestMoreInTheBrowser(t *testing.T) {
	bothDrivers(t, func(t *testing.T, d string) {
		app := signedIn(app(), signInAs(t, "ada")[1])
		compareSeen(t, inBrowser(t, app, d, "/", "more", "notes"), merge(map[string]any{
			"visit /staff":           true,
			"staffRoomInPlace":       true,
			"staffRoomRefused":       "Staff only",
			"staffRoomEntries":       1.0,
			"staffRoomHasNavigation": true,
			"staffBack":              true,
			"joinRefused":            "status 409",
			"joinedAfterRefusal":     "",
			"joined":                 "Welcome aboard.",
			"joinFailedCleared":      "",
			"joinReported":           1.0,

			"latestInPlace": true,

			// A stream fills the list word by word, then ends.
			"visit /":       true,
			"visit /stream": true,
			"streamed":      "generate state templ template router",
		}, notesWant(d)), true)
	})
}
