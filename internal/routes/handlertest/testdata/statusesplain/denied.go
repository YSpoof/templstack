package statusesplain

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

//templstack:page
func Denied() templ.Component { return ui.Fail(403) }
