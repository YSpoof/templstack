package broken

import (
	"strconv"

	"github.com/yspoof/templstack/internal/routes/testdata/templ"
)

//templstack:page
func Item(id int) templ.Component { return templ.Text("broken.Item " + strconv.Itoa(id)) }
