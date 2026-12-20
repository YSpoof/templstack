//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferLive: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
//
// A job runs to its end at once: steps of 200 ms would race the differ's
// settling, which ends after 250 ms without a change, and a delay of one
// step under load would end one run's interaction mid-job.
func TestDifferLive(t *testing.T) {
	oldStep := step
	step = 0
	t.Cleanup(func() { step = oldStep })
	differ.Run(t, differ.Tree{Name: "live", Handler: Handler, Pages: differ.Patterns("/inbox", "/plans", "/stopped", "/{$}")})
}
