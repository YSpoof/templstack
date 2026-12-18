//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferErrorHook: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferErrorHook(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "error_hook",
		Handler: Handler,
		Pages: []differ.Page{
			{Pattern: "/failures"},
			{Pattern: "/refused", Skip: "its resource always fails (cx.Fail 403): a view navigation whose read fails is answered with the server's page (docs/pageviews.md), so the browser never renders it; both runs show the same error page"},
			{Pattern: "/{$}"},
		},
	})
}
