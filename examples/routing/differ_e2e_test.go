//go:build e2e

package main

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferRouting: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferRouting(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "routing",
		Handler: func() http.Handler { return app(http.HandlerFunc(oldInterface)) },
		Pages: []differ.Page{
			{Pattern: "/books"},
			{Pattern: "/books/{id}", URL: "/books/2"},
			{Pattern: "/{$}"},
		},
	})
}
