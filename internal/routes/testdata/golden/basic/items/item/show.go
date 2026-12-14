package item

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

// Show takes the directory's parameter and one of its own, whose variable
// avoids the name of the generated request variable.
//
//templstack:page
func Show(n int, r int) templ.Component {
	return templ.Text("item.Show" + " " + strconv.Itoa(n) + " " + strconv.Itoa(r))
}
