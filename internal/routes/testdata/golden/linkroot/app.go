// Package linkroot has a root page with a rest parameter.
package linkroot

import (
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func home(path []string) templ.Component { return templ.Text("home [" + strings.Join(path, "|") + "]") }
