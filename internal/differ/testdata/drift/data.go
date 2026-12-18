// Package drift is a route tree whose page /stamp shows the time its
// render read: a server navigation and a navigation the browser renders
// never show the same, so the differential test must fail on it.
package drift

import (
	"strconv"
	"time"

	"github.com/yspoof/templstack/ui"
)

// Clock is the time of the read, in nanoseconds.
var Clock = ui.NewResource0("drift.clock", func(cx *ui.Cx) (string, error) {
	return strconv.FormatInt(time.Now().UnixNano(), 10), nil
})
