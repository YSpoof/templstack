//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferLiveResource: every page of the tree whose view navigates looks
// the same after a server navigation and after one the browser renders, and
// after one interaction, the click that adds one to the live counter
// (internal/differ).
func TestDifferLiveResource(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "live_resource", Handler: Handler, Pages: differ.Patterns("/{$}")})
}
