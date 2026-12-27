package admin

import "github.com/a-h/templ"

// Index is the page /admin, which Guard is written to guard.
//
//templstack:page
func Index() templ.Component { return templ.Raw("<p>admin</p>") }
