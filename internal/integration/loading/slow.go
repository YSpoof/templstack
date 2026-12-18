package loading

import (
	"time"

	"github.com/a-h/templ"
)

// slowRender is how long /loading/slow takes to answer.
const slowRender = time.Second

// Slow is the page for /loading/slow, which takes slowRender to render, as
// a page waiting for a slow service would.
//
//templstack:page
//templstack:server fixture: a Go page that renders slowly, for the loading mark
func Slow() templ.Component {
	time.Sleep(slowRender)
	return slowPage()
}
