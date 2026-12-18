package pageviews

import (
	"time"

	"github.com/a-h/templ"
	"github.com/yspoof/templstack/ui"
)

var results = ui.NewShard1("pageviews.results", Results, ui.Live(), ui.Debounce(300*time.Millisecond), ui.Every(2*time.Second))

var spinner templ.Component

// initLater is set in init, as a shard whose component places it must be.
var initLater ui.Shard0

func init() { initLater = ui.NewShard0("pageviews.initLater", Later) }
