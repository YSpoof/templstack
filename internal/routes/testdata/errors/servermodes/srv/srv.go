// Package srv is kept on the server above its package clause.
//
//templstack:server
package srv

import "github.com/a-h/templ"

// S is ssr=false in a //templstack:server package.
//
//templstack:page ssr=false
func S() templ.Component { return nil }
