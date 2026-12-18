//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferUniversal: every page of the tree looks the same after a
// server navigation and after one the browser renders, and after one
// interaction (internal/differ).
func TestDifferUniversal(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "universal", Handler: Handler, Pages: differ.Patterns("/items/{id}", "/{$}")})
}
