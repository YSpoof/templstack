//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferLinks: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferLinks(t *testing.T) {
	differ.Run(t, differ.Tree{Name: "links", Handler: Handler, Pages: differ.Patterns(
		"/docs", "/docs/{lang}", "/files/{path...}", "/posts", "/posts/{id}", "/tags/new", "/tags/{name}",
	)})
}
