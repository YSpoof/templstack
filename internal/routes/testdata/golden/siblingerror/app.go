// Package siblingerror has no error page at its root; a directory parameter
// beside a literal directory has one, which must not serve the literal
// directory's unknown paths.
package siblingerror

import "github.com/yspoof/templstack/internal/routes/testdata/templ"

//templstack:page
func Home() templ.Component { return templ.Text("siblingerror.Home") }
