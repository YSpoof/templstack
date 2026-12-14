package statuses

import (
	"github.com/a-h/templ"

	"github.com/yspoof/templstack/ui"
)

// Gone fails with 410: the root's error page takes it.
//
//templstack:page
func Gone() templ.Component { return ui.Fail(410) }
