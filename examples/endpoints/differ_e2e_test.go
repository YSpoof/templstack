//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferEndpoints: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferEndpoints(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "endpoints",
		Handler: Handler,
		Pages: []differ.Page{
			{Pattern: "/posts/{id}", URL: "/posts/2"},
			{Pattern: "/{$}"},
		},
	})
}
