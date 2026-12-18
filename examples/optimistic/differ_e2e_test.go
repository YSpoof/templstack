//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferOptimistic: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferOptimistic(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "optimistic", Handler: Handler, Pages: differ.Patterns("/{$}")})
}
