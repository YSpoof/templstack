//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferParams: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferParams(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "params", Handler: Handler, Pages: differ.Patterns(
		"/docs", "/docs/{lang}", "/files/{path...}", "/tags/{name}", "/users/{name}", "/users/{name}/likes", "/{$}",
	)})
}
