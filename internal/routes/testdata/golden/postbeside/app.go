// Package postbeside has POST endpoints beside a page's parameter pattern,
// without //templstack:slash: the twin of the posts of golden/slash.
package postbeside

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Home() templ.Component { return templ.Text("postbeside.Home") }

//templstack:error
func Missing(status int) templ.Component {
	return templ.Text("postbeside.Missing " + strconv.Itoa(status))
}

// context is a name of the root package: the generated file imports the
// package context under a name of its own.
var context = "postbeside"
