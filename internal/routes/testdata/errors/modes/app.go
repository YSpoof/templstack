// Package modes has mistakes in the mode words of page directives.
package modes

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page ssr=true
func A() templ.Component { return nil }

//templstack:layout csr=false
func Layout() templ.Component { return nil }
