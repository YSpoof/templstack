package gen_test

import (
	"testing"

	"github.com/yspoof/templstack/ui/gen"
)

// Handle of a name no package registered panics, naming it and how to
// generate the packages; one registered, as a pointer to its variable, is
// given back as the variable holds it when Handle reads it.
func TestHandleNotRegistered(t *testing.T) {
	const name = "example.com/app/gone.handle"
	func() {
		defer func() {
			want := "ui/gen: Handle: " + name + " is not registered: generate both packages in one run (templstack generate ./...)"
			if r := recover(); r != want {
				t.Errorf("panic %v, want %q", r, want)
			}
		}()
		gen.Handle(name)
	}()
	handle := 1
	gen.RegisterHandles(map[string]any{"example.com/app/kept.handle": &handle})
	handle = 2 // assigned after the registration, as a later init does
	if got := gen.Handle("example.com/app/kept.handle"); got != 2 {
		t.Errorf("Handle gave %v", got)
	}
}
