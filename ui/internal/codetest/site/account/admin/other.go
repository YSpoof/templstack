package admin

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/rx/ref"
	"github.com/yspoof/templstack/ui/gen"
)

// OtherConstant is the string that only the handler of this file's table
// holds.
const OtherConstant = "adminOtherConstant2a6b"

func init() {
	gen.RegisterScript("a0000006", `[[() => () => { $.go("/`+OtherConstant+`", false); }, []], [() => "other", []]]`)
}

// Other writes a marker of this file's table.
func Other() templ.Component { return ref.TextRef("a0000006.1", "other") }

// Logo is a static component of this file: no marker, so no code.
func Logo() templ.Component { return templ.Raw(`<svg class="logo"></svg>`) }
