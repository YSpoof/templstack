//go:build e2e

package main

import (
	"net/http"
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferMiddleware: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ). The visitor named themselves: /admin is
// behind RequireUser, which sends anyone else home.
func TestDifferMiddleware(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "middleware",
		Handler: Handler,
		Visitor: func(http.Handler) (string, error) { return "user=ada", nil },
		Pages: []differ.Page{
			{Pattern: "/admin"},
			{Pattern: "/{$}"},
		},
	})
}
