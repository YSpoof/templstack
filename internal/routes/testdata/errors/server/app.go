//templstack:server
package server

import "github.com/a-h/templ"

// Home is kept on the server by its own directive, beside its page's.
//
//templstack:page
//templstack:server
func Home() templ.Component { return nil }

// Layout's directive keeps it out of the browser's renders, as on any
// component.
//
//templstack:layout
//templstack:server
func Layout() templ.Component { return nil }

// Version is no function: the directive marks nothing.
//
//templstack:server
var Version = 1

//templstack:server now
func Other() templ.Component { return nil }
