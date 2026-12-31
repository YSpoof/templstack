//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferStored: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferStored(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "stored", Handler: Handler, Pages: differ.Patterns("/favorites", "/tabs", "/{$}")})
}
