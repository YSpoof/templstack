//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferRedirects: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferRedirects(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "redirects",
		Handler: Handler,
		Pages: []differ.Page{
			{Pattern: "/account"},
			{Pattern: "/checkout", Skip: "redirects off the site, to https://pay.example/checkout, which the test's network (loopback only) cannot reach"},
			{Pattern: "/{$}"},
		},
	})
}
