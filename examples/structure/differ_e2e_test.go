//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferStructure: every page of the tree looks the same after a server
// navigation and after one the browser renders, and after one interaction
// (internal/differ).
func TestDifferStructure(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "structure", Handler: Handler, Pages: differ.Patterns("/many", "/{$}")})
}
