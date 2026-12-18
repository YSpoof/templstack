//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferLeave: every page of the tree looks the same after a server
// navigation and after one the browser renders, and after one interaction
// (internal/differ).
func TestDifferLeave(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "leave", Handler: Handler, Pages: differ.Patterns("/other", "/steps", "/{$}")})
}
