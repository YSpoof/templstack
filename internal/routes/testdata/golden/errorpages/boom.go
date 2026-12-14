package errorpages

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Boom fails: the root error page renders with status 500.
//
//templstack:page
func Boom() templ.Component { return templ.Panic("boom") }
