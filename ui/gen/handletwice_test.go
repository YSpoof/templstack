package gen_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

// A name registered again with another variable panics, naming it: code
// that is not the package's own cannot put its handle in the place of the
// package's, which the blocks and views of other packages read (Handle).
// The same variable again is kept.
func TestRegisterHandlesTwice(t *testing.T) {
	const name = "example.com/app/twice.handle"
	own, other := "own", "other"
	gen.RegisterHandles(map[string]any{name: &own})
	gen.RegisterHandles(map[string]any{name: &own})
	func() {
		defer func() {
			got := fmt.Sprint(recover())
			if !strings.Contains(got, "ui/gen: RegisterHandles: "+name+" is registered twice") {
				t.Errorf("panic %q", got)
			}
		}()
		gen.RegisterHandles(map[string]any{name: &other})
	}()
	if got := gen.Handle(name); got != "own" {
		t.Errorf("Handle gave %v, want the package's own", got)
	}
}
