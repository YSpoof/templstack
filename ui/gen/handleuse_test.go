package gen_test

import (
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

// Handle reads the variable through its pointer at each use: a value
// assigned after a first use is the one the next use gives.
func TestHandleReadAtEachUse(t *testing.T) {
	const name = "example.com/app/each.handle"
	handle := "first"
	gen.RegisterHandles(map[string]any{name: &handle})
	for _, want := range []string{"first", "second", "third"} {
		handle = want
		if got := gen.Handle(name); got != want {
			t.Errorf("Handle gave %v, want %s", got, want)
		}
	}
}
