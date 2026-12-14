package badtype

import (
	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Plain(p kinds.Plain) templ.Component { return templ.Text(string(p)) }
