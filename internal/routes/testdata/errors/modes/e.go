package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page ssr=no
func E() templ.Component { return nil }

//templstack:page root bare
func F() templ.Component { return nil }
