package reports

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/golden/realerrorpage/kit"
)

//templstack:page
func Index() templ.Component { return kit.Text("reports") }
