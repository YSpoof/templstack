package item

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
)

//templstack:param c kinds.Color

//templstack:page
func Page(c kinds.Plain) templ.Component { return nil }
