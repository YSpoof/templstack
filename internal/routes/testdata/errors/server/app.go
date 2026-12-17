//templstack:server
package server

import "github.com/a-h/templ"

// Home is kept on the server by its own directive, beside its page's.
//
//templstack:page
//templstack:server
func Home() templ.Component { return nil }

// Layout carries a directive that marks pages only.
//
//templstack:layout
//templstack:server
func Layout() templ.Component { return nil }

//templstack:server now
func Other() templ.Component { return nil }
