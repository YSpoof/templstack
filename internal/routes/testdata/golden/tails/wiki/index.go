// Package wiki has a rest parameter on its index page: the directory's
// URL and everything below it.
package wiki

import (
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Index(path []string) templ.Component {
	return templ.Text("wiki.Index [" + strings.Join(path, "|") + "]")
}
