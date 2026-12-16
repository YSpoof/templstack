package slash

import (
	"strings"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Files takes the segments after /files.
//
//templstack:page
func Files(path []string) templ.Component {
	return templ.Text("slash.Files [" + strings.Join(path, "|") + "]")
}
