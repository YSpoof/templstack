//go:build e2e

package lan

import (
	"testing"

	"github.com/yspoof/templstack/internal/differ"
)

// TestDifferListenersLan: every page of the tree whose view navigates looks the same
// after a server navigation and after one the browser renders, and after
// one interaction (internal/differ). The tree has no page at /: the scout
// starts at its one page, whose token is any word.
func TestDifferListenersLan(t *testing.T) {
	differ.Run(t, differ.Tree{
		Name:    "listeners/lan",
		Handler: Handler,
		Start:   "/p/demo",
		Pages: []differ.Page{
			{Pattern: "/p/{token}", URL: "/p/demo"},
		},
	})
}
