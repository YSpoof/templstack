package detached

import "github.com/a-h/templ"

//templstack:page

func Home() templ.Component { return nil }

// A directive in the middle of the doc comment still counts.
//
//templstack:page
func About() templ.Component { return nil }
