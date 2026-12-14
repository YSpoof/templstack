package colors

import (
	"github.com/yspoof/templstack/internal/routes/testdata/kinds"
	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Mix takes it for the file's segment.
//
//templstack:page
func Mix(c kinds.Color) templ.Component { return templ.Text("colors.Mix " + string(c)) }
