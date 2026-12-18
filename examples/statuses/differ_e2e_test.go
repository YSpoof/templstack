//go:build e2e

package main

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferStatuses: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ).
func TestDifferStatuses(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "statuses",
		Handler: Handler,
		Pages: []differ.Page{
			{Pattern: "/gone", Skip: "its resource always fails (cx.Fail 410): a view navigation whose read fails is answered with the server's page (docs/pageviews.md), so the browser never renders it; both runs show the same error page"},
			{Pattern: "/notfound"},
			{Pattern: "/staff", URL: "/staff?as=grace"},
			{Pattern: "/thing/{name}", URL: "/thing/nope"},
			{Pattern: "/{$}"},
		},
	})
}
