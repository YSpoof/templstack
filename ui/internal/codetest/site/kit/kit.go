// Package kit is a helper package directly under the root, without
// middleware above it: its code is public, and pages behind middleware and
// outside it use it.
package kit

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "kitPublicConstant8e3f"

func init() {
	gen.RegisterScript("a0000007", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "kit", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("a0000007.1", "kit") }
