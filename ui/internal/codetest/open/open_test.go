package open_test

import (
	"os"
	"testing"

	"github.com/yspoof/templstack/ui/internal/codetest/open"
)

// The tree without middleware at its root is the reference of the one
// marked publiccode there (codetest's TestPublicCodeRoot): both serve the
// same exprs.js and the same table on /, byte for byte.
func TestReferenceWithoutRootMiddleware(t *testing.T) {
	got := open.Public(open.Handler(false))
	if os.Getenv("UPDATE_GOLDEN") == "1" {
		if err := os.WriteFile(open.Reference, []byte(got), 0o666); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(open.Reference)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("served\n%s\nwant\n%s", got, want)
	}
}
