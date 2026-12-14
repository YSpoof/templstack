package posts

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/errors/cycle"
)

//templstack:page
func Index() templ.Component { return cycle.Card() }
