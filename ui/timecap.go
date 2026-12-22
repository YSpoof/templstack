package ui

import (
	"strconv"
	"sync/atomic"

	"github.com/yspoof/templstack/ui/internal/link"
)

// timeCap is the cap in milliseconds that every page this process serves
// tells its runtime to put on its limit timers (docs/testingfeatures.md "Time limits
// in tests"), 0 for none, the state of production: only ui/uitest sets it,
// through link, for the length of a test.
var timeCap atomic.Int64

func init() { link.SetTimeCap = timeCap.Swap }

// timeCapAttribute returns ` data-templstack-timecap="MS"`, the option of
// the runtime's script element that carries the cap, or "" without one.
func timeCapAttribute() string {
	ms := timeCap.Load()
	if ms == 0 {
		return ""
	}
	return ` data-templstack-timecap="` + strconv.FormatInt(ms, 10) + `"`
}
