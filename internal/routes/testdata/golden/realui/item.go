package realui

import (
	"strconv"

	"github.com/a-h/templ"
)

//templstack:page
func Item(id int) templ.Component { return text("item " + strconv.Itoa(id)) }
