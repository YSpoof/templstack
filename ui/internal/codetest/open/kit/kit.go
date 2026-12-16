// Package kit is a helper package directly under the root of open, whose
// middleware guards no code: its code is public.
package kit

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "openKitConstant91c2"

func init() {
	gen.RegisterScript("c0000002", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "kit", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("c0000002.1", "kit") }
