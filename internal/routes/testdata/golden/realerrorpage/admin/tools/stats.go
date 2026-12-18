package tools

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:page
func Stats() templ.Component { return kit.Text("stats") }
