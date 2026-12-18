//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferLayouts: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferLayouts(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "layouts",
		Handler: Handler,
		Pages: []differ.Page{
			{Pattern: "/about"},
			{Pattern: "/admin"},
			{Pattern: "/credits"},
			{Pattern: "/posts"},
			{Pattern: "/posts/help"},
			{Pattern: "/posts/summary"},
			{Pattern: "/posts/{id}", URL: "/posts/2"},
			{Pattern: "/print"},
			{Pattern: "/{$}"},
		},
	})
}
