// Package parts is a helper package directly under the root of gate,
// without middleware of its own: its code is behind the root's middleware,
// in the root's code module.
package parts

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// Constant is the string that only the handler of this package's table
// holds.
const Constant = "partsGatedConstant4c7d"

func init() {
	gen.RegisterScript("b0000002", `[[() => () => { $.go("/`+Constant+`", false); }, []], [() => "parts", []]]`)
}

// Badge writes a marker of the package's table.
func Badge() templ.Component { return ref.TextRef("b0000002.1", "parts") }
