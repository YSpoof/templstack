//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferAppEvents: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferAppEvents(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "app_events", Handler: Handler, Pages: differ.Patterns("/{$}")})
}
