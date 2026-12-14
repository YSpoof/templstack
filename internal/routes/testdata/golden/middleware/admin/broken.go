package admin

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

// Broken fails: its error page renders behind the same middleware, once.
//
//templstack:page
func Broken() templ.Component { return templ.Panic("broken") }
