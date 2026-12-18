//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferSlash: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferSlash(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "slash",
		Handler: Handler,
		Pages: []differ.Page{
			{Pattern: "/about", URL: "/about/"}, // the pattern's form, /about, is redirected
			{Pattern: "/posts", URL: "/posts/"}, // the pattern's form, /posts, is redirected
			{Pattern: "/posts/{id}"},
			{Pattern: "/{$}"},
		},
	})
}
