package tails

import (
	"strconv"
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Files takes the segments after /files.
//
//templstack:page
func Files(path []string) templ.Component {
	return templ.Text("app.Files " + strconv.Itoa(len(path)) + " [" + strings.Join(path, "|") + "]")
}
